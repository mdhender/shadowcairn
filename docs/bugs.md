# Bugs found in shadowcairn

Bugs found in `shadowcairn` while building player documentation.

## 1. bakdump: some `text`/`ntext` values come out shifted by two bytes *(Fixed)*

**Found:** 2026-12-15, while generating the reference pages.
**Fixed:** 2026-12-15 (`legacy/mssql2000/lob.go`: `blobSmallRoot` payload starts at offset 20, not 18).
**Where:** `legacy/mssql2000` (the SQL Server 2000 backup reader), as used by `legacy/bakdump export`.
**Affects:** `data/myr_nm_2008.sqlite`, `data/myr_nm1_2004.sqlite`, `data/myr_mail_2004.sqlite`, and `storage/database.sqlite` (all re-exported/re-imported with 0 NUL-shifted `text`/`ntext` values and 70/70 `tfix_skill` descriptions matching `myr_setup.sqlite`).

### What happens

For some values in `text` and `ntext` columns, the exported value starts two bytes too early.
The value has the right length, but it begins with two NUL bytes and loses its last two bytes.

The original value `used for Set_Group_Parameter` (28 bytes) is exported as `\0\0used for Set_Group_Paramet` (28 bytes).

The NUL bytes also hide the problem: SQLite's `length()` and most string functions stop at the first NUL, so a damaged value looks empty.

### Evidence

Clean copies of some of these values exist elsewhere, which allows a direct comparison.
`myr_setup.sqlite` (exported from the MySQL setup database, not from a `.BAK`) holds the skill descriptions for the same game.
All 20 damaged values in `tfix_skill.dm_skill_description` are exactly `b"\0\0" + clean[:-2]`, with the same length as the clean value.
The 2003 `channing/mysproj/orders.mdb` has clean copies of 126 of the damaged order constant descriptions, and all 126 show the same pattern.

Values are not damaged because they are long: undamaged values in the same columns run up to 23,347 bytes, and damaged ones can be very short.

To reproduce, count values containing a NUL byte:

```sql
SELECT count(*) FROM tfix_skill
WHERE instr(CAST(dm_skill_description AS BLOB), x'00') > 0;   -- 20 of 71
```

### Extent

Damaged values in `myr_nm_2008.sqlite`, out of the column's non-null values:

| Column | Damaged |
|---|---:|
| `tkey_text.dm_text` | 1544 of 8179 |
| `tkey_text.dm_text_german` | 1672 of 12902 |
| `tdta_report.dm_text` | 188 of 324 |
| `tdta_report.dm_text_german` | 2 of 324 |
| `tkey_deed.dm_gamemaster_note` | 111 of 148 |
| `tkey_story.dm_facts_behind_story` | 36 of 63 |
| `tfix_order_constant.dm_description` | 137 of 137 |
| `tfix_skill.dm_skill_description` | 20 of 71 |
| `tfix_skill.dm_skill_description_german` | 13 of 71 |
| `tfix_historic_event_type.dm_explanation_text` | 10 of 42 |
| `trel_setup_game_object.dm_special_rule` | 8 of 8 |
| `tfix_advancement.dm_explanation_text` | 6 of 10 |
| `tfix_character_trait.dm_effect_information` | 6 of 20 |
| `tfix_character_trait.dm_effect_information_german` | 6 of 20 |
| `tfix_character_class.dm_class_description` | 5 of 33 |
| `tfix_character_class.dm_class_description_german` | 4 of 33 |
| `tfix_character_tactic.dm_explanation` | 5 of 11 |
| `tfix_special_attack.dm_explanation` | 4 of 14 |
| `tfix_karmic_sign.dm_kamic_sign_description` | 2 of 9 |
| `tfix_order.dm_description` | 2 of 97 |
| `tfix_order.dm_description_german` | 1 of 66 |

That is about 3,800 values in 21 `text`/`ntext` columns.
The `image` columns `tfix_coastal_form.do_shape_picture` and `tfix_terrain_type.do_editor_picture` also contain NUL bytes, but they hold binary pictures, so the count says nothing about them.
They may still be worth checking for the same shift.

`tkey_text` holds the texts the game writes into reports, so the simulation and report port will need this fixed.

### Likely cause

The reader seems to take the value's start two bytes too early for some storage layout of LOB data, probably by not skipping a two-byte header or counter on one kind of text fragment.
The length it reads is right; only the start offset is wrong.
Since some values in each column come out right and others do not, comparing the page and fragment structure of a damaged value with an undamaged one in the same column should show which layout is mishandled.
`tfix_skill.dm_skill_description` is a convenient test case: 71 rows, 20 damaged, and clean copies in `myr_setup.sqlite` (`tfix_stp_conf_skill`, `fi_game = 10`, matched on `id_skill`).

## 2. game/sim: Phase 5 leaves out much of the legacy rules

