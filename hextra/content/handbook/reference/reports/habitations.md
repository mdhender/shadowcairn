---
title: "Habitations"
weight: 60
---

<!--
source: examrpts/habitation.pdf (English 2002); morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Fill_All_Report_Tables ("habitations") and Fill_Report_Table cases ttmp_rpt_habitation (wall length to 3 figures, size converted to hectares) and ttmp_rpt_urban_pop_group.
-->

The report "Status Habitations" gives the state of each habitation (town or city) your position rules: its people, defenses, taxes and laws.
[Economy]({{< relref "/handbook/explanation/economy.md#estates-and-habitations" >}}) explains how habitations work.

## When you get it

Every turn, unless your position's **Show Habitation Data?** setting is off.
If your position rules no habitation, the report says "No Habitations".

## Fields

### The town

| Field | What it shows |
|---|---|
| Hab. ID | The ID to use in orders, as `h#` and the number. |
| Habitation Name | |
| Map, Coordinates | The map number and the area, such as `22 / 16`. |
| Governt. Type | The kind of government, such as capital. |
| Region | The region the habitation belongs to. |
| Appearance Picture | A picture of the town, if there is one. |
| Current Ruler | The title that rules the town. |
| Ruling Building | The ruler's residence. |
| Inhabitants | How many people live there. |
| Size (ha) | The town's area in hectares. |
| Outer Populat. | The share of the population living outside the walls. |
| Hiddeness | How hard the town is to find. |
| Appearance Text | What it looks like from outside. |
| Entry Text | What a visitor sees inside. |
| Background Information | Its history and character. |

### Defenses

| Field | What it shows |
|---|---|
| Fortification Wall Type | Such as town wall, or no fortification. |
| Wall Length (m) | Rounded to three figures. |
| No. Of Towers | |
| Militia | The share of the population serving in the militia. |
| Inner Walls Type, Inner Walls | Any inner fortification. |
| Fortification Condition | The state of the walls, as a percentage. |
| Subsurface D... | Whether the town lies underground or underwater (checkbox, label cut off in the example). |
| On Coast?, On River Or Lake?, Shoreline Percentage | The town's waterside. |
| Watch Value | How well the town is guarded. |

<!-- source: tkey_habitation (schema/game/myr_game.sql) has only the db_subsurface bit flag (dn_subsurface_depth belongs to tkey_building); mstd_habitation (Is_Underground_Habitation, Is_Underwater_Habitation) and msim_character_actions_criminal read db_subsurface as whether the town is under the surface. -->

### Taxes and trade

| Field | What it shows |
|---|---|
| Urban Tax | The tax rate. |
| Legal Charter | The title that grants the town its charter. |
| Military Duty | |
| Infrastruct. | The state of the town's infrastructure. |
| Harbor Entry Fee, Harbor Open? | The harbor, if any. |
| Refuse Payment? | |
| Watch Imports?, Watch Exports? | Whether the gates check goods coming in and going out. |
| Toll On Food, Weapons, Raw Materials, Luxury Goods, Manufactured Goods | The toll on each kind of goods. |

### Laws

The town's laws are checkboxes: whether the guards watch for known criminals, potential criminals, monsters, heathens, the heavily armed, foreigners, a certain race and the diseased, and whether intoxicants, magic, begging, slavery and heavy arms are forbidden.

| Field | What it shows |
|---|---|
| Unwanted Race | The race the guards watch for. |
| Auto-judge Minor Offenses?, Auto-judge Major Offenses? | Whether offenses are judged without the ruler. |
| Local Judge Type | Such as balanced judge. |
| Have Exemption, For Tolls?, For Other Laws? | Exemptions from the tolls and laws. |
| Habitation Map | A map of the town, if there is one. |

When a position exports its reports as data tables, a separate table lists the town's urban population groups: people, race, faith, count, morale, loyalty, tax rate and whether the group is suppressed.
No order changes a town's taxes, tolls or laws; see [Economy]({{< relref "/handbook/explanation/economy.md#design-and-reality" >}}).

<!-- source: Myr_Exe.mdb (2004, 2006) defines rsub_habitation_pop_group, though the 2002 PDF example does not show it; Output_Tables_in_Format exports tbl_urban_pop_group (Pos0172, Feb 2008). -->

## Sample

```text
                     Status Habitations
              Game Date: 10th of Ice moon 501 A.R.
Hab. ID  Habitation Name         Map  Coordinates  Governt. Type
    321  Oldbridge                10      22 / 16  Capital
Current Ruler
Lord of Oldbridge (#77)
Inhabitants   Size (ha)
       4686       91.89
...
Fortification Wall Type      Wall Length (m)  No. Of Towers  Militia
town wall                               4070             18   10.00%
...
Local Judge Type
balanced judge
```
