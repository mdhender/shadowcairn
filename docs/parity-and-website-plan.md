# Parity & Website Follow-Up Plan

This plan succeeds the retired [porting-burndown.md](porting-burndown.md) after
Checkpoint C7. It integrates every open bug in the [GitHub issues](https://github.com/mdhender/shadowcairn/issues) ([#2](https://github.com/mdhender/shadowcairn/issues/2)–[#7](https://github.com/mdhender/shadowcairn/issues/7))
and the public website gap identified at C7.

## Decisions to Confirm Before Starting (Bug [#7](https://github.com/mdhender/shadowcairn/issues/7))

1. **Faithfulness target:** `game/sim` and `game/reports` are intended to be
   **faithful ports of the legacy VBA rules** (matching Decision 4 of the
   original plan), not simplified reimplementations. Any intentional
   simplification or deferral must be marked with an explicit `// SIMPLIFIED:`
   comment and listed in this document—never silently omitted.
2. **Verification discipline:**
   - Every parity item's *done when* test must assert **legacy VBA formulas,
     constants, and table lookups** (cross-checked against the newest VBA module
     in `channing/mysproj/Program & Game Mechanics/Code/` and the handbook),
     not self-authored Go expectations.
   - No swallowed SQL errors (`if err == nil` ignoring missing tables/columns).
     All queries in `game/sim`, `game/orders`, and `game/reports` must return or
     log errors explicitly.
3. **Busy-day replay oracle:** `data/myr_nm1_2004.sqlite` (exported from
   `Myr_NM1.BAK`, Jan 28, 2004) holds **640 compiled live player orders** in
   `tdta_order_to_be_executed` with `fi_execution_report` links, 7,486 bilingual
   reports in `tdta_report`, and 6,744 simulation log rows. Phase F uses this
   snapshot to verify busy-day execution, report generation, and RNG/order-of-play
   behavior.

---

## Checkpoints

| Checkpoint | When | Questions to settle |
|---|---|---|
| P1 | After Phase A | Are all concrete bugs (#3–#6) and silent SQL-error bugs eliminated? Do `game/reports` character reports match `examrpts/character.pdf` and `Runde039.mdb`? |
| P2 | After Phase B | Does `http://localhost:8000` serve the full Mysticora website with real imported news/FAQ/navigation, and can players configure complete characters in the Setup System? |
| P3 | After Phase C | Do order-of-play shuffling, skill curves, training/teachers, class-level recalculation, loyalty, starvation, and seasons match the legacy VBA formulas? |
| P4 | After Phase D | Do `Economy_Main`, `Effects_Of_Supply`, `HIRE`, and `STRP` match legacy VBA behavior? |
| P5 | After Phase E | Do combat, military battles, magic (`CASP` formula parser + lunar aura), and dungeon exploration match the legacy VBA mechanics? |
| P6 | After Phase F | Does a busy-day replay against `myr_nm1_2004.sqlite` pass without regressions, and is the app ready for live players? |

---

## Phases

### Phase A: Immediate Bug Fixes & Query Hygiene (Bugs [#3](https://github.com/mdhender/shadowcairn/issues/3)–[#6](https://github.com/mdhender/shadowcairn/issues/6))

High-signal, self-contained fixes for confirmed bugs in existing code.

- [ ] **A.1 Fix ambitious trait & audit silent SQL errors (Bug [#3](https://github.com/mdhender/shadowcairn/issues/3)).**
  - In `game/sim/day_begin.go`, change `traitAmbitiousID` from `3` (compassionate)
    to `13` (ambitious), and query the actual migrated table
    `character_x_character_traits` with its real column names instead of the
    nonexistent `character_x_traits`.
  - Audit all `game/sim/*.go` files for `if err == nil` / `_ = db.Query...`
    patterns that silently mask bad table/column names, and add tests that fail
    on schema mismatches.
  - *Done when:* an ambitious character receives the legacy daily time bonus in
    a test against the migrated schema, and zero `game/sim` queries reference
    nonexistent tables or columns.

- [ ] **A.2 Fix `SETG` / `SETC` parameter constant IDs (Bug [#4](https://github.com/mdhender/shadowcairn/issues/4)).**
  - In `game/sim/organisations.go`, replace the hardcoded `1..5` switch cases in
    `ActionSetGroupParam` and `ActionSetCharacterParam` with the real
    `order_constants` IDs from `tfix_order_constant` (e.g., `TACTIC=3`,
    `ALLOW_CHARACTER_TRANSFER=5`, `ALLOW_SOLDIER_TRANSFER=7`, `GROUP_NAME=11`,
    `COMBAT_TACTIC=16`, and all remaining `SETG`/`SETC`/`SETP`/`SETA` constants).
  - *Done when:* feature/unit tests compile and execute `$TACTIC`,
    `$ALLOW_CHARACTER_TRANSFER`, `$ALLOW_SOLDIER_TRANSFER`, `$GROUP_NAME`, and
    `$COMBAT_TACTIC` through `game/orders` → `game/sim` and verify the exact
    target columns update.

- [ ] **A.3 Fix `CASP` argument parsing (Bug [#5](https://github.com/mdhender/shadowcairn/issues/5)).**
  - In `game/sim/magic.go`, fix `ActionCastSpell` so argument 2 is parsed as the
    spell formula (split on `+`, `cs_SPELL_SYMBOL_DIVIDER1`) rather than as the
    target object, and subsequent arguments map to target/parameters matching
    `msim_magic_generator_spell_symbol.txt`.
  - *Done when:* compiling and executing real `CASP` orders from `Moves_Archive`
    parses the caster, `+`-delimited spell symbol formula, and target(s)
    accurately.

- [ ] **A.4 Fix character report formatting & fields (Bug [#6](https://github.com/mdhender/shadowcairn/issues/6)).**
  - In `game/reports/describe.go` and `game/reports/generate.go`, format health
    and freshness as percentages (matching `examrpts/character.pdf` `"Current
    Health 100,00%"`) rather than invented qualitative bands.
  - Add numeric attributes and skill levels rounded with `Report_Round`
    (`cn_PLAYER_REPORT_ATTRIBUTE_EXACTNESS = 2.2` in
    `morg_player_report_generate_all.txt`), plus prestige, power, authority, and
    divine grace to `CharacterReport`.
  - *Done when:* `game/reports` tests verify percentage formatting, rounded
    attributes/skills, and parity with `Runde039.mdb` and `examrpts/character.pdf`.

- [ ] **A.5 Spot-check `bakdump` binary `image` columns (Bug [#1](https://github.com/mdhender/shadowcairn/issues/1) follow-up).**
  - Confirm whether `tfix_coastal_form.do_shape_picture` and
    `tfix_terrain_type.do_editor_picture` (noted in Bug [#1](https://github.com/mdhender/shadowcairn/issues/1)) have clean image
    headers after the `blobSmallRoot` offset-20 fix.
  - *Done when:* verified and documented in issue [#1](https://github.com/mdhender/shadowcairn/issues/1).

---

### Phase B: Public Website & Setup System Completeness

- [ ] **B.1 Shared Mysticora layout & navigation shell.**
  - Create a reusable React layout (`resources/js/layouts/SiteLayout.tsx`) with
    consistent navigation across public pages (`/`, `/news`, `/faq`, `/feed.xml`)
    and authenticated player/GM pages (`/setup`, `/moves`, `/reports`,
    `/account`, `/bugs`, `/gm`), plus EN/DE language switching.
  - *Done when:* all Inertia pages render inside the shared Mysticora layout
    with working navigation links and auth-aware header state.

- [ ] **B.2 Replace `/` (`Welcome.tsx`) with the Mysticora home page.**
  - Replace the Laravel starter `Welcome.tsx` and `handlers/welcome` with the
    real Mysticora landing page: game overview, active games & current in-game
    dates, latest news & move news, quick links to Register/Login/FAQ/RSS.
  - *Done when:* `GET /` renders the Mysticora home page (zero Laravel starter
    copy) and passes feature tests.

- [ ] **B.3 Import legacy website content (`myr_website.sql.zip` & static pages).**
  - Build a seeder/importer (`legacy/websitedump` or seeder) to load historical
    `tdta_news`, `tdta_move_news`, `tkey_link`, and FAQ/rules content from
    `channing/mysticora.com/myr_website.sql.zip` and `channing/mysticora.com/mysticora.com/faq`
    into `news_posts` and `faq_entries`.
  - Add public reference pages (Rules/Overview, Realms, Order Reference) linking
    to or rendering the bilingual reference data.
  - *Done when:* `/news` and `/faq` display real imported Mysticora content in
    English and German rather than empty/placeholder entries.

- [ ] **B.4 Setup System detail sub-forms & late-joiner points.**
  - Extend `game/setup` and `Setup/Show.tsx` with sub-forms for per-character
    skills, traits, languages, spell symbols, and starting items (matching
    `class.myrCharacter.php`).
  - Port `class.myrGame.php::getMaxSetupPoints()` late-joiner bonus points so
    all 25/25 submitted legacy positions in `data/myr_setup.sqlite` validate
    within their true game-date budget.
  - *Done when:* 25/25 submitted positions in `data/myr_setup.sqlite` pass
    `CheckPosition` and `Setup/Show.tsx` supports full character customization.

---

### Phase C: Core Simulation Parity — Daily Engine & Character Mechanics (Bug [#2](https://github.com/mdhender/shadowcairn/issues/2))

- [ ] **C.1 Order of play: `Shuffle_Positions` & serial/parallel split.**
  - Port `Shuffle_Positions` and the two-half serial/parallel execution loop from
    `Modules_2008_02_04_00/morg_player_order_execution.txt` (~lines 375 and 900)
    into `game/orders/execute.go`, using `game/random` so position turn order is
    shuffled each pass.
  - *Done when:* unit tests confirm deterministic position shuffling with a fixed
    VBA RNG seed and proper serial/parallel ordering across multiple positions.

- [ ] **C.2 Legacy skill test curve & learning by doing.**
  - Replace the logistic curve in `UnopposedSkillTestProb` (`game/sim/characters.go`)
    with VBA's `Sharp_Jump_Probability_Curve` (`mstd_math.txt`).
  - Port `Get_Skill_Experience_by_Doing` (`mstd_character.txt`) and wire it into
    skill-using actions.
  - *Done when:* unit tests match `Sharp_Jump_Probability_Curve` outputs and
    verify skill XP accrual from action execution.

- [ ] **C.3 Training (`TRN` / `TEAC`), teachers, and soldier drill.**
  - Port `msim_character_actions_training.txt` (`Modules_2008_02_04_00`):
    - Solo training requires novice level ≥ 1 and progresses at half rate.
    - Teacher-led training enforces `Check_Teachers_Reputation` (teacher must be
      more skilled than pupil).
    - Replace `level = √(exp / (10 * difficulty))` with VBA's
      `Skill_Learning_Curve` (`level = √(exp / 100)` in `mstd_character.txt`).
    - Support soldier unit training under a drill instructor.
  - *Done when:* unit tests cover solo novice restriction, half-rate solo gain,
    teacher reputation check, `√(exp/100)` curve, and soldier unit drill.

- [ ] **C.4 Daily class-level recalculation (`Calc_Class_Level`).**
  - Port `Calc_Class_Level` from `mstd_character.txt` / `msim_day_end.txt`:
    `min(level of best basic skill, level from half the sum of basic-skill XP)`,
    and call it during `DayEnd`.
  - *Done when:* `DayEnd` updates `characters.class_level` matching the VBA
    formula when basic skills advance.

- [ ] **C.5 Loyalty checks (`Loyalty_Check`).**
  - Port `Loyalty_Check` from `mstd_character.txt` and wire it into `DayEnd`
    for unpaid followers/soldiers and into relevant diplomatic/leadership actions.
  - *Done when:* tests verify unpaid followers lose loyalty and can desert
    according to `Loyalty_Check` rules.

- [ ] **C.6 Starvation, water shortage, and seasonal modifiers.**
  - Port full starvation/thirst penalties in `msim_day_end.txt`: `1/30` health
    *and* `1/30` freshness scaled by missing food share, plus `1/5` in dry zones
    with water shortage.
  - Wire seasonal modifiers (`game/calendar` seasons + temperature from
    `day_begin.go`) into harvest growth (`Estate_Food_Production`), foraging
    (`FOR`), and battle/travel weather.
  - *Done when:* tests verify proportional starvation/freshness loss, dry-zone
    water penalty, and measurable seasonal differences in foraging and harvests.

---

### Phase D: Economy, Diplomacy & World Actions Parity (Bug [#2](https://github.com/mdhender/shadowcairn/issues/2))

- [ ] **D.1 Fix `STRP` (`strip_prisoner`) and `HIRE` NPC generation.**
  - Fix `STRP` in `game/sim/combat.go` / `criminal.go`: `STRP` strips a
    prisoner's possessions (per `tfix_order`), not a habitation raid.
  - Update `HIRE` in `game/sim/diplomatic.go` to generate a new NPC when the
    target is `0` (per `msim_character_actions_diplomatic.txt`).
  - *Done when:* tests verify `STRP` transfers a prisoner's items/money to the
    captor and `HIRE` with target `0` spawns and hires a new NPC.

- [ ] **D.2 `Economy_Main` and `Effects_Of_Supply` parity.**
  - Port the core rules of `msim_economy.txt` (`Economy_Main`, ~4,000 lines):
    estate food production (with seasonal factor), taxation, market trade routes,
    and pricing equilibrium.
  - Port `Effects_Of_Supply` (`msim_day_end.txt`) including rural and urban
    population growth/shrinkage and supply shortages.
  - *Done when:* multi-day economy tests verify tax collection, estate harvest
    production, and urban/rural population changes under surplus vs. famine.

- [ ] **D.3 Movement & habitation gate parity (deferred from C5).**
  - Port multi-day ship/river-current travel modifiers (`mstd_river.txt`) and
    habitation watch/toll/bribe gate checks (`msim_enter_habitation.txt`).
  - *Done when:* tests verify river-current travel speeds and habitation entry
    watch/toll enforcement.

---

### Phase E: Combat, Military, Magic & Dungeons Parity (Bug [#2](https://github.com/mdhender/shadowcairn/issues/2))

- [ ] **E.1 Character combat, military battles, and `Transfer_Habitation`.**
  - Port multi-round character combat from `msim_character_combat.txt` (weapons,
    armor, tactics, wounds, morale, retreat, ambush) and wire `ResolveMilitaryBattle`
    (`msim_military_battle.txt`) into `ATK` when groups contain soldier units.
  - Port `Transfer_Habitation` (`msim_combat.txt`, including the 1-soldier-per-150-inhabitants
    garrison requirement) and estate conquest.
  - *Done when:* tests verify multi-round duels, soldier-unit battles triggered
    via `ATK`, and habitation/estate ownership transfer upon conquest.

- [ ] **E.2 Magic engine: lunar aura & spell symbol generator.**
  - Port `Aura_Regeneration` (`msim_magic_generator_energy.txt`, lunar-cycle
    regeneration) and `Local_Aligned_Aura_Of` (`mstd_game_object.txt`, terrain
    and building aura factors).
  - Port the `+`-delimited spell symbol generator and effect resolution from
    `msim_magic_generator_spell_symbol.txt` and `msim_magic_generator_target.txt`.
  - *Done when:* tests verify lunar aura regeneration, local aligned aura
    energy calculation, and multi-symbol `CASP` spells.

- [ ] **E.3 Dungeon adventure parity.**
  - Port `msim_dungeon_adventure.txt` (9,961 lines): level progression, room/lair
    encounters, monster combat integration, traps, treasure generation, and
    retreat/exit mechanics.
  - *Done when:* tests verify multi-level dungeon exploration, monster/trap
    encounters, treasure drops, and `EXID` retreat against `tkey_dungeon` data.

---

### Phase F: Busy-Day Replay Oracle & Production Readiness

- [ ] **F.1 Busy-day replay harness (`data/myr_nm1_2004.sqlite`).**
  - Build an integration test that imports `data/myr_nm1_2004.sqlite` (640 live
    compiled orders), executes a simulation day, and compares execution statuses,
    generated reports, and simulation logs against the archived `tdta_report`
    and `tdta_simulation_log` rows.
  - *Done when:* the replay harness runs cleanly in `go test`, reports zero
    unhandled SQL/runtime errors, and documents any remaining intentional deltas.

- [ ] **F.2 Production operations checklist.**
  - Configure production mail transport (SMTP/SES), queue worker & scheduler
    supervision (`sim:day`, `workflows.SimulateDay`), SQLite WAL & backup
    retention policy, and run a full end-to-end browser smoke test.
  - *Done when:* deployment runbook is documented and smoke-tested locally.
