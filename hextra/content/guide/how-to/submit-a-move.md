---
title: "Submit a Move"
weight: 10
---

<!-- source: ../handlers/moves/moves.go and ../resources/js/pages/Moves/{Index,Show}.tsx (as of 00ff6b0); ../game/orders/accounting.go (VerifyHeader, web mode), store.go (CompileAndStore); ../game/sim/cycle.go (StepCompilePostponed); mysticora.com orders.html (2005); set_date and revoke_orders in tfix_order -->

This guide shows how to write a move, plan it over several days, and submit it through the game's website.

<!-- The application's Moves pages are a first version. Recheck the labels and steps here when they change. -->

## Open your position's move page

1. Log in to the game's website.
2. Choose **Moves** in the navigation menu.
   **Submit Moves** lists your positions, with an **English** and a **Deutsch** link for each.
   If you just [submitted a position]({{< relref "/guide/tutorial/01-create-a-position.md" >}}), wait for the game master to import it before looking for it here.
3. Choose your position in the language you want to write in.

The move page has three parts: the **Order Builder**, the **Move File** box, and the **Latest Compilation Report**.
The language you choose decides the order names the builder writes and the language of the report.
You can switch with the **English** and **Deutsch** buttons at the top.

## Write the move

Type or paste your orders into the **Move File** box, one order per line.

```text
examine_habitation("c#123")
market_prices(,,1,"c#124")
```

You don't need the `begin_mys` and `end_mys` lines here.
If the box has no `begin_mys` line, the website adds both for you.

If you paste a move file that already has its header, that works too:

```text
begin_mys(mygame,myposition,"myname",myaccount,"mypassword")

examine_habitation("c#123")
market_prices(,,1,"c#124")

end_mys()
```

The game and position in the header must be those of the page you are on, or the move is rejected.
The website knows who you are from your login, so it ignores the name and password.
A sixth header parameter still holds the move back until a later date; see [Move File Format]({{< relref "/handbook/reference/move-file-format.md#the-header" >}}).

A semicolon starts a comment: the rest of the line is ignored.

## Build an order with the Order Builder

If you don't remember an order's parameters, let the builder write the line for you.

1. Choose the order from the **Order** list.
   The builder shows a field for each of its parameters.
2. Fill in the fields you need, such as **Executor** (for example `c#123`) and the order's own parameters.
   Leave the rest empty to use their defaults.
   The builder adds quotation marks around text, such as character IDs and dates, for you.
3. Click **Add Order to Move**.
   The order is added as a new line at the end of the **Move File** box.

You can edit the line in the box afterwards, like any other.
The builder doesn't offer conditions or tags; type those yourself.
See [Move File Format]({{< relref "/handbook/reference/move-file-format.md#parts-of-an-order-line" >}}).

## Plan the days

A turn covers several game days, and each executor can only do so much in a day.
As a rule of thumb, give each character or group one substantial order per day.
Quick organizational orders, such as `transfer_item` or `join_group`, take only minutes and don't count.

Without a date, an order runs on the default date.
Unless you change it, that is the earliest possible day: the day your move is compiled.
To schedule orders for later days, set a new default date with `set_date`:

```text
set_date("2-Frost moon-501")
examine_habitation("c#123")
market_prices("c#124")

set_date("3-Frost moon-501")
buy("c#124",10,2,4)
```

You can also give one order its own date as its first parameter, or in the builder's **Date** field.
A number instead of a date means that many days after the default date:

```text
odd_jobs(2,,"c#123",1)
```

This runs two days after the default date.

See [leading parameters]({{< relref "/handbook/reference/orders/_index.md#leading-parameters" >}}) for the date, retries and repeats parameters, and [Calendar]({{< relref "/handbook/reference/calendar.md#writing-a-date-in-an-order" >}}) for the ways to write a date.

## Make the move robust

Orders can fail, and an order that relies on an earlier one fails with it.
Keep long chains of dependent orders to a minimum, and use these safeguards:

- **Retries:** the second leading parameter tells an order how many times to try again if it can't be carried out.
- **Conditions:** an `if ... then` line runs an order only when a condition holds.

```text
if has_item("c#123",2)<5 then buy("c#123",5,2,4)
if has_time_left("c#124") then rest("c#124")
```

## Replace orders from an earlier move

Orders from your earlier moves stay scheduled until they run.
To cancel them, use `revoke_orders` with the last date to clear:

```text
revoke_orders("c#123","5-Frost moon-501")
```

This revokes character 123's orders scheduled up to 5 Frost moon 501.
It runs on the first day of your turn, whatever date you give it.

Give the date, and make your new orders start after it.
All the orders in a move are stored as soon as it is compiled, so without a date, `revoke_orders` can revoke the orders in the same move too.

Orders for a group exploring a dungeon can't be revoked: the group has to find its way out first.

## Submit and check the result

1. Check that every quotation mark is in place and that each order has its closing parenthesis.
2. Click **Compile & Submit Move**.
3. Read the message at the top of the page and the **Latest Compilation Report** below the form.

The message tells you which of three things happened:

| Message | What it means | What to do |
|---|---|---|
| Compiled ... order(s) with ... syntax error(s). | The move was compiled. | Read the report, and fix any lines with errors in your next move. |
| Move postponed until day ... | The move is held and will be compiled on that day. | Nothing; it is compiled at the start of that day. |
| Move rejected: ... | The move was not accepted. | Fix the cause the message gives, and submit again. |

A move is postponed when it arrives before the game allows your next move, or before the date in its header.
It is also held for a day at a time while your account balance is below its limit.

Some problems stop the move before it is compiled, and an error appears under the **Move File** box instead:

- The `begin_mys` line can't be read, for example because it still holds `mygame` instead of a number.
  Fix the line, or delete it and let the website add its own.
- The game is running a day.
  Submit again once the day has finished.

### Read the compilation report

The report lists each line of your move with its result: OK, or the error found.
A line with an error is dropped, and the rest of the move still counts.
Put the corrected line in a new move; don't resend the lines that compiled, or they will be scheduled twice.

Once a move has compiled, the game holds your next one until the game's move cycle has passed, so a correction sent at once is postponed.
Check your move before you submit it.

<!-- source: store.go sets last_move_game_date on every compiled move; VerifyHeader postpones until last_move_game_date + move_cycle. -->

The compiler only checks the form of each line.
An order that compiled can still fail on its day, for example if its executor is somewhere else by then.
Those failures show up in your reports.

The compilation report also appears in your position's report for that day.
