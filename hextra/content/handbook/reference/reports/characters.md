---
title: "Characters"
weight: 30
---

<!--
source: examrpts/character.pdf (English 2002, German 2001), examrpts/html/Mys-Game010-Turn012-rpt_player_charactera.htm; morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Fill_All_Report_Tables ("characters") and Fill_Report_Table case ttmp_rpt_character, with the constants cn_PLAYER_REPORT_ATTRIBUTE_EXACTNESS = 2.2, ci_PLAYER_REPORT_AGE_EXACTNESS = 0, ci_PLAYER_REPORT_WEALTH_EXACTNESS = 3, ci_PLAYER_REPORT_CARRY_CAPACITY_DIGITS = 2; tkey_character columns in myr_nm_2008.sqlite.
-->

The report "Status - Characters" gives the full state of each of your characters: who they are, their attributes and skills, their health, what they carry and what they wear.
[Characters]({{< relref "/handbook/explanation/characters.md" >}}) explains what the values mean in play.

## When you get it

Every turn, unless your position's **Show Character Data?** setting is off.
It lists every character your position controls, each starting on a new page, with the game date at the top.

## Fields

The fields appear in this order.
Numbers on the attribute scale are rounded to about two figures; see [Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md" >}}).

### Who the character is

| Field | What it shows |
|---|---|
| Character ID | The ID to use in orders, as `c#` and the number. |
| Name Presented | The name others see, built from first name, family name, appellation, origin and title as the character's naming settings say. |
| Class | The [character class]({{< relref "/handbook/reference/character-classes.md" >}}). |
| Class Level | How far the character has advanced in the class, such as 2.20; see [class levels]({{< relref "/handbook/reference/attributes-and-levels.md#class-levels" >}}). |
| Sex | |
| Age | In whole years. |
| Size (m) | Height in meters. |
| Picture | A picture of the character, if there is one. |
| First Name, Family Name, Appellation | The parts of the name. An appellation is a byname such as 'the Wren'. |
| Race | With its ID. |
| Faith, Fanatic? | The character's faith, and whether they are a fanatic. |
| People, Social Class | The nation the character belongs to, and their social class. |
| Origin Habitation, Origin Region | Where the character comes from. |
| Appearance Text | What others see. |
| Background Text | The character's history, or "no text". |
| Greeting Text | How the character greets people. |

### Where the character is and what they are doing

| Field | What it shows |
|---|---|
| Location In Habitation | Where the character's body is: a map area, a habitation, a building, a dungeon or a group. Despite the label, it is not only for habitations. |
| Applying Stealth | How hard the character is trying not to be noticed, from 0% to 100%. |
| Current Health | The share of life points left. At 0% the character collapses. |
| Current Freshness | How rested the character is; never higher than health. |
| Current Equipment | Whether the character is using their **combat** or **travel** equipment. |
| Title Of Choice | The title the character uses in their name. |
| Primary Political Affiliation | The alliance the character belongs to. |
| Controlling Character | The character's direct superior; `nobody (#0)` for the main character. |
| Monthly Pay | What the character is paid each month, in shillings. |
| Payments Made | The pay balance: a positive value is pay made in advance, and a negative value is pay owed. |
| Father, Mother, Married To, Heir | Family. |

<!-- source: Do_Payments_For_Hired_GOBs_Kernel (msim_day_end) subtracts daily pay from dn_payments_made and draws Abs(dn_payments_made) when negative; msim_character_actions_diplomatic and msim_combat read -dn_payments_made as money owed; morg_download_setups and morg_generate_game_data set positive advance payments on generated soldiers. -->

See [Ownership and Location]({{< relref "/handbook/explanation/ownership-and-location.md" >}}) for places and superiors, and [Characters]({{< relref "/handbook/explanation/characters.md#condition-health-freshness-ailments-and-age" >}}) for health and freshness.

### Attributes and standing

The attributes come in four rows of five:

| Row | Fields |
|---|---|
| 1 | Charisma, Intelligence, Supernatural(ism), Willpower, Morality |
| 2 | Consistency, Loyalty, Agility, Beauty, Constitution |
| 3 | Life, Quickness, Strength, Perception, Willpower (see below) |
| 4 | Weight (kg), Divine Grace, Prestige, Authority, Wealth |

For humans an attribute runs from 0 to 6, with 3 the average.
Weight is in kilograms.
Wealth is rounded to three figures and counts the estimated value of all items the character carries, all items held by groups they lead, their directly owned buildings and contents (plus 25% of buildings in estates or habitations they rule), and the productivity value of estates and habitations they rule.
Soldier units are left out of the total.

[Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md#attributes" >}}) describes each attribute, and its [standing]({{< relref "/handbook/reference/attributes-and-levels.md#standing" >}}) section describes divine grace, prestige and authority.

<!-- source: Characters_Estimated_Wealth (msim_day_end): personal items + led-group items + owned buildings (standard_price * condition + building items, * 0.25 if indirectly owned via ruled estate/habitation) + 2 * Estate_Productivity + 5 * Habitation_Productivity; soldier units excluded. -->

The report has a second field labeled **Willpower**, among the standing values.
It is 0 in every example, and it is probably the character's power, mislabeled: the report holds power, and authority is prestige plus power.

<!-- conflict: the label reads "Willpower" (German "Willenskraft") twice. In the German example the second one sits between Prestige and Authority; tkey_character has cf_prestige, cf_power and cf_authority, and no second willpower. -->

### Statuses

These are checkboxes; blank means no.

| Field | Checked when |
|---|---|
| Imprisoned? | The character is in prison. |
| Enslaved? | The character is a slave. |
| Bastard? | The character is of illegitimate birth. |
| Hospitalized? | The character is in hospital or bedridden. |
| Separated Soul? | The character's soul is apart from their body. |
| Currently Moving? | The character is traveling. |
| Traveling Incognito? | The character is using a false name. |
| Allow Item Transfer? | The character accepts items from other positions. |

Change the last two, and the character's stealth, with [set_character_parameter]({{< relref "/handbook/reference/orders/set-character-parameter.md" >}}).

### Possessions and equipment

| Field | What it shows |
|---|---|
| Carry Capacity (kg) | How much the character can carry. |
| Carry Capacity Left (kg) | How much more they can carry. |
| Skills, Effective Level | Each [skill]({{< relref "/handbook/reference/skills.md" >}}) the character has, with its level, such as 1.30. A level below 1 is an amateur. |
| Possession, Amount, Condition, Weight | Each item carried, with its ID, how many, its condition as a percentage, and its weight. Money is an item too: shillings are item 1, food is item 2. |
| Combat Equipment, Travel Equipment | For each set: the clinch weapon, melee weapon, secondary weapon, ranged weapon and mount. |
| Item, Body Zone, Amount | For each set: what the character wears, and on which parts of the body. |

Food and money are what most characters run short of first.
To change equipment, use [equip]({{< relref "/handbook/reference/orders/equip.md" >}}).

### Abilities and conditions

| Field | What it shows |
|---|---|
| Languages, Read/Write?, Fluent? | The languages the character knows. |
| Character Traits | Traits such as "fainthearted"; an extreme trait is shown as "extremely ...". |
| Mutations | Any mutations. |
| Vulnerabilities, Damage Factor | Kinds of damage the character takes more or less of, and by what factor. |
| Ailments | Diseases, poisons and other ailments, such as "hangover". |
| Special Abilities | Abilities the character has by nature. |
| Special Attacks | Natural attacks, with their projection type, range and damage exponent. |
| Spell Symbols | The [spell symbols]({{< relref "/handbook/explanation/magic.md#spell-symbols-and-formulas" >}}) the character knows, with their level and memory cost. |
| Titles | Each title held, with its type, prestige, power, period and expiry, and whether it is hereditary, renounceable, in guardianship or a prototype. |

The formatted status report ends with titles.
When a position also exports its reports as data tables, separate tables list each character's deeds, stories, rumors, advancements, magic use, dislikes and combat tactics.

<!-- source: Myr_Exe.mdb (2004, 2006) MSysObjects has no subreports for these tables; Pos0172 Feb 2008 PDF ends at Titles while Output_Tables_in_Format exports tbl_character_deed, tbl_character_dislike, tbl_character_x_story, tbl_character_x_rumor, tbl_character_x_advancement, tbl_character_x_magic_use_event, tbl_character_x_group_tactic and tbl_character_tactic_inside_group. -->

## Sample

A shortened character, with made-up names:

```text
Character ID  Name Presented              Class        Class Level
         124  Mira 'the Wren'             thief               2.20
Sex     Age     Size (m)
female  19.00   1.74
...
Location In Habitation                          Applying Stealth
Oldbridge (#321)                                           0.00%
Current Health     Current Freshness     Current Equipment
       100.00%               100.00%     travel
Controlling Character            Monthly Pay      Payments Made
Sir Edric of Millbrook (#123)          50.00            -116.67
Charisma  Intelligence  Supernatural.  Willpower  Morality
    3.00          3.00           3.00       3.00      3.00
Consistency  Loyalty  Agility  Beauty  Constitution
       2.60     2.95     4.00    2.40          1.60
...
Skills            Effective Level  Possession         Amount  Condition  Weight
lock picking                 1.00  food (#2)            3.83    100.00%    3.83
spying                       2.00  shilling (#1)         5.7    100.00%   0.128
stealing                     2.50  knife (#145)            1    100.00%     0.4
```

Mira is a good thief (stealing 2.50) but frail (constitution 1.60).
She carries 5.7 shillings and 3.83 units of food.
