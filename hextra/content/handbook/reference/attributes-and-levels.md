---
title: "Attributes and Levels"
weight: 60
---

<!--
source: mysticora.com character.html (2001), "Attributes", "Standings", "Statuses"; mysticora.de character.html (2006), "Anmerkungen zu Attributen"; tkey_character columns, tfix_age_phase, tfix_character_class_level in myr_nm_2008.sqlite.
How reports show values: morg_player_report_generate_all (VBA, 2008), Report_Round with cn_PLAYER_REPORT_ATTRIBUTE_EXACTNESS = 2.2 for attributes, skill levels, class level and morale, and quarters for group members' health; the example reports on the website (examrpts/character.pdf, group.pdf).
The "What it affects" column comes from the 2001 and 2006 website and has not been checked row by row against the VBA. Spot checks that hold: constitution and travel speed (msim_movement, constitution_relation_to_race), beauty in diplomatic actions (msim_character_actions_diplomatic), constitution in healing and resting (msim_day_begin Regain_Health and Regain_Freshness).
-->

Character attributes, and how reports show attributes, skills, condition and standing.
[Characters]({{< relref "/handbook/explanation/characters.md" >}}) explains how they work.

## Reports give numbers

The character report gives each attribute, skill level and class level as a number, rounded to about two figures, such as 3.4 or 2.2.
Health and freshness are percentages.
Small differences may be hidden by the rounding, so two characters shown as 3.4 may not be exactly equal.

<!-- conflict: the 2001 rules list words for each attribute, such as "(very) dull, medium, (very) charismatic", and thegame2.html (2006) says the game describes more than it counts. The 2003–2008 report code and the example reports show numbers. The words are kept below as a guide to what low and high values mean. -->

## The attribute scale

For humans an attribute runs from 0 to 6, and 3 is the biological average.
Monsters and exceptional beings can go above 6.
Animals have an intelligence of about 0.5 to 1.
At setup no attribute can go below 0.5; see [setup points]({{< relref "/handbook/reference/setup-points.md#attributes" >}}).

## Attributes

The "Low – high" column gives the 2001 rules' words for each end of the scale.

### Mental

| Attribute | Low – high | What it affects |
|---|---|---|
| charisma | dull – charismatic | Almost all diplomatic actions, leading armies and ruling population. |
| intelligence | stupid – smart | Learning scholastic skills, including scholastic magic; acting without the proper skill. |
| willpower | yielding – strong-willed | Learning some social skills; resisting spells cast on the character; resisting urgent orders. |
| supernaturalism | mundane – supernatural | Learning priestly and magical skills. A high value makes the character more open to magic, including hostile magic. |

### Personal

| Attribute | Low – high | What it affects |
|---|---|---|
| morality | evil – good | The character's moral alignment, chosen from 1 to 9 at setup. |
| consistency | erratic – reliable | How steady the character's decisions are; see [loyalty and control]({{< relref "/handbook/explanation/characters.md#loyalty-and-control" >}}). |
| loyalty | disloyal – loyal | How willingly the character obeys. |

### Physical

| Attribute | Low – high | What it affects |
|---|---|---|
| agility | clumsy – agile | Weapon choice, evasion and damage in combat; learning skills such as legerdemain. |
| beauty | ugly – beautiful | A small bonus to diplomatic actions. |
| constitution | frail – vigorous | Endurance in combat, resistance to disease and poison, and travel speed. |
| life | | How much damage the character can take when fully healthy; depends on size and constitution. |
| quickness | slow – quick | Who acts first in combat, and the chance of fleeing. |
| strength | weak – strong | Carrying capacity, weapon choice and damage in combat. |
| perception | dull – keen | Noticing things. |

The report also gives the character's weight in kilograms and their size in meters.
Size usually follows from the race, and it decides weight and life.

Each skill draws on one or more attributes, which decide how fast the character learns it.
The [skills]({{< relref "/handbook/reference/skills.md" >}}) page lists them.

## Skill levels

A skill level is a number with no upper limit.

| Level | Experience points | Meaning |
|---:|---:|---|
| below 1 | below 100 | amateur: has not properly learned the skill |
| 1 | 100 | novice |
| 2 | 400 | |
| 3 | 900 | |
| 4 | 1,600 | |
| 5 | 2,500 | |

<!-- source: mstd_character Skill_Learning_Curve (VBA, 2008): level = √(experience ÷ 100); gcn_NOVICE_SKILL_LEVEL = 1. -->
<!-- conflict: the 2001 page names five skill levels (beginner, advanced, master, expert, genius) and the 2006 German page says "Anfänger = 1 und Genie = 6". No engine code uses these words; reports give the number. -->

## Class levels

| Level | Name | German |
|---:|---|---|
| 1 | novice | Lehrling |
| 2 | adept | Geselle |
| 3 | master | Meister |
| 4 | expert | Experte |
| 5 | genius | Genie |

Reports give the class level as a number, which can be fractional.
See [character classes]({{< relref "/handbook/reference/character-classes.md#class-levels" >}}), and [Characters]({{< relref "/handbook/explanation/characters.md#character-classes-and-class-levels" >}}) for how it is worked out.

## Age

| Age phase | German |
|---|---|
| very young | sehr jung |
| young | jung |
| middle | mittelalt |
| old | alt |
| very old | uralt |

The report gives the character's age in whole years.

## Health and freshness

The character report gives health and freshness as percentages.
At 0% health a character collapses; below 0% they are dying or dead.
The 2001 rules say freshness can never be higher than health, but the engine does not enforce this, and a wounded character is often fresher than healthy.
<!-- source: msim_day_begin Regain_Freshness (VBA, Modules_2004_11_25_00) caps freshness at 1, not at health; in myr_nm_2008.sqlite 16 of the 20 wounded characters have dd_current_freshness > dd_current_health. -->

The group report shows its members' health less exactly, rounded to quarters (0%, 25%, 50%, 75%, 100%) and printed as a word:

| Health | English | German |
|---|---|---|
| 0% or below | dead | tot |
| above 0% to below 12.5% | nearly dead | fast tot |
| 12.5% to below 37.5% | heavily wounded | schwerverletzt |
| 37.5% to below 62.5% | wounded | verletzt |
| 62.5% to below 87.5% | lightly wounded | leicht verletzt |
| 87.5% or above | healthy | gesund |

Because the group report rounds health to quarters before looking up the word, **nearly dead** cannot appear in practice.

<!-- source: Health_Description (mstd_character, VBA); Fill_Report_Table (morg_player_report_generate_all) rounds dd_current_health to 0.25 with Random_Round; confirmed by Mys-Game010-Turn012-rpt_player_groupa.htm ("lightly wounded") and Mys-Spiel010-Runde012-rpt_player_group_german.htm ("verletzt"). -->

## Group morale

The group report gives morale as a number from 1 to 6, such as 2.45, where 3 is average.

<!-- source: examrpts/group.pdf (morale 3 and 2,45); dd_morale rounded by Report_Round. -->

## Standing

| Standing | What it is |
|---|---|
| prestige | Fame or glory, from a high class level and from heroic or unusual deeds. |
| power | Political influence in the game world. |
| authority | Prestige and power added together. |
| divine grace | Rises with deeds that please the character's god, falls with offences, and is spent on prayers for help. |

The character report gives divine grace, prestige and authority as numbers.

<!-- source: examrpts/character.pdf, "Divine Grace", "Prestige", "Authority". The 2001 rules give words for divine grace (damned, cursed, none, blessed, chosen, favorite), which the report does not use. -->
