# Busy-day replay

The busy-day replay runs game 10's day 141 from Channing's January 2004 backup with all 635 archived orders and compares each result with the status legacy archived for that order.
It is a regression baseline for the simulation port ([#48](https://github.com/mdhender/shadowcairn/issues/48)), not a parity oracle: no legacy results exist for the replayed day.

## Running it

```sh
go test ./legacy/importgame -run TestBusyDayReplay -count=1 -v
```

The test needs the gitignored `data/myr_nm1_2004.sqlite`, `data/myr_nm_2008.sqlite`, `data/myr_setup.sqlite` and `channing/mysproj/Games/Game010/Positions`, and skips when any is missing or under `-short`.
It takes about 20 seconds.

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

## Sources of difference

The replay is deterministic: the seed, the clock and the order of execution are fixed, and repeated runs give the same counts.
Its results still differ from legacy for reasons that are not port bugs:

- Each order runs against the world as it stood after day 140, not the world of the day legacy ran it.
- Every order runs on the same day, so orders compete for time and objects that legacy spread over many days.
- The rules tables come from 2008, not 2004.
- Positions 2 and 16 have no setup details beyond their ID.

## Baseline

Day 141 examines 514 orders, executes 495 and skips 19 on their condition, with no unported actions and no simulation log errors.
252 orders end with their legacy status and 124 revoked orders stay unrun.
The other 259 differ:

| Difference | Orders |
| --- | ---: |
| Legacy ran the order; the port ends in a user error | 141 |
| Legacy ended in a user error; the port runs the order | 62 |
| Both ran it, with a different degree of success | 40 |
| The port revokes the order before it runs | 15 |
| The port leaves the order pending | 1 |

Most of the port's user errors come from replaying every order on one day.
169 of its 279 user and system errors are "not enough time", because orders that legacy ran on different days now share one day's time.
Another 71 reject an executor or target, or, for `CHAT`, find no one to talk to because the speaker stands in the open.
In the cases checked, the name matches nothing in the 2004 data, which suggests a renamed or removed object, or the order leaves blank an argument the port's action requires.

Rerun the replay at checkpoints P2–P5 and record what changed on [#48](https://github.com/mdhender/shadowcairn/issues/48).
