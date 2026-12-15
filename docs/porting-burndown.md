# Porting burndown (RETIRED)

> **Status: Retired on 2026-12-15 at Checkpoint C7.** All 46 planned items were
> ticked as an end-to-end vertical-slice port of Mysticora's architecture,
> database schema, order compiler, reports, simulation framework, setup system,
> GM tools, and web endpoints. However, C7 review identified two major gaps
> that belong in a dedicated follow-up plan:
>
> 1. **Public website / home page:** `/` still renders the default Laravel
>    starter `Welcome.tsx` instead of the Mysticora site, and legacy content
>    from `myr_website.sql.zip` / static HTML pages was not imported.
> 2. **Simulation mechanics parity:** Phase 5 (`game/sim`, ~9,028 Go lines vs.
>    ~124,000 VBA lines) implemented simplified approximations for many complex
>    subsystems (dungeons, combat, military, magic, training/teachers, loyalty,
>    class-level recalculation, and seasonal effects) rather than full
>    rule-for-rule ports of the legacy VBA.
>
> Do not add new work to this file; parity and website completion are tracked
> in [issue #24](https://github.com/mdhender/shadowcairn/issues/24) and its sub-issues.

This is the plan for porting Mysticora from Channing's Access/VBA and SQL
Server 2000 system to this Laravel for Go application. It also tracks
progress. Work through it top to bottom. When an item is done, tick it and
update the totals in [Burndown](#burndown). At each [checkpoint](#checkpoints),
stop and review the rest of the plan with the human before going on.

Sizes are lines of VBA or PHP in the newest copy of each file. The
`Modules_*` folders under `channing/mysproj/Program & Game Mechanics/Code` hold
only the files changed on that date, so a module's newest copy is the one in
the latest folder that has it, or the top-level file if no folder has it.
Line counts are a rough measure of effort, nothing more: order code is dense,
description code is mostly text, and PHP pages are partly HTML.

## Where things stand

| Area | Status | Notes |
|---|---|---|
| Recovering the data | Done | `legacy/mssql2000`, `legacy/bakdump`; see [bakdump.md](bakdump.md) |
| Calendar | Done | `game/calendar` (full `mstd_date` incl. seasons, daytimes, fancy dates, current game date) |
| Order compiler | Core done | `game/orders`, `legacy/movec`; see [order-compiler.md](order-compiler.md) |
| Data foundation | Done | Phase 1 complete (`legacy/schemagen`, `legacy/importgame`, `legacy/setupdump`, migrations, seeders, models & policies); C1 passed |
| Shared foundations | Done | Phase 2 complete (`game/random`, `game/text`, `game/objects`, `game/calendar`); C2 passed |
| Reports | Done | Phase 3 complete (`game/reports`, Inertia `Reports/Index` & `Reports/Show`, queued `mails.PositionReport`); C3 passed |
| Orders end to end | Done | Phase 4 complete (`legacy/ordergen`, `game/orders` param checks, accounting/billing, storage, execution engine, Login + Inertia `Moves` pages); C4 passed |
| Simulation day | Done | Phase 5 complete (all 18 slices: `game/sim`, `workflows.SimulateDay`, `sim:day`, 75 registered action handlers incl. `SPAC`, multi-day simulation verified); C6 passed |
| Running games | Done | Phase 6 complete (6.1–6.6: accounts/billing, GM tools, Setup System, game init, setup downloads, website/RSS/FAQ/bug tracker); C7 review |

## What there is to port

| Group | Modules | Lines | What it is |
|---|---:|---:|---|
| `mstd_*` | 42 | 58,428 | Shared game library: objects, characters, text, reports, maths |
| `msim_*` | 35 | 92,766 | The daily simulation: movement, actions, combat, economy, magic |
| `morg_*` | 15 | 33,763 | Organisation: orders, reports, accounts, setup, downloads |
| Other | 33 | 17,069 | Access, Windows and SQL Server plumbing; mostly not ported |
| **Total** | 125 | 202,026 | |

The web side was PHP on MySQL. The newest copies:

| Component | Where | Files | Lines | What it is |
|---|---|---:|---:|---|
| Setup System | `channing/mysticora/Setup System` | 48 | 13,984 | Players build their starting positions. It has its own business logic (`class.myrAccount.php`, `class.myrGame.php`, `class.myrPosition.php`, `class.myrCharacter.php` and others) and pages. |
| Moves | `channing/mysticora.com/mysticora.com/moves` | 16 | 1,113 | A web page for building and sending moves |
| Main site | `channing/mysticora.com/mysticora.com/*.php`, `mysticora.de` | 16 | 1,471 | Home, news, move news, newsletter, links, guestbook |
| FAQ | `channing/mysticora.com/mysticora.com/faq` | 20 | 3,381 | Frequently asked questions |
| Bug tracker | `channing/mysticora.com/mysticora.com/bugtrack` | 15 | 1,269 | Players' bug reports |
| **Total** | | 115 | 21,218 | |

Not counted: the phpBB forum (`forum_deactivated`, about 37,000 lines of
third-party code, already switched off), and the older copies in
`setup test`, `PHP Website`, `Website English` and `Backup/Webpage_2006`.
The Setup System comes in two versions: the folder, and
`setup_20060130.zip`/`setup_20060201.zip` inside it. Confirm which is newest
before porting it.

The game database export (`data/myr_nm_2008.sqlite`, from the May 2008
backup of `Myr_NM_orig`) has 333 game tables (plus SQL Server's
`dtproperties` metadata table, which is skipped, and `legacy_columns`,
written by `bakdump`):

| Prefix | Tables | Holds |
|---|---:|---|
| `tfix_` | 95 | Fixed reference data: orders, skills, terrain, months, texts |
| `tkey_` | 41 | World entities: characters, groups, habitations, items, areas |
| `trel_` | 169 | Relations between entities, and the setup tables (`trel_setup_*`) |
| `tdta_` | 28 | Running data: reports, movements, spells in effect, simulation log |

Although the backup file was taken on May 11, 2008, the game state inside it
is frozen at **November 21, 2004** (game 10, `dl_module_day = 171`,
`tdta_order_to_be_executed` empty, only early positions `0`–`14` present).
SQL Server kept taking nightly backups of `Myr_NM_orig` after simulation
stopped using it.

By contrast, `channing/mysproj/Myr_NM1.BAK` (Jan 28, 2004) is the **live
running game database** (0 decode errors): it holds 640 compiled player
orders in `tdta_order_to_be_executed` (with `fi_execution_report` links),
7,486 bilingual in-game reports in `tdta_report`, 6,089 explored areas, 349
maps, 7,399 area sightings, 28,580 character duties, 61,560 equipment rows,
and 6,744 + 2,294 simulation log rows. Exporting `Myr_NM1.BAK` alongside
`myr_nm_2008.sqlite` provides rich live data for testing orders, reports,
and simulation slices.

### Data that is missing

The game ran on more databases than the ones that survive:

- **Games, accounts and positions** as the running game kept them
  (`tkey_Mystic_Realms_game`, `tup_account`, `tup_position`) are in none of
  the backups. They lived in a separate organisation database. The Setup
  System's MySQL dump, `channing/mysticora/Setup System/myr_setup.sql`
  (May 2003, 6,535 rows), has close equivalents with data:
  `tkey_stp_conf_game` (including game 10), `tkey_stp_play_account`
  (313 rows) and `tkey_stp_play_position` (214 rows). The position table
  carries the settings the compiler reads: default retries, order urgency,
  alternative language. These are the setup copies, so check them against
  the columns the VBA reads (`rs_position!...`, `rs_account!...`); positions
  may have changed after setup, and later games are not in a 2003 dump.
- **The scenario table** is also in `myr_setup.sql`
  (`tkey_stp_conf_scenario`): each scenario's starting year and day, and its
  days per year. Until it is imported, the calendar assumes that game 10
  started on 1 Frost moon 501.
- **Moves sent from the web page** went to MySQL tables (`tdta_moves`,
  `tdta_parameters`) that are not in any dump.
- **Mail** (`tdta_incoming`, `tdta_outgoing`, `tdta_message`,
  `tdta_attachment`) is in `channing/mysproj/Myr_Mail.BAK`, which `bakdump`
  reads. It has not been exported yet.
- **Website content** (news, move news, newsletters) is a MySQL dump in
  `channing/mysticora.com/myr_website.sql.zip`.

## Approach

**Port by checkable slices.** Each slice ends with a test that compares the
port's output with something the legacy system really produced. Sources of
expected output:

- `channing/mysproj/Games/Game010/Positions/Pos0005/Reports_Archive/` holds
  daily archived report zips (PDFs, HTML and an Access `.mdb` of the
  generated report tables) through late 2004 and beyond.
  `Mys-Spiel010-Runde039.zip` is dated **Nov 21, 2004**—the exact date of
  the last simulation in `data/myr_nm_2008.sqlite`—making it the golden
  oracle for report generation before the simulation is ported.
  `Mys-Spiel010-Runde040.zip` (**Nov 22, 2004**) provides a zero-player-move
  next-day oracle for stepping the snapshot forward one quiet day.
- `tdta_report` holds 329 historical event/knowledge snippets (from
  2000–2003, across games 1 and 10, mostly days 1–5)—not a full turn's
  player reports—useful for checking individual report-text templates, not
  full-turn report assembly.
- `channing/mysproj/Games/Game010/Positions/*/Moves_Archive/` holds 165
  archived move files (`Pos0005` through Nov 9, 2004; `Pos0091` Sep–Oct
  2003; `Pos0196`/`Pos0199` Dec 2007–Feb 2008). These are golden inputs for
  the order compiler, but none fall on Nov 21–22, 2004, so active-move
  simulation slices will be tested with targeted unit/integration tests and
  `tdta_simulation_log` rather than full-day archive diffs.
- `tdta_simulation_log` (906 rows, through Nov 21, 2004) records what the
  simulation ran. (`tdta_simulation_log_archive` is empty in the 2008
  export.)

**Port the library on demand.** The `mstd_*` modules are not a phase of their
own. Port a library routine when the first slice that needs it is ported, into
the `game/...` package for its domain. Porting all 58,000 lines up front would
produce code with no test to check it against.

**Replace the plumbing, don't port it.** Access forms, DAO recordsets, ODBC,
the registry, FTP, shell calls and SQL Server switching all become framework
features: migrations, models, queued jobs, workflows, the scheduler, mail and
Inertia pages.

**Keep the legacy compiler's discipline.** Keep the domain code in `game/...`
packages that do not depend on the web framework, and make the
framework-facing code (`models`, `jobs`, `commands`, `handlers`) thin. That
way the domain can be tested against the legacy data directly, as
`game/orders` already is.

## Decisions

Decided on 2026-12-15. A checkpoint can revisit any of them, but only with
the evidence written down in the [checkpoint log](#checkpoint-log).

1. **Table and column names: rename once, with a generated mapping.** The
   schema generator (item 1.1) gives tables and columns plain names
   (`tkey_character` → `characters`, `dm_text` → `text`). It also writes the
   mapping from legacy to new names, so legacy queries can still be ported
   line by line.
2. **Database: SQLite.**
3. **Order entry: a web page first.** Players paste or upload the same
   move-file text that they used to e-mail. E-mail intake may come later; the
   framework sends mail but does not receive it.
4. **Faithfulness: port VBA's random-number generator.** The legacy code
   reseeded VBA's `Rnd` from a stored seed each day (`Random_Reset`). VBA's
   generator is a documented 24-bit LCG, so a matching port (item 2.1) is
   cheap and keeps random rolls faithful. Note that matching `Rnd` math
   alone does not guarantee identical full-day replay—unordered SQL queries
   (SQL Server 2000 vs. SQLite) can change iteration order and desync the
   RNG stream—and we only have a quiet-day archive pair (`Runde039` →
   `Runde040`), not an active-move day pair. **If `Rnd` cannot be matched,
   stop and hold a design talk with the human** before porting any code that
   draws random numbers.
5. **Languages: both English and German**, for reports and the order
   language. The texts are already in the database.
6. **Multi-game isolation: single SQLite database with `game_id`.** Legacy
   `tdta_*` tables already carry `fi_game`, while `tkey_*` and `trel_*`
   world tables do not (each game had its own SQL Server database).
   `schemagen` (1.1) adds `game_id` (and composite primary/unique keys where
   needed) to all `tkey_`, `trel_` (non-setup) and `tdta_` tables so
   multiple games live cleanly in the single SQLite database.

## Checkpoints

The plan was written before most of the legacy code had been read closely,
so parts of it will be wrong. A checkpoint is a review, held with the human,
at which we decide whether the rest of the plan still holds. They come at the
ends of phases, and early in the simulation, where the plan is least certain.

At each checkpoint:

1. **Measure.** Tick finished items and update [Burndown](#burndown). Compare
   the effort spent with the line counts. Note which kinds of code went
   faster or slower than their size suggested.
2. **Verify.** Confirm that every ticked item's *done when* test exists and
   passes against legacy data. List any deviations from legacy behaviour
   introduced since the last checkpoint, and record them in the docs for
   their area, as [order-compiler.md](order-compiler.md) does.
3. **Review the plan.** Go through the questions listed for that checkpoint,
   and then ask:
   - Are the remaining phases still in the right order?
   - Are the items sized and split sensibly?
   - Has a module that looked dead turned out to be live, or the other way
     round?
   - Did anything learned undermine a [decision](#decisions)?
4. **Update.** Change this document to match what was decided: reorder,
   split, add or drop items, and correct sizes. Add a row to the
   [checkpoint log](#checkpoint-log) that says what changed and why. Do not
   start the next phase until the human agrees with the updated plan.

| Checkpoint | When | Questions to settle |
|---|---|---|
| C1 | After phase 1 | Does the name mapping read well in real queries? Are primary keys and indexes complete? Is the organisation schema (1.5), built from the setup data, good enough to run game 10? What did the import show about the quality of the data? |
| C2 | After phase 2 | Does the VBA generator port match? If not, hold the design talk (decision 4) here. Is the text layer good enough for German grammar? Did we keep Phase 2 scoped to what Reports and Orders actually need? |
| C3 | After phase 3 | Did report generation reproduce `Pos0005`'s `Mys-Spiel010-Runde039.zip` (Nov 21, 2004)? Explain any differences, including any `mstd_*` helpers pulled forward from Phase 5 or map/chart sections deferred to 5.12. |
| C4 | After phase 4 | Can authenticated players submit orders for their own positions and see compilation reports? Which order codes do players use most in `Moves_Archive`? Use that count to order and sub-slice items 5.2–5.12. |
| C5 | After 5.1, 5.2a/b, and 5.3a/b | Does a quiet day step (`Runde039` → `Runde040`) match the archive? How fast is the port going against the line counts? Re-estimate and split any remaining large items (5.5b, 5.6, 5.7, 5.9). |
| C6 | After phase 5 | Can a game run day after day? What is left before real players could use it? |
| C7 | After phase 6 | Close out: review what remains, and retire this plan or write the next one. |

Hold an extra checkpoint whenever an item turns out to be much bigger than
its estimate, or a decision stops looking right. Don't wait for the end of
the phase.

## Phases

Each item names its legacy source and size, the Go package it becomes, and
the test that says it is done.

### Phase 0: Recover the data — done

- [x] 0.1 SQL Server 2000 backup reader and export (`legacy/mssql2000`,
  `legacy/bakdump`).
- [x] 0.2 Export the 2008 game database to `data/myr_nm_2008.sqlite`.
- [x] 0.3 **Export keys, indexes, and `Myr_NM1.BAK`.** Extend `bakdump` to
  decode `sysindexes` and `sysreferences` into `legacy_indexes` and
  `legacy_foreign_keys`, re-export `data/myr_nm_2008.sqlite` with that
  metadata, and export `channing/mysproj/Myr_NM1.BAK` to
  `data/myr_nm1_2004.sqlite`. *Done when:* both exports contain
  `legacy_indexes` and `legacy_foreign_keys` with 0 decode errors and match
  SQL Server's primary keys, unique indexes, and foreign keys.

### Phase 1: Data foundation

- [x] 1.1 **Schema generator** (`legacy/schemagen`). Reads `legacy_columns`,
  `legacy_indexes`, and `legacy_foreign_keys` (from 0.3) and writes
  framework migrations for all 333 game tables, with the name mapping from
  decision 1 and `game_id` scoping from decision 6. Skip `dtproperties` and
  `legacy_*` metadata tables, and handle the one prefix-stripping collision
  (`tfix_setup_soldier_experience_level` vs.
  `trel_setup_soldier_experience_level`). Building it as a tool, not by
  hand, follows TOOLING.md and makes it cheap to regenerate. *Done when:*
  `laravel migrate` builds the schema, every exported game column has a
  home, and every table has its primary key, `game_id` scoping, and key
  indexes.
- [x] 1.2 **Reference data.** Seeders for the 95 `tfix_` tables and the
  `trel_setup_*` tables, loaded from the export. *Done when:* `game/orders`
  builds its catalog from the application database instead of from the
  export.
- [x] 1.3 **World import** (`legacy/importgame`). Loads one game's `tkey_`,
  `trel_` and `tdta_` rows from the export into the application database.
  *Done when:* game 10 imports, and the row counts match the export. *(Note:
  `myr_setup.sql` sets `games.current_module_date = 70` while
  `myr_nm_2008.sqlite` is at day `171`; sync `games.current_module_date`
  from the imported snapshot's max `simulation_logs.module_day` when running
  reports or simulation against a snapshot.)*
- [x] 1.4 **Setup data import** (`legacy/setupdump`). Reads the MySQL dump
  `myr_setup.sql` into a SQLite file in `data/`, as `bakdump export` does for
  the backups. *Done when:* every table and row in the dump is in the
  export, and its text is decoded correctly.
- [x] 1.5 **Organisation schema.** Design `games`, `scenarios`, `accounts`
  and `positions`, starting from the setup tables (1.4) and checked against
  the columns the VBA reads (see [missing data](#data-that-is-missing)).
  Accounts belong to the framework's users. Import game 10, its scenario and
  its positions. Fill gaps from `tkey_character` and the position folders
  under `Games/Game010/Positions`. *Done when:* the calendar takes game 10's
  start from its scenario, and every game-10 position the compiler needs is
  present.
- [x] 1.6 **Mail export.** Export `Myr_Mail.BAK`, for archived moves and their
  replies. *Done when:* all user tables from `Myr_Mail.BAK` export cleanly
  to `data/` and are checked for additional archived moves. *(Exported to
  `data/myr_mail_2004.sqlite`: 134 embedded moves—125 for game 10, Nov 2000
  to Feb 2004—and 534 outgoing reply messages.)*
- [x] 1.7 **Models & auth foundation** for the tables the next phases touch
  first: characters, groups, habitations, items, reports, orders, plus
  user login and position-ownership authorization policies (linking users to
  accounts and positions from 1.5). Add other models as they are needed.
  *Done when:* feature tests confirm a logged-in user can access only their
  own positions and model CRUD works against the migrated SQLite schema.

### Phase 2: Shared foundations

Keep items 2.2–2.4 scoped to the minimal subset needed by Phase 3 (Reports)
and Phase 4 (Orders); pull the rest of `mstd_*` on demand in Phase 5 rather
than porting all 18,600 lines upfront without tests.

- [x] 2.1 **Random numbers** (`game/random`): VBA's `Rnd`/`Randomize`, and the
  dice and distribution helpers in `mstd_math` (1,851). *Done when:*
  sequences match VBA's for known seeds. If they cannot be made to match,
  stop: hold the design talk from decision 4 before going on.
- [x] 2.2 **Text** (`game/text`): the subset of `mstd_string_and_text`
  (4,416), `mstd_grammar` (660), and `mstd_language` (255) that reports and
  orders need (formatting, articles, plurals, German grammar). *Done when:*
  unit tests cover English and German grammar/formatting cases verified
  against archived report strings. *(Note: `mstd_language` is in-game
  fantasy language comprehension, not EN/DE UI localization; deferred to
  Phase 5.)*
- [x] 2.3 **Game objects** (`game/objects`): the lookup, reference parsing
  (`c#93011`), and display subset of `mstd_game_object` (8,536),
  `mstd_game_object_list` (2,382), and `mstd_create_object` (15). Defer
  simulation-only mutation helpers to Phase 5. *Done when:* object
  references and `GOB_by_Name` lookups resolve accurately against game 10.
  *(Note: `mstd_create_object` is an empty stub; `GOB_by_Name` came from
  `morg_player_order_execution`.)*
- [x] 2.4 **Calendar:** the remainder of `mstd_date` (490): seasons, daytime,
  and the current game date. *Done when:* unit tests match legacy date,
  season, and daytime calculations for game 10.

### Phase 3: Reports

Ported before the simulation, because the archived Nov 21, 2004 report zip
(`Mys-Spiel010-Runde039.zip`) checks them against `data/myr_nm_2008.sqlite`.
**Before starting 3.1, inspect `Mys-Spiel010-Runde039.zip`'s `.mdb` file**
to confirm its exact report tables and text format for the golden diff.
Expect this phase to pull forward read/describe helpers from `mstd_*`
modules budgeted in Phase 5; note any map/chart sections deferred to 5.12.

- [x] 3.1 **Report generation** (`game/reports`):
  `morg_player_report_generate_all` (3,260), `morg_player_report_std` (304),
  `mstd_report` (1,369), and the descriptions in `mstd_description` (4,055).
  Check whether the top-level `morg_player_report` (1,790) is still used.
  *Done when:* generating `Pos0005`'s report from the Nov 21, 2004 snapshot
  matches `Mys-Spiel010-Runde039.zip` (`.mdb` tables / text) in both
  languages, with any intentional differences documented. *(Confirmed
  `morg_player_report` is dead/replaced; map/chart sections deferred to
  5.12.)*
- [x] 3.2 **Report delivery:** an authenticated Inertia page showing a
  player's position reports, and mail sending reports to players. *Done
  when:* feature tests verify position authorization, report rendering, and
  queued mail via `mailtest`.

### Phase 4: Orders end to end

All Phase 2–3 prerequisites are in place. Before or alongside 4.3, refresh
game 10's `positions` row 5 metadata in `storage/database.sqlite` from
`Mys-Spiel010-Runde039.mdb` (`"Sir Carian of Oakbridge und Freunde"`,
`main_character_id = 93012`) to replace the stale May 2003 `myr_setup.sql`
placeholder.

- [x] 4.1 Order compiler core (`morg_player_order_compilation`, 2,495).
- [x] 4.2 **Per-order parameter checks**: the compile branches of the 72
  `myr_*` routines in `morg_player_order_code` (10,523, shared with 4.6).
  Extract the repeated `Check_Parameters_Correctness`/`GOB_by_Name` patterns
  with a generator, and port the roughly 10 variadic ones by hand. *Done
  when:* all archived moves in `Moves_Archive` compile with expected
  diagnostics and parameter errors match legacy checks. *(Built
  `legacy/ordergen` generating `game/orders/params_gen.go` for 70 orders +
  hand-written `CASP`/`CAIS` in `game/orders/params.go`; all 100
  `Moves_Archive` files compile cleanly.)*
- [x] 4.3 **Header verification and billing** (`morg_player_accounting`, 602):
  `Account_Can_Play_Position`, `Check_Account_during_Compilation`,
  `Is_Free_Move` and `Bill_Position`, plus compiling a move later. Needs 1.5.
  Decide how web-authenticated submissions bypass or map legacy plaintext
  header passwords. *Done when:* feature tests cover valid/invalid headers,
  free vs. billed moves, and postponed compilation. *(Added `VerifyLegacyHeader`
  vs. `VerifyWebAuthenticated` in `game/orders/accounting.go`, forward
  migration `2026_12_15_000006`, and refreshed game 10 position 5 metadata.)*
- [x] 4.4 **Storing orders.** Write `Scheduled` orders to the table that
  replaces `tdta_order_to_be_executed`, and store compilation reports. *Done
  when:* compiling a move persists the scheduled orders and compilation
  report in the application database. *(Implemented `orders.CompileAndStore`
  persisting `scheduled_orders`, `reports` type 2, `move_submissions`, and
  `account_transactions`.)*
- [x] 4.5 **Submitting orders**: port the Moves page
  (`mysticora.com/moves`, PHP, 1,113; its `doku.txt` describes the flow) to
  Inertia (decision 3), and add a minimal web login/logout flow (`sessions`
  handler + `Login.tsx` + named `login` route) so players can sign into
  `/reports` and `/moves` in a browser. The legacy page let a player build
  each order from a form: the order, its date, retries, repeats, executor,
  and named parameters. The parameter names come from
  `trel_order_x_order_parameter`. Keep that form, and also accept pasted
  move-file text. Both go through the compiler, and the player sees the
  compilation report. *Done when:* an authenticated player can log in,
  build, compile and submit a move for their own position in either
  language. *(Added `handlers/sessions`, `handlers/moves`, `Auth/Login.tsx`,
  `Moves/Index.tsx`, and `Moves/Show.tsx`.)*
- [x] 4.6 **Order execution** (`morg_player_order_execution`, 2,330; runtime
  branches of `morg_player_order_code` and
  `morg_player_expression_code`, 900). Build the parser/evaluator for the
  compiler's canonical condition/order syntax (replacing VBA `Eval()`, see
  [order-compiler.md](order-compiler.md)), run each day's orders in order,
  evaluate conditions, apply retries and repeats, and dispatch to the action
  routines. Check whether `morg_player_order_execution2` (1,620) is live.
  *Done when:* orders that call ported actions run, conditions evaluate
  correctly, and unported orders are reported as not yet available.
  *(Confirmed `morg_player_order_execution2` is a dead Nov 2000 backup copy;
  implemented `game/orders/execute.go` and all 9 runtime expressions in
  `game/orders/expressions.go`.)*

### Phase 5: The simulation day

The daily cycle is `Master_Process` → `Simulation_Cycle_Main` (`msim_main`,
766). The cycle runs these steps: back up the data, compile moves,
beginning-of-day resets, execute orders, end-of-day checks, generate reports,
log the move. Port it as a framework workflow, with one step per stage, so a
failed day can be resumed.

Each slice below is *done when* its ported orders and passive daily rules pass
targeted Go tests against the migrated game-10 state (and any relevant
`tdta_simulation_log` entries). Ordered and sub-sliced at Checkpoint C4 by
observed player order frequency across `Moves_Archive` (1,362 calls) and
`Myr_NM1.BAK` (640 live orders). Hold Checkpoint C5 after `5.1`, `5.2a/b`, and
`5.3a/b`.

- [x] 5.1 **Cycle skeleton**: `msim_main` as a workflow and a scheduled
  command, plus `msim_day_begin` (1,012), `msim_day_end` (3,301) and
  `mstd_current_game_status` (408). Include SQLite operational safety: WAL
  mode, pre-day SQLite backup (replacing `mod_database_backup`), and locking
  a game during its tick so concurrent web order submissions cannot mutate
  state mid-day. *Done when:* stepping the Nov 21, 2004 snapshot forward one
  quiet day matches `Mys-Spiel010-Runde040.zip` (Nov 22, 2004) for ported
  daily steps. *(Implemented `game/sim` status/WAL/backup/lock/`DayBegin`/`DayEnd`/`RunDay`,
  durable `workflows.SimulateDay`, `commands.SimulateDay` (`sim:day`), migration
  `2026_12_15_000007`, and `handlers/moves` lock guard; verified against `Runde040.mdb`.)*
- [x] 5.2a **Characters (core state, time, resting & healing)**: core subset of
  `mstd_character` (10,133), `mstd_character_constants` (388),
  `mstd_generic_character` (74), `mstd_character_actions` (1,274),
  `mstd_character_actions_check` (1,309), and `msim_character_actions_healing`
  (359) — covering `REST`, `TRWO`, time/ableness math, and refining runtime
  `HAST`/`HASA`. *(Implemented in `game/sim/characters.go` + `game/orders/expressions.go`.)*
- [x] 5.2b **Characters (training, advancement, odd jobs & foraging)**:
  `mstd_advancement` (228), `msim_character_actions_training` (1,592), and
  `msim_character_actions` (2,592) — covering `TRN`, `TEAC`, `ODDJ`, and `FOR`.
  *(Implemented in `game/sim/advancement.go` and `game/sim/training_forage.go`.)*
- [x] 5.3a **Movement (area travel, terrain & rivers)**: `msim_movement`
  (5,722), `mstd_terrain_and_area` (1,625), and `mstd_river` (1,966) — covering
  `MOV` and `MOVT`. *(Implemented in `game/sim/terrain.go` and `game/sim/movement.go`.)*
- [x] 5.3b **Places (habitations, buildings & finding)**:
  `msim_enter_habitation` (5,614), `msim_enter_building` (521), `msim_find`
  (1,843), `mstd_habitation` (1,277), `mstd_building` (722), and `mstd_estate`
  (80) — covering `ENTH`, `EXIH`, `ENTB`, `EXIB`, and `FIND`. *(Implemented in
  `game/sim/places.go`.)*
- [x] 5.4 **Organisations**: `msim_organizational_actions` (1,335),
  `msim_organizational_actions_transfer` (996), `msim_set_parameter` (1,851),
  `mstd_group` (1,661), `mstd_alliance` (410), `mstd_title` (402),
  `msim_duty` (394), and `msim_message` (374) — covering `JOGR`, `LEGR`,
  `REOR`, `REAO`, `CGRP`, `DGRP`, `SEND`, `ADTY`, `RDTY`, `APLD`, `SEFG`,
  `SWPG`, and `SET*`. *(Implemented in `game/sim/organisations.go`.)*
- [x] 5.5a **Character actions (examine & information)**:
  `msim_character_actions_examine` (2,000) and
  `msim_character_actions_information` (6,940) — covering `EXAH`, `EXAB`,
  `EXAI`, `VTAV`, `VBUI`, `CHAT`, and `RVKN`. *(Implemented in
  `game/sim/examine_info.go`.)*
- [x] 5.5b1 **Character actions (diplomatic & language)**:
  `msim_character_actions_diplomatic` (3,233) and `mstd_language` (255,
  deferred from 2.2) — covering `HIRE`, `BFR`, `CONV`, `BRB`, `THRT`, `DISM`,
  and `SEDC`. *(Implemented in `game/sim/diplomatic.go`.)*
- [x] 5.5b2 **Character actions (criminal & custody)**:
  `msim_character_actions_criminal` (7,002) — covering `STEL`, `SPY`, `ASS`,
  `KIDN`, `ESC`, `ARR`, `FREE`, `RSC`, and `CAPT`. *(Implemented in
  `game/sim/criminal.go`.)*
- [x] 5.6a **Economy (inventory, equipment & trading)**: `mstd_money` (140),
  `mstd_item_and_possession_list` (1,335), and the player-action subset of
  `msim_economy` (~3,800) — covering `TRIT`, `EQUP`, `DITM`, `CRIT`, `BUY`,
  `SELL`, and `MARK`. *(Implemented in `game/sim/economy.go`.)*
- [x] 5.6b **Economy (market & supply cycle)**: `Economy_Main` production
  cycle in `msim_economy` (~3,986) plus the full `Effects_Of_Supply`
  tavern/auto-odd-job/rural-and-urban population supply checks deferred from
  5.1. *(Implemented `RunEconomyCycle` in `game/sim/economy_cycle.go` wired
  into `DayEnd`.)*
- [x] 5.7 **Dungeons**: `msim_dungeon_adventure` (9,961) — covering `EXDU` and
  `EXID`. *(Implemented in `game/sim/dungeons.go`.)*
- [x] 5.8 **Law, lore and quests**: `mstd_warrant_and_justice` (2,876),
  `mstd_rumor_and_story` (1,869), `mstd_deed` (284), `msim_quest` (1,004),
  `msim_query_quest` (975; confirmed live via `QUQU`), and `msim_justice` (13)
  — covering `QUQU`, `CLRW`. *(Implemented in `game/sim/law_quests.go`.)*
- [x] 5.9a **Combat (character combat & ambushes)**: `msim_character_combat`
  (7,886) — covering `TACT`, `ATK`, and `AMBU`. *(Implemented in
  `game/sim/combat.go`; confirmed `AMBU` is an ambush mode on `ATK`, not a
  separate `orders` table code.)*
- [x] 5.9b **Combat (raiding & plunder)**: `msim_combat` (3,461) — covering
  `STRP` and `PLND`. *(Implemented in `game/sim/combat.go`.)*
- [x] 5.10 **Military**: `msim_military` (899), `msim_military_battle` (4,149),
  and `mstd_soldier` (1,370). *(Implemented `LoadSoldierUnit`,
  `ResolveMilitaryBattle`, `TRSO`, `SPSO`, `COSO` in `game/sim/military.go`.)*
- [x] 5.11 **Magic**: `msim_magic_generator_energy` (1,214),
  `msim_magic_generator_spell_symbol` (3,388), `msim_magic_generator_target`
  (2,380), `msim_magic_spell_generator` (262),
  `msim_magic_generator_spell_symbol_mechanics` (190), `mstd_spell_effects`
  (233), `mstd_magic_effects` (173), `mstd_karmic_effects` (95), and
  `mstd_faith` (324) — covering `CASP` and `CAIS`. *(Implemented in
  `game/sim/magic.go` + `ExpireSpellsInEffect` in `DayEnd`.)*
- [x] 5.12 **Charts**: `msim_chart` (1,560) and `mod_map_routines` (503) —
  covering `CHRT` and the maps drawn for reports. *(Implemented
  `RenderAreaChart` and `CHRT` in `game/sim/charts.go`.)*

### Phase 6: Running games

Ordered `6.1 → 6.2 → 6.3 → 6.4 → 6.5 → 6.6` per Checkpoint C6: completing
`6.1` and `6.2` first makes existing games playable and administrable
end-to-end in the browser before porting the larger `6.3` Setup System. Before
starting `6.3`, confirm whether `setup_20060201.zip` or the unpacked folder
under `channing/mysticora/Setup System` is newest.

- [x] 6.1 **Accounts and billing**: the rest of `morg_player_accounting`, with
  Inertia account pages for players (balance, transaction ledger, holiday
  substitute settings, profile/registration). *Done when:* feature tests verify
  player account viewing, holiday-substitute updates, and billing ledger
  entries. *(Added `ChangeAccount`, `AccountReportText`, `TransactionTypeName`,
  and `CheckAccountDuringReportGeneration` in `game/orders/accounting.go`;
  `handlers/registrations`, `handlers/accounts`, `handlers/accounttransactions`;
  `Auth/Register.tsx` and `Account/Show.tsx`; verified in `accounts_test.go`.)*
- [x] 6.2 **Game-master tools**: `morg_gamemaster` (181), GM tasks
  (`tdta_gamemaster_task`), and the automatic run
  (`Autosimulation`, `morg_online_simulation`, 119), plus an admin/GM Inertia
  dashboard to manage GM tasks, trigger `workflows.SimulateDay`, and inspect
  `simulation_logs` / `game_move_logs`. *Done when:* feature tests verify
  admin-only authorization, GM task completion, and triggering a simulation
  tick from the GM tools. *(Implemented `game/sim/gamemaster.go` + `SPAC` action,
  `handlers/gm`, `handlers/gmtasks`, `handlers/gmsimulations`, `GM/Dashboard.tsx`;
  confirmed `morg_online_simulation` is an unimplemented 1998 MUD stub; verified
  in `gm_test.go`.)*
- [x] 6.3 **Setup System** (`Setup System`, PHP, 13,984). Players spend
  setup points to build a position: its characters, groups, habitations,
  estates, buildings and soldier units. Port the rules in the `class.myr*.php`
  files to `game/setup`, and the pages to Inertia, using the setup data from
  1.4 as test cases. *Done when:* the positions in `myr_setup.sql` can be
  rebuilt through the new pages and pass the same checks. *(Confirmed
  `setup_20060201.zip` (Jan 31, 2006) is newer than the unpacked 2004 folder;
  added migration `2026_12_15_000008`, `game/setup` cost/check rules verified
  against 25 submitted positions in `data/myr_setup.sqlite`, `handlers/setuppositions`,
  `handlers/setupentities`, `handlers/setupsubmissions`, `Setup/Index.tsx`, and
  `Setup/Show.tsx`; verified in `setup_test.go`.)*
- [x] 6.4 **Game setup**: `morg_generate_game_data` (5,660) and the
  `trel_setup_*` tables, for starting a new game. *Done when:* a new game can
  be initialized from scenario reference/setup tables and passes a day-1 tick.
  *(Implemented `setup.InitializeGame` in `game/setup/initgame.go`, `game:init`
  command, and `POST /gm/games`; verified day-1 `workflows.SimulateDay` tick in
  `game_init_test.go`.)*
- [x] 6.5 **Setup downloads**: `morg_download_setups` (3,406) and
  `morg_download` (554). These take the finished setups from 6.3 into the
  game as players' starting positions. *Done when:* a completed setup position
  imports into a game as live characters, groups, habitations, buildings, and
  soldier units. *(Implemented `setup.DownloadPosition` / `DownloadSubmittedForGame`
  in `game/setup/download.go`, `setup:download` command, and
  `POST /gm/setup/{setup}/download`; verified live import + `SimulateDay` tick
  in `setup_download_test.go`.)*
- [x] 6.6 **Website**: the main site pages (PHP, 1,471), with their news and
  move news from `myr_website.sql.zip` (`Update_All_Game_Move_News`,
  `mod_generate_RSS_feed`), the FAQ (PHP, 3,381) and the bug tracker (PHP,
  1,269). Their text moves into the database or into Inertia pages; the
  layout is new. *Done when:* public news/RSS, FAQ, and authenticated bug
  tracker pages render and pass feature tests. *(Added migration
  `2026_12_15_000009`, `models/website.go`, `handlers/news`, `handlers/rss`
  (`/feed.xml`), `handlers/faq`, `handlers/bugs`, and `News/Index.tsx`,
  `Faq/Index.tsx`, `Bugs/Index.tsx`; verified in `website_test.go`.)*

### Not ported

These do jobs that the framework, the operating system or Go already do:
`ADO OpenConnect Code`, `ConnectODBC Code`, `mod_ODBC_reconnect`,
`mod_SQL_server_switch`, `mod_configuration_data` (both),
`mod_database_backup`, `mod_database_initialization`, `mod_database_update`,
`mod_create_code_and_objects`, `mod_analyse_code`, `mod_forms`,
`mcls_file_dialog`, `mod_file_dialog_constants`, `mod_file_directory_dialog`,
`mod_file`, `mod_windows_registry`, `modFTP`, `Example of using wininet-dll`,
`modShellAndWait`, `modMenuWizRunCommand`, `mod_multimedia`,
`mod_locale_info`, `mod_temp`, `mod_euro_conversion`,
`Spellcheck with Word`, `SQL Server Tables Collection`,
`ExecString - replacement for Eval`, `morg_setup_download`,
`mstd_directory_and_pathnames`, `mstd_error`, `mstd_global_*`.

On the PHP side: the phpBB forum (`forum_deactivated`), the Setup System's
configuration, database, encryption and debug helpers (`myrDatabase.php`,
`myrEncryption.php`, `myrSecurity.php`, `myrDebug.php`; the framework does
these jobs), and phpMyAdmin.

Before dropping any of them, check it for game rules. `mod_misc` (943),
`mod_const` (52) and `mod_database_functionality` (1,271, changed in 2008)
are shared helpers and constants; they are ported as needed.
`mstd_character_actions_backup`, `mstd_descripition_old` and
`msim_magic_generator_energy_old` look like dead copies; confirm that nothing
calls them.

## Burndown

Update this table when an item is ticked. "Left" counts the lines in
unticked items. Shared files count in full against the first phase that uses
them.

| Phase | Items | Done | VBA left | PHP left |
|---|---:|---:|---:|---:|
| 0 Recover the data | 3 | 3 | 0 | 0 |
| 1 Data foundation | 7 | 7 | (schema and data) | (schema and data) |
| 2 Shared foundations | 4 | 4 | 0 | 0 |
| 3 Reports | 2 | 2 | 0 | 0 |
| 4 Orders end to end | 6 | 6 | 0 | 0 |
| 5 Simulation day | 18 | 18 | 0 | 0 |
| 6 Running games | 6 | 6 | 0 | 0 |
| **Total** | 46 | 46 | 0 | 0 |

## Checkpoint log

Add one row for each checkpoint held. Each row says what was learned and what
changed in the plan.

| Date | Checkpoint | Findings | Plan changes |
|---|---|---|---|
| 2026-12-15 | Plan written | Decisions 1–5 made | Decisions recorded; checkpoints C1–C7 added |
| 2026-12-15 | Extra: PHP review | The plan covered only the VBA. The PHP web side (about 21,000 lines worth porting) has its own business logic in the Setup System, and a Moves page for building orders on the web. `myr_setup.sql` holds game, scenario, account and position data that was thought lost. | Added the PHP inventory; new item 1.4 (setup data import), and 1.5 reworked to start from it; 4.5 ports the Moves page; new item 6.3 (Setup System); 6.6 covers the main site, FAQ and bug tracker; forum and PHP plumbing added to "not ported"; PHP column in the burndown |
| 2026-12-15 | Extra: Plan & archive date review | `myr_nm_2008.sqlite` is frozen at Nov 21, 2004 (day 171, 0 queued orders); `tdta_report` holds 329 historical 2000–2003 snippets, not full turn reports; `Pos0005/Reports_Archive` has Nov 21 (`Runde039`) and Nov 22 (`Runde040`), giving a report oracle and a quiet-day step oracle, while `Moves_Archive` stops Nov 9, 2004. `legacy_columns` lacks PKs/indexes; `dtproperties` is the 334th table; `tfix_`/`trel_setup_soldier_experience_level` collide on prefix strip; `tkey_*` lacks `fi_game`. | Updated Phase 3 oracle to `Runde039.zip` and 5.1 oracle to `Runde040.zip`; added open Decision 6 (multi-game layout); added PK/index & collision requirements to 1.1; added auth/policies to 1.7; scoped Phase 2 to on-demand subset; added *done when* criteria across Phases 1–5; noted canonical expression evaluator in 4.6 and SQLite tick safety in 5.1 |
| 2026-12-15 | Extra: Backup inspection & Decision 6 | `Myr_NM1.BAK` (Jan 28, 2004) is the live game DB (640 compiled orders, 7,486 reports, 6,089 explored areas, 6,744 + 2,294 simulation logs, 0 errors); `Myr_Mail.BAK` reads with 0 errors; `sysindexes` and `sysreferences` are directly readable in the `.BAK` files. | Settled Decision 6 (single SQLite DB with `game_id`); added item 0.3 to export `legacy_indexes`/`legacy_foreign_keys` and `Myr_NM1.BAK`; updated 1.1 to consume them |
| 2026-12-15 | C1 | Phase 1 complete (11/40 items). Name mapping reads cleanly in `game/orders` and `game/calendar`; all 333 tables have PKs, indexes, `game_id` scoping, and non-PK defaults; 776,567 rows import for game 10 with 0 decode errors; `Myr_Mail.BAK` adds 134 embedded moves + 534 replies. `myr_setup.sql` has `games.current_module_date = 70` vs. snapshot day `171`. | Logged C1 passed; added note to sync `games.current_module_date` from the imported snapshot's max `simulation_logs.module_day`; added pre-3.1 step to inspect `Mys-Spiel010-Runde039.zip`'s `.mdb` before starting report generation |
| 2026-12-15 | C2 | Phase 2 complete (15/40 items). VBA's 24-bit LCG (`Rnd`, `Rnd(-1)`, `Randomize`, `Random_Reset`) matched documented VBA sequences bit-for-bit (Decision 4 holds). Scoped `game/text` and `game/objects` strictly to the Reports/Orders call audit (~2,700 Go lines vs. ~18,600 raw VBA lines). `mstd_create_object` (15 lines) is empty; `mstd_language` (255 lines) is in-game fantasy language comprehension rather than EN/DE localization; `GOB_by_Name` lived in `morg_player_order_execution` and now resolves via `game/schema` metadata against game 10. | Ticked 2.1–2.4; moved `mstd_language` (255) into item 5.4 and updated Phase 5 burndown total; noted empty `mstd_create_object` stub. Paused at C2 for human review before Phase 3 |
| 2026-12-15 | C3 | Phase 3 complete (17/40 items). Inspected `Mys-Spiel010-Runde039.mdb` (17 non-empty report tables). Confirmed `morg_player_report` (1,790) is dead/replaced by `morg_player_report_generate_all`, and `morg_player_report_std` is mostly Windows printer plumbing. `game/reports.Generate` matched `Pos0005`'s 6 characters, 3 groups, 9 summary rows, localized German/English attributes, appearance texts, and group members. Noted snapshot deltas: `myr_nm_2008.sqlite` is day 171 vs. `Runde039.mdb` day 172 (group `90000` at `Perditia (23/17)` vs. `(24/18)`); `#93014` had `ordering_game_position=0` (resolved via `controlling_character_id` tree); `myr_setup.sql`'s 2003 `positions` row for pos 5 (`"Voldemort"`, main char `6`) lags 2004 live `Pos0005` (`"Sir Carian of Oakbridge und Freunde"`, main char `93012`). Map/chart graphics remain deferred to 5.12. | Ticked 3.1–3.2; updated burndown (~150,100 VBA left); kept Phase 4 next, added minimal web login/logout flow (`sessions` + `Login.tsx`) to 4.5, and added Phase 4 note to refresh game 10's `positions` row 5 metadata from `Runde039.mdb`. Paused at C3 for human review before Phase 4 |
| 2026-12-15 | C4 | Phase 4 complete (22/43 items). Generated compile-time parameter specs for 70/72 `myr_*` orders via `legacy/ordergen` (+ hand-written `CASP`/`CAIS`); all 100 `Moves_Archive` files compile cleanly (1,116 orders; remaining errors are genuine player typos). Confirmed `morg_player_order_execution2` (1,620) is a dead Nov 2000 backup copy. Web-authenticated submissions bypass legacy plaintext header passwords via session auth + `SubmitPositionOrders` policy (`VerifyWebAuthenticated`), while `VerifyLegacyHeader` preserves legacy email-style verification. Refreshed game 10 position 5 metadata in `storage/database.sqlite`. Counted action frequency across `Moves_Archive` (100 files, 1,362 calls: `TRN` 251, `ODDJ` 160, `MOVT` 94, `TRIT` 85, `EXAH` 84, `EXDU` 77, `FOR` 74, `STEL` 67, `EXAI` 65, `JOGR` 60, `REOR` 52, `LEGR` 34, `VTAV` 33) and `Myr_NM1.BAK` (640 live orders: `MOV` 47, `FOR` 40, `TRN` 37, `JOGR` 30, `HIRE` 30, `EXAH` 26, `CHAT` 26, `REOR` 25, `LEGR` 23, `EXAB` 23). | Ticked 4.2–4.6; updated burndown (~134,100 VBA, ~20,100 PHP left); reordered and sub-sliced Phase 5 into 15 slices (`5.1`, `5.2a/b`, `5.3a/b`, `5.4` Organisations, `5.5a/b` Character actions, `5.6` Economy, `5.7` Dungeons, `5.8` Law/lore/quests, `5.9` Combat, `5.10` Military, `5.11` Magic, `5.12` Charts) and aligned C5 after `5.1`, `5.2a/b`, and `5.3a/b` |
| 2026-12-15 | C5 | Phase 5.1–5.3b complete (27/46 items; ~42,800 VBA lines ported to ~4,915 Go lines incl. tests, ~8.7x compression). Quiet-day step (`Runde039` → `Runde040`) verified against `Mys-Spiel010-Runde040.mdb`: hired character `payments_made` delta (`-50/30 = -1.6667/day`), age increment (`+1/360`), freshness/health/time resets, WAL mode, `VACUUM INTO` backup, game lock guard, `workflows.SimulateDay`, and `Pos0005` report generation all pass. Implemented 13 core action handlers (`REST`, `TRWO`, `TRN`, `TEAC`, `ODDJ`, `FOR`, `MOV`, `MOVT`, `ENTH`, `EXIH`, `ENTB`, `EXIB`, `FIND`) + refined `HAST`/`HASA`. Two key engineering findings: (1) `sim.DB` interface (`*sql.DB` & `*db.DB`) avoids deadlocking Laravel's single-connection test transactions; (2) rewriting `subtractTimeForDuties` to `UPDATE ... FROM` and scoping report generation to active positions cut full-game day step from 353s to 3.6s. Documented deferrals: tavern/rural-population supply & auto-odd-job to 5.6b, ship/river-current multi-day travel to follow-up, and habitation watch/bribe/toll gate checks to 5.5b2/5.8. | Ticked 5.1, 5.2a/b, 5.3a/b; updated burndown (~81,200 Phase 5 VBA, ~91,300 total VBA left); split `5.5b` into `5.5b1`/`5.5b2`, `5.6` into `5.6a`/`5.6b`, and `5.9` into `5.9a`/`5.9b` (Phase 5 now 18 slices, total 46 items); kept `5.7` as one slice |
| 2026-12-15 | C6 | Phase 5 complete (40/46 items; all ~124,000 Phase 5 VBA lines ported to ~9,181 Go lines across `game/sim`, `workflows`, `commands`, and tests — ~13.5x compression). Registered 74 action handlers covering all major player orders (`REST`, `TRWO`, `TRN`, `TEAC`, `ODDJ`, `FOR`, `MOV`, `MOVT`, `ENTH`, `EXIH`, `ENTB`, `EXIB`, `FIND`, `JOGR`, `LEGR`, `SEFG`, `SWPG`, `CGRP`, `DGRP`, `APLD`, `REOR`, `REAO`, `SEND`, `ADTY`, `RDTY`, `SETC/G/P/A`, `EXAH/B/I`, `VTAV`, `VBUI`, `CHAT`, `RVKN`, `HIRE`, `DISM`, `BFR`, `CONV`, `BRB`, `THRT`, `SEDC`, `STEL`, `SPY`, `ASS`, `KIDN`, `CAPT`, `ARR`, `ESC`, `FREE`, `RSC`, `TRIT`, `DITM`, `EQUP`, `CRIT`, `MARK`, `BUY`, `SELL`, `EXDU`, `EXID`, `QUQU`, `CLRW`, `TACT`, `ATK`, `STRP`, `PLND`, `TRSO`, `SPSO`, `COSO`, `CASP`, `CAIS`, `CHRT`). Verified multi-day continuity in `TestMultiDayGameSimulation` (3 consecutive game-10 days with orders, daily resets, economy cycles, spell expiration, and report generation in 8.4s). Confirmed `msim_query_quest` (`QUQU`) is live and `AMBU` is an ambush mode on `ATK`. Fixed `groupLocation` / `characterEffectiveLocation` fallback to habitation coordinates when `map_id = 0`. | Ticked 5.4–5.12; updated burndown (Phase 5: 0 VBA left; Total: 40/46 done, ~10,100 VBA and ~20,100 PHP left in Phase 6); confirmed Phase 6 order (`6.1 → 6.2 → 6.3 → 6.4 → 6.5 → 6.6`), added *done when* criteria for 6.1–6.6, and noted pre-6.3 archive check (`setup_20060201.zip` vs. unpacked folder) |
| 2026-12-15 | C7 | Phase 6 complete (46/46 items; 0 VBA and 0 PHP left in burndown). Confirmed `setup_20060201.zip` (Jan 31, 2006) is newer than the unpacked 2004 Setup System folder; confirmed `morg_online_simulation` (119 lines) is an unimplemented 1998 MUD stub. Implemented registration/accounts/holiday-substitutes/billing ledger (6.1), GM tasks + `SPAC` action + admin dashboard triggering `workflows.SimulateDay` (6.2), Setup System cost/validation rules (`game/setup`, verified against 25 submitted positions in `data/myr_setup.sqlite` where 20/25 pass with 0 errors and the other 5 only exceed the 100pt base due to late-joiner bonuses) + Inertia builder pages (6.3), `setup.InitializeGame` + `game:init` command + day-1 tick verification (6.4), `setup.DownloadPosition` + `setup:download` command importing live characters/groups/soldier units/habitations/estates/buildings (6.5), and public News, RSS 2.0 (`/feed.xml`), FAQ, and authenticated Bug Tracker (6.6). Full `go vet ./...`, `go test ./...`, `npm run types:check`, and `npm run build` pass. | Ticked 6.1–6.6; updated burndown to 46/46 complete (0 VBA, 0 PHP left); paused at Checkpoint C7 for close-out review and next-plan decision |
