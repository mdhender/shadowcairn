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
