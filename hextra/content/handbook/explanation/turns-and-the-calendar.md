---
title: "Turns and the Calendar"
weight: 20
---

<!-- source: orders.html (2006, "Turn Cycle", "Processing of a Single Game Day", "Order Success"), general.html (2006), calendar1.html (2006); ../game/orders/execute.go, accounting.go; ../game/calendar; Player Orders Execution.doc (2000) -->

Mysticora does not run in turns the way most play-by-mail games do.
The game world runs one day at a time, for everyone at once, and a turn is only your view of it: the orders you send in and the reports you get back.
This page explains how those two clocks fit together, and why it pays to think in game days rather than turns.

## The world runs one day at a time

The game engine simulates the world one game day at a time.
On each working day the game master runs the simulation for a few game days, and checks the results before the reports go out.
The 2006 rules put this at one to three game days per run, or about five to fifteen game days in a normal week.

Every position lives in the same world on the same day.
Nothing waits for you: the days go on whether or not you have sent in a move, and your characters keep carrying out whatever orders they still have.

## A turn is a move and its reports

A turn is one exchange: you submit a move, and later you receive the reports on what your characters did.

There is no fixed deadline for everyone.
Instead, each game sets a minimum time between two of your moves, counted in game days.
If you send a move in early, the game holds it until that time has passed, and only then takes it in.
The 2006 rules give one week as the usual rhythm, and say a turn covered 5 game days in the test game and usually 15 in the full game.

<!-- source: ../game/orders/accounting.go (VerifyMove: a move is compiled no earlier than the position's last move date plus the game's move cycle) -->
In game 10, the last game in the recovered data, the minimum was 5 game days.
<!-- source: myr_setup.sqlite tkey_stp_conf_game.dl_move_cycle (5 for games 1 and 10, 15 for game 2). TODO: give the move cycle of the restarted game once it is set. -->

Because you choose the date of each order, you can also plan further ahead than one turn, so a player who wants to play more slowly can send fewer, longer moves.
The 2006 rules suggested giving orders up to four weeks in advance, but the engine sets no limit.

<!-- source: general.html (2006). Neither the legacy compiler (morg_player_order_compilation, Get_Compiletime_Params) nor the port (game/orders/eval.go) caps an order's date. -->

## Orders are dated, not sequenced

Every order carries the game date on which it should first run.
You set it with the order's date parameter, or for many orders at once with [set_date]({{< relref "/handbook/reference/orders/set-date.md" >}}).
Without a date, an order runs on the earliest possible day: the day your move is taken in.

So a move is less a list of things to do next than a schedule.
Orders you send in today may be meant for a day two weeks away, and they wait in the game until that day comes.
They stay scheduled across later moves until they run or you cancel them with [revoke_orders]({{< relref "/handbook/reference/orders/revoke-orders.md" >}}).

This is also why the results take a while.
You only see what an order did once the world has reached its date and the reports for that day have gone out.

## Orders are checked twice

When your move arrives, the game compiles it.
Compiling checks only the form of each order: that the order exists, that its parameters are of the right kind, and that the quotation marks and parentheses are in place.
You get a compilation report listing any line it could not read, and lines with errors are dropped.

Everything else is checked on the day the order runs.
Only then does the game look for the characters, places and items the order names, check that you still control the executor, and check that the executor is where it needs to be.
An order that compiled cleanly can still fail when its day comes, because the world has moved on since you wrote it.

## Each executor has one day's worth of time

Time is the real limit on what you can do.
Every executor, whether a character or a group, has one day of time each game day, and every order it carries out uses some of it.
A quick organizational order such as `transfer_item` takes minutes, while training or examining a town takes most of a day.
The rules give a rule of thumb: one substantial order per executor per day.

When an executor runs out of time, its remaining orders for the day fail for lack of time.
Such an order is tried again on the next day, and lack of time never uses up its last retry, so it is never cancelled for this reason alone.

<!-- source: execute.go persistOrderResult ("legacy Dec 2003 rule": an order that failed for lack of time keeps at least one retry); orders.html (2006) agrees -->

Travel is the main exception.
A traveling executor spends most of each day on the road and has only about a fifth of the day left for other orders.

## Some orders last several days

Some orders take more than one day.
They work in two ways.

- **Preparation:** many orders let you give a number of days to spend on them, and the game keeps adding a day's time until that number is reached.
  Criminal and diplomatic orders such as `steal`, `assassinate`, `spy`, `bribe` and `hire`, and also `find`, call it preparation days; `chat`, `forage`, `plunder`, `treat_wounds` and others call it days doing this; and `cast_spell` calls it casting time.
  The order is resolved once at the end, with all the days counted.
  The early design also had magical rituals prepared this way, but no ritual order was ever built.