**Status:** open.
**Found:** 2026-12-15, while checking the handbook's open questions against `game/sim`.
**Where:** `game/sim`, and the Phase 5 entries in `docs/porting-burndown.md`.

The burndown marks all of Phase 5 done, and the Go files say they implement legacy routines ("implements myr_TRaiN (TRN) / msim_character_actions_training.Train").
But Phase 5 is a short reimplementation: about 124,000 lines of VBA became about 9,000 lines of Go (the burndown's own figure).
For example, `dungeons.go` has 223 lines against 9,961 in `msim_dungeon_adventure`, and `combat.go` has 190 against about 11,000 in `msim_character_combat` and `msim_combat`.
Many legacy rules are missing or replaced with invented ones, with no TODO or "simplified" marker to say so.

`VBA/` below is `channing/mysproj/Program & Game Mechanics/Code/`.

| Area | Go | Legacy VBA |
|---|---|---|
| Order of play | `game/orders/execute.go` runs all orders in one sorted loop and says it "Matches legacy Execute_Orders_SQL_string". | `VBA/Modules_2008_02_04_00/morg_player_order_execution.txt`: the sorted query only builds each position's queue; `Shuffle_Positions` (around line 375) reorders positions at random on every pass, and serial and parallel orders run in two halves around the parallel set (around line 900). |
| Training | `training_forage.go`: no teacher needed, no check that the teacher is better, level = √(exp ÷ (10 × difficulty)); soldier units rejected ("unsupported TRN pupil type"). | `msim_character_actions_training.txt`: training alone needs novice level 1 and runs at half rate; the teacher must be better than the pupil (`Check_Teachers_Reputation`); level = √(exp ÷ 100) (`mstd_character.txt`, `Skill_Learning_Curve`); soldier units train under a drill instructor. |
| Learning by doing | missing | `mstd_character.txt` `Get_Skill_Experience_by_Doing` |
| Class level | never recalculated | `msim_day_end.txt` calls `Calc_Class_Level` daily: min(level of the best basic skill, level from half the sum of basic-skill experience). |
| Loyalty | no loyalty check anywhere | `mstd_character.txt` `Loyalty_Check`, called from many actions and for unpaid followers at day end. |
| Starvation | 1/30 health a day | also 1/30 freshness, scaled by the share of food missing, 1/5 in dry zones with a water shortage (`msim_day_end.txt`). |
| Seasons | only used to read a temperature that is then ignored (`day_begin.go`) | harvest growth factor (`msim_economy.txt` `Estate_Food_Production`), foraging, battle weather. |
| Economy cycle | `stepMarketsOnce`, about 100 lines; no taxes, trade routes or population effects | `msim_economy.txt` `Economy_Main`, about 4,000 lines; `Effects_Of_Supply` in `msim_day_end.txt`. The burndown's 5.6b note says the "full Effects_Of_Supply" was ported, but no population effect exists in Go. |
| Hire | needs an existing character | `Hire` generates an NPC when the target is 0 (`msim_character_actions_diplomatic.txt`). |
| Battles | `ResolveMilitaryBattle` is only called by its test; `attack` is a duel between the first member of each side and never transfers a habitation or estate. | `msim_military_battle.txt`, `msim_combat.txt` `Transfer_Habitation` (one soldier per 150 inhabitants). |
| strip_prisoner | `combat.go` treats `STRP` as a raid on a habitation. | `STRP` takes a prisoner's possessions (see `tfix_order`). |
| Aura | flat 0.1 regeneration a day; `cast_spell` uses `areas.magic_flux` | lunar-cycle regeneration (`msim_magic_generator_energy.txt` `Aura_Regeneration`); terrain and building aura factor feed spell energy (`mstd_game_object.txt` `Local_Aligned_Aura_Of`). |

The handbook describes the original rules and is meant to serve as the check on the port, so each row is a gap in the port.
See #7 for the question this raises about Phase 5 as a whole.

## 3. game/sim: the ambitious trait never applies

**Status:** open.
**Found:** 2026-12-15.
**Where:** `game/sim/day_begin.go`, the ambitious-trait preload for daily time.

- `traitAmbitiousID = 3`, but trait 3 is compassionate; ambitious is 13 (`SELECT * FROM tfix_character_trait WHERE id_character_trait IN (3,13)`).
- The query reads `character_x_traits` with columns `trait_id` and `trait_value`, which do not exist; the migrated table is `character_x_character_traits`.
  The query error is ignored (`if err == nil`), so no character gets the bonus and nothing reports it.

## 4. game/sim: set_group_parameter and set_character_parameter use the wrong parameter numbers

**Status:** open.
**Found:** 2026-12-15.
**Where:** `game/sim/organisations.go`, the `SETG` and `SETC` handlers.

The handlers switch on their own numbers, 1 to 5, but the order constants resolve to the values in `tfix_order_constant`:

```sql
SELECT id_order_constant, ds_order_constant_value FROM tfix_order_constant
WHERE id_order_constant IN ('TACTIC','ALLOW_CHARACTER_TRANSFER','ALLOW_SOLDIER_TRANSFER','GROUP_NAME','COMBAT_TACTIC');
-- TACTIC 3, ALLOW_CHARACTER_TRANSFER 5, ALLOW_SOLDIER_TRANSFER 7, GROUP_NAME 11, COMBAT_TACTIC 16
```

So `set_group_parameter(g, $TACTIC, ...)` sets `allow_soldier_transfer` (case 3), and `$ALLOW_CHARACTER_TRANSFER` (5) overwrites the group's name.
`set_character_parameter` has the same problem: `$COMBAT_TACTIC` is 16, but the handler uses 5.

## 5. game/sim: cast_spell reads the formula as the target

**Status:** open.
**Found:** 2026-12-15.
**Where:** `game/sim/magic.go`, the `CASP` handler.

The order syntax is `cast_spell(<caster>,<formula>,...)`, but the handler takes the parameter after the caster as the target.
The formula is never parsed; the legacy parser splits it on `+` (`VBA/Modules_2004_11_25_00/msim_magic_generator_spell_symbol.txt`, `cs_SPELL_SYMBOL_DIVIDER1`).

## 6. game/reports: health words that the legacy reports never used

**Status:** open.
**Found:** 2026-12-15.
**Where:** `game/reports/describe.go`, `DescribeHealth` and `DescribeFreshness`.

`DescribeHealth` says it matches "mstd_description's qualitative bands", but the legacy reports gave health and freshness as percentages.
The example character report on the website (`channing/mysticora.com/mysticora.com/examrpts/character.pdf`) shows "Current Health 100,00%".
The only legacy health words, `Health_Description` in `mstd_character.txt`, use other words and bands ("dead" at 0 or below, "nearly dead" below 0.125, and so on), and no module calls it.
Likewise the legacy report gave attributes and skill levels as numbers, rounded by `Report_Round` (`morg_player_report_generate_all.txt`, `cn_PLAYER_REPORT_ATTRIBUTE_EXACTNESS = 2.2`), while Go's `CharacterReport` leaves out the attributes, prestige, power, authority and divine grace.

## 7. Phase 5 is marked done, but cannot replay a legacy turn

**Status:** open; a question for the agent working in `shadowcairn`.
**Found:** 2026-12-15.
**Where:** `game/sim` and `docs/porting-burndown.md` (Phase 5, Checkpoint C6, Decision 4).

### The discrepancy

One goal of the port is to replay a turn from Channing's databases and get the same results.
The burndown says as much: Decision 4 ports VBA's `Rnd` so that "random rolls" stay "faithful", and it names `Mys-Spiel010-Runde039.zip` and `Runde040.zip` as oracles.

But the C6 checkpoint records Phase 5 as "complete" with "all ~124,000 Phase 5 VBA lines ported to ~9,181 Go lines ... ~13.5x compression".
At that ratio the Go cannot be a port of the VBA's rules, and reading it confirms that it is not: #2 lists rules that are missing or replaced, #3–#5 are plain bugs, and #6 covers the reports.
Some of the differences change results on every day, not just in rare cases:

- the order of play between positions (one sorted sequence instead of a random shuffle each round), which changes who acts first and the order of every later random draw;
- skill tests (`UnopposedSkillTestProb` in `characters.go` is a logistic curve; the VBA uses `Sharp_Jump_Probability_Curve`);
- training, class levels, loyalty checks, starvation and the economy cycle.

The only replay check so far is the quiet day `Runde039` → `Runde040`, with no player orders, so none of this would have shown up.

### What to answer

1. Is `game/sim` meant to be a faithful port of the VBA, as Decision 4 and the replay goal imply, or a deliberate simplification?
2. If faithful: should Phase 5 be reopened, with each slice's *done when* test replaying the legacy routine's results rather than checking Go-only behavior?
3. Which day with player orders can serve as a replay oracle?
   The burndown notes that only a quiet-day pair exists; without a busy day, divergences like the ones above cannot be caught.

### How to reproduce

Compare any slice's Go file with the VBA module it names, for example:

- `game/sim/dungeons.go` (223 lines) against `channing/mysproj/Program & Game Mechanics/Code/Modules_2004_11_25_00/msim_dungeon_adventure.txt` (9,961 lines);
- `game/sim/training_forage.go` `TRN` against `msim_character_actions_training.txt` in `Modules_2008_02_04_00`: the VBA refuses to let a character below level 1 train alone and requires the teacher to be better than the pupil; the Go does neither.

The handbook (`content/handbook/`) now records the original rules with source comments pointing to the VBA, so it can serve as the check.
