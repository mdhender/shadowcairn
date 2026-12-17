# Busy-day replay

The busy-day replay runs game 10's day 141 from Channing's January 2004 backup with all 635 archived orders and compares each result with the status legacy archived for that order.
It is a regression baseline for the simulation port ([#48](https://github.com/mdhender/shadowcairn/issues/48)), not a parity oracle: no legacy results exist for the replayed day.

## Running it

```sh
go test ./legacy/importgame -run TestBusyDayReplay -count=1 -v
```

The test needs the gitignored `data/myr_nm1_2004.sqlite`, `data/myr_nm_2008.sqlite`, `data/myr_setup.sqlite` and `channing/mysproj/Games/Game010/Positions`, and skips when any is missing or under `-short`.
It takes about 35 seconds.

A discrepancy count above its baseline in [`testdata/busy_day_baseline.json`](../legacy/importgame/testdata/busy_day_baseline.json) fails the test as a regression.
A count below it is logged as an improvement.
After an intended change, record the new baseline with `-update-baseline` and commit it with the change.
The baseline holds order codes, statuses and counts only, never names or report text.

## Starting state

`data/myr_nm1_2004.sqlite` comes from `Myr_NM1.BAK`, dated 2004-01-28.
It is a snapshot taken after day 140 (2003-12-15) finished: its logs and reports stop at day 140, apart from stray rows for later days, and the next archived turn is dated 2004-10-03.
Day 140 itself ran only 2 orders, and no later backup holds days 141–146, so the replay cannot be checked against a real legacy day.

The test builds day 141's starting state as follows:

1. It migrates a fresh test database and seeds the 2008 rules tables and the setup system's scenarios, accounts and positions. The 2004 export lacks `tfix_user_error_type`, so its own rules tables cannot be seeded.
2. It imports game 10's world, relation and runtime rows from the 2004 export with `importGameTx`.
3. It adds bare rows for positions 2 and 16, which played in 2003 but are missing from the 2008 setup data. Without them, day begin prunes their 162 orders.
4. It rewrites order and condition lines from legacy's stored form to the port's. It strips Channing's `myr_` prefix and turns legacy's single-quoted strings, which use `''` for a quote, into double-quoted ones. Without that, the port's parser reads `'c#93012'` as unquoted text, quotes included.
5. It resets every order except the 124 revoked ones to pending. The archived statuses are what legacy recorded the last time each order ran, on days 0–140.
6. It sets the game to resume after day 140 and runs one `sim.RunDay` with seed 1, the seed legacy logged on day 140, without backups and with reports.
7. Before each action, it gives the replayed positions' characters and soldier units back the time they had after day begin. Legacy ran most executors' orders one to three a day, at most 17. The replay puts up to 57 on one executor's single day, so without the reset most orders after an executor's first few end in "not enough time" whatever the port's rules do. Health, places and group membership are not reset, so orders still affect one another through the world.

## Sources of difference

The replay is deterministic: the seed, the clock and the order of execution are fixed, and repeated runs give the same counts.
Its results still differ from legacy for reasons that are not port bugs:

- Each order runs against the world as it stood after day 140, not the world of the day legacy ran it.
- Every order runs on the same day, so orders compete for objects that legacy spread over many days. For example, an attack can kill a character before its own later orders run.
- Each order gets a fresh day's time, so the port runs orders that legacy may have failed for lack of time. The archive does not record which user error legacy gave, and legacy writes no report line for "not enough time".
- The rules tables come from 2008, not 2004.
- Positions 2 and 16 have no setup details beyond their ID.

## Baseline

Day 141 examines 514 orders, executes 498 and skips 16 on their condition, with no unported actions and no simulation log errors.
257 orders end with their legacy status and 123 revoked orders stay unrun.
The other 255 differ:

| Difference | Orders |
| --- | ---: |
| Legacy ran the order; the port ends in a user or system error | 97 |
| Legacy ended in a user error or revoked it; the port runs the order | 89 |
| Both ran it, with a different degree of success | 55 |
| The port revokes the order before it runs | 13 |
| The port leaves the order pending | 1 |

The port gives 210 user and system errors, none of them "not enough time".
96 come from the port of legacy's `Ensure_Correct_Action_Parameters`, which every ported action whose legacy routine called it now runs.
27 of those 96 refuse the place the executor acts from, as legacy's location-type test does.
Legacy gave a user error for 39 of the 96 too, and a system error for 3.
The other 54 are replay artifacts: legacy ran those orders weeks before day 141, while the replay runs them against the end-of-day-140 state or late in one crowded day.

- Group 90000's characters and characters 93016 and 93017 are dead on day 141, and groups 91843 and 93009 are empty.
- Character "nork" is too weak on day 141 for `SEDC`'s minimum ableness of 0.4; legacy ran the order on day 47.
- Stobie_Rangers' characters run out of freshness during the day.
  The replay gives each order fresh time ([#102](https://github.com/mdhender/shadowcairn/issues/102)) but not fresh characters, so after dozens of orders they are too exhausted to be able enough for `FOR`.
- 18 orders run from a place where legacy did not run them.
  Their executors stand on open land where the order needs a town, or in a town, den, cave or dungeon where it needs open land.
  Character 92297's odd jobs on days 131 and 136 come before it founded its group on day 136, so the replay finds it in a group, where odd jobs are refused.
- 12 orders that legacy ran do not find their target:
  - 8 come from the starting state, since actors and targets begin where they were after day 140.
    Wurog's 617, 634, 646, 647 and 899 come from after he left group 92172 and Bikk Grot Stratt on day 47.
    665 looks for 'Hawk' Wilkens, who is outside Nywhoghwic.
    898 looks for a morg that was near Bikk Grot Stratt on day 37 and is at 22/16 after day 140.
    1149 looks for the Stobie_Rangers, who are at 26/12, not near Porta Occidentis.
  - 4 are likely artifacts: 568, 619, 644 and 645 fail because the port runs group 92172's `EXIH`, `FOR` and `MOV` (127–129), which take it out of habitation 90009.
    Legacy refused those three on day 2 without a report, probably because the group was empty then (nork joined on day 42).
    Position 2 has no turn archive to confirm this.
    568's target, Dlurkra, is in building 36107, which has no location in the 2004 data.

Most of the other errors reject an executor or target, or, for `CHAT`, find no one to talk to.

Orders also share the day's random sequence, so an order that starts or stops running changes the random results of the orders after it.

Rerun the replay at checkpoints P3–P5, and at P2 when Phase B touches the simulation, and record what changed on that phase's issue: [#27](https://github.com/mdhender/shadowcairn/issues/27), [#32](https://github.com/mdhender/shadowcairn/issues/32), [#39](https://github.com/mdhender/shadowcairn/issues/39) or [#43](https://github.com/mdhender/shadowcairn/issues/43).