- **Continuous action:** travel and dungeon exploration go on a little each day until they finish or fail.
  A traveling group ends each day at a point along its route, and the game keeps track of exactly where it is within the square.

<!-- source: Player Orders Execution.doc (2000), "Mehrtagesbefehle"; orders.html (2006); morg_player_order_execution Preparation_Days_Over (VBA, Modules_2008_02_04_00) accumulates dd_no_of_preparation_days and returns gci_EXE_BEGUN_BUT_NOT_FINISHED until the days are reached; morg_player_order_code (Modules_2008_02_04_00) calls it for steal, assassinate, kidnap, spy, escape, bribe, befriend, convince, dismiss, hire, seduce, threaten, arrest, rescue, chat, find, reveal_knowledge, visit_building, visit_taverns, capture, rest, treat_wounds, odd_jobs, forage, sell, cast_spell, plunder, chart and craft_item; tfix_order parameter names; no ritual order in tfix_order (Cast_Ritual has no caller). -->

## Retries and repeats make a move robust

An order can fail for many reasons: the target has left, the market has run out, or the executor was busy.
And an order that depends on an earlier one fails with it.
The 2006 rules warn about these cascading errors, and give two remedies.

The first is the order's retries and repeats.
**Retries** cover an order that could not be carried out: the game tries it again on the next day, once a day, until the retries run out.
**Repeats** cover an order that was carried out: the game carries it out again on the following days, once a day, as many more times as you asked.

The second is the condition.
An order written as `if ... then ...` runs only when the condition holds on its day.
An order whose condition is false is simply skipped that day; this does not use up a retry.

<!-- source: execute.go (ExecuteDay skips an order whose condition fails without changing its retries; persistOrderResult counts down retries on a user error and repeats on any completed execution); Player Orders Execution.doc -->

Each order runs at most once a day, so retries and repeats are also a way to spread one order over several days.

## Order within a day

Within one game day, your own orders run in date order, and orders with the same date run in the order you wrote them.
Orders that revoke other orders run before everything else.

Between positions, the order is random.
The game shuffles the positions, runs the next order of each, and shuffles again for the next round, so that all positions act almost in parallel.
Some orders, marked for parallel execution, run in a block between two halves of everyone's other orders.
So don't count on your order coming before another player's on the same day.

<!--
source: orders.html (2006) and Player Orders Execution.doc (2000) describe the random round-robin, and the 2008 engine does it: morg_player_order_execution (Modules_2008_02_04_00) Execute_Orders_Main runs the first half of each position's serial orders, then the parallel orders (tfix_order.db_parallel_execution), then the second half; Execute_Single_Set_Of_Orders calls Shuffle_Positions on every pass.
The port (game/orders/execute.go) runs one sorted sequence instead; recorded in https://github.com/mdhender/shadowcairn/issues/2.
-->

## The calendar

The calendar of the Nolya Maeg scenario counts years from the revelation of the prophet Hans the Holy, founder of the Holy Akhian Empire.
Games of this scenario start in the year 501 or a few years later.

A year has 361 days: twelve moons of 30 days each, and one extra day, Darkday, at the end of the year.
The moons run from Frost moon to Storm moon, and their names follow the seasons.
Dates are written day, month, year, as in 1 Frost moon 501, and orders accept several short forms, such as `"2-Frost-501"` or `"2.1.501"`.
See the [calendar]({{< relref "/handbook/reference/calendar.md" >}}) for the months and the date formats.

Reports give the date in full, such as "16th of Ice moon 501 A.R.".

The game also tracks twelve seasons, one for each month, from early spring in Frost moon to late winter in Storm moon.
Seasons decide harvests: in the temperate north, the fields yield most from Seed moon to Unicorn moon.
See the [calendar]({{< relref "/handbook/reference/calendar.md#seasons" >}}) for the seasons of each month.

<!--
Conflict: calendar1.html (2006) says the months match the real ones by number ("'Frost' is January, 'Tree' is June").
The engine puts Frost moon in early spring: mstd_date.Get_Season (ported as game/calendar SeasonOf) and gci_SEASON_EARLY_SPRING = 1 (mstd_global_constants, 2004).
The handbook follows the engine.
-->

Each game day has a daytime and a night.
Whether travelers go on through the night is something you can set in the travel orders, or leave to them.
