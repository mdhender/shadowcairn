# Busy-day replay

The busy-day replay runs game 10's day 141 from Channing's January 2004 backup with all 635 archived orders and compares each result with the status legacy archived for that order.
It is a regression baseline for the simulation port ([#48](https://github.com/mdhender/shadowcairn/issues/48)), not a parity oracle: no legacy results exist for the replayed day.

## Running it

```sh
go test ./legacy/importgame -run TestBusyDayReplay -count=1 -v
```

The test needs the gitignored `data/myr_nm1_2004.sqlite`, `data/myr_nm_2008.sqlite`, `data/myr_setup.sqlite` and `channing/mysproj/Games/Game010/Positions`, and skips when any is missing or under `-short`.
It takes about 55 seconds.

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
7. Before each action, it gives the replayed positions' characters and soldier units the time and freshness of the legacy day the order belongs to ([#102](https://github.com/mdhender/shadowcairn/issues/102)). That day is the module day of the order's execution report, the day legacy last ran it, or the order's own module day when it has no report. Each legacy day starts from day 141's day begin and keeps what its orders used, so orders legacy ran on the same day share time and freshness, as they did in legacy, and orders from different days don't. Legacy ran most executors' orders one to three a day, at most 17; without this the replay would put up to 57 on one executor's single day. Health, places and group membership are not reset, so orders still affect one another through the world.
8. Before each action, it reseeds the random sequence from seed 1 and the order's ID, so an order's random results don't depend on which orders ran before it. The port's draws never line up with legacy's, so a shared sequence would only make unrelated orders change whenever an earlier one did. A real day keeps legacy's single sequence.

## Sources of difference

The replay is deterministic: the seed, the clock and the order of execution are fixed, and repeated runs give the same counts.
Its results still differ from legacy for reasons that are not port bugs:

- Each order runs against the world as it stood after day 140, not the world of the day legacy ran it.
- Every order runs on the same day, so orders compete for objects that legacy spread over many days. For example, an attack can kill a character before its own later orders run.
- Time and freshness follow each order's legacy day, but the port's time costs and the order of orders within a day differ from legacy's, so an order can run out of time where legacy's didn't, or the other way round. The archive does not record which user error legacy gave, and legacy writes no report line for "not enough time"; its retry counter (`di_failures_no_time`) shows only that an order failed for lack of time on some earlier day.
- Each order's random results come from its own sequence, so a random-dependent order matches legacy only by chance.
- The rules tables come from 2008, not 2004.
- Positions 2 and 16 have no setup details beyond their ID.

## Baseline

Day 141 examines 514 orders, executes 498 and skips 16 on their condition, with no unported actions and no simulation log errors.
279 orders end with their legacy status and 123 revoked orders stay unrun.
The other 233 differ:

| Difference | Orders |
| --- | ---: |
| Legacy ran the order or gave a system error; the port ends in a user error | 91 |
| Legacy ended in a user error or revoked it; the port runs the order | 68 |
| Both ran it, with a different degree of success | 59 |
| Legacy revoked the order; the port ends in a user error | 1 |
| The port revokes the order before it runs | 13 |
| The port leaves the order pending | 1 |

The port's actions give 230 user and system errors.
34 of them find the executor out of time or unavailable on its legacy day. Legacy gave a user error for 28 of those 34 too, 17 of them after retrying for lack of time, revoked 1 and ran 5.
24 refuse the place the executor acts from, as legacy's location-type test does.
Most of the others come from the port of legacy's `Ensure_Correct_Action_Parameters`, which every ported action whose legacy routine called it runs.
Many are replay artifacts: legacy ran those orders weeks before day 141, while the replay runs them against the end-of-day-140 state.

- Group 90000's characters and characters 93016 and 93017 are dead on day 141, and groups 91843 and 93009 are empty.
- Character "nork" is too weak on day 141 for `SEDC`'s minimum ableness of 0.4; legacy ran the order on day 47.
- 17 of the 24 location refusals come from orders legacy ran: they run from a place where legacy did not run them.
  Their executors stand on open land where the order needs a town, or in a town, den, cave or dungeon where it needs open land.
  Character 92297's odd jobs on days 131 and 136 come before it founded its group on day 136, so the replay finds it in a group, where odd jobs are refused.
- 5 orders that legacy ran find their executor out of time on their legacy day:
  - 645, 647, 667 and 669 follow an earlier order on the same day that searched all day for a target the replay can't find: nork's `CHAT` 644 before 645, Wurog's `CHAT` 646 before 647, and `TRIT` 665 before the `EXAI` orders 667 and 669 (listed below).
  - 1181 (`FOR`, Stobie_Rangers, day 99) follows `MOVT` 1178, which travels all day without the group's guide (see the Begun moves below).
- 10 orders that legacy ran do not find their target:
  - 6 come from the starting state, since actors and targets begin where they were after day 140.
    Wurog's 617, 634, 646 and 899 come from after he left group 92172 and Bikk Grot Stratt on day 47.
    665 looks for 'Hawk' Wilkens, who is outside Nywhoghwic.
    898 looks for a morg that was near Bikk Grot Stratt on day 37 and is at 22/16 after day 140.
  - 3 are likely artifacts: 568, 619 and 644 fail because the port runs group 92172's `EXIH` and `FOR` (127 and 128), which take it out of habitation 90009; its `MOV` (129) now runs out of time on legacy day 2.
    Legacy refused all three on day 2 without a report, probably because the group was empty then (nork joined on day 42).
    Position 2 has no turn archive to confirm this.
    568's target, Dlurkra, is in building 36107, which has no location in the 2004 data.
  - 1149 (`ENTH`, Stobie_Rangers, day 96) looks for Porta Occidentis at 20/10, but the group starts day 141 at 26/12, and `MOV` 1148 resumes the journey `MOV` 1105 left unfinished instead of taking its own step.

16 `MOV` and `MOVT` orders end Begun, to go on the next day, where legacy ended them on their own day: 11 successfully, 2 unsuccessfully and 3 with a user error.
Legacy's travel time decides this ([#113](https://github.com/mdhender/shadowcairn/issues/113)), and the replay's starting state makes most of these travelers slower than they were on their legacy days.
Stobie_Rangers make 12 of them: the port runs `CGRP` 1096 from day 91, which forms a new group for their leader and guide, character 91766, so they travel without his scouting.
Hawk Wilkens (677), the morg (632) and Wurog (783) start day 141 weakened or in forest or marsh; legacy's own movement table still holds Wurog's 783 unfinished.
Group 91826's 1217 asks to swim, a travel mode the port ignores on land.

Most of the other errors reject an executor or target, or, for `CHAT`, find no one to talk to.

Rerun the replay at checkpoints P3–P5, and at P2 when Phase B touches the simulation, and record what changed on that phase's issue: [#27](https://github.com/mdhender/shadowcairn/issues/27), [#32](https://github.com/mdhender/shadowcairn/issues/32), [#39](https://github.com/mdhender/shadowcairn/issues/39) or [#43](https://github.com/mdhender/shadowcairn/issues/43).
