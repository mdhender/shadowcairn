---
title: "Buildings"
weight: 40
---

<!--
source: examrpts/building.pdf (English 2002, German 2002); morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Fill_All_Report_Tables ("buildings") and Fill_Report_Table case ttmp_rpt_building.
-->

The report "Status - Buildings" gives the state of each building your position holds, such as a house, a tavern or a castle.

## When you get it

Every turn, unless your position's **Show Building Data?** setting is off.
If your position has no buildings, the report says "No Buildings".

## Fields

| Field | What it shows |
|---|---|
| Building ID | The ID to use in orders, as `b#` and the number. |
| Building Name | |
| Building Type | Such as palace, cottage, longhouse or stone circle. |
| Location In Habitation | Where the building stands: a habitation, an estate or a map area. |
| Picture | A picture of the building, if there is one. |
| Site | The kind of spot it stands on, such as "on a solitary hill". |
| Condition | The state of repair, as a percentage. |
| Personal Possession | The character who owns the building personally, or `nobody (#0)`. |
| Titular Possession | The title through which the building is held, or `no title (#0)`. |
| Watch Value | How well the building is guarded. |
| Reputation | The building's reputation. |
| Hiddeness | How hard the building is to find; 0 is in plain sight. |
| Entry Fee | What visitors pay to enter, in shillings. |
| Inhabited? | Whether someone lives there. |
| Working? | Whether the building is in operation. |
| Appearance Text | What it looks like from outside. |
| Entry Text | What a visitor sees inside. |
| Inherent Spell Effect | A spell built into the building. |
| Inherent Miracle | A miracle built into the building. |
| Protective Magic Ward | The strength of its magical protection. |
| Possession | Each item kept in the building, with its amount, condition and weight, how well it is hidden, and any extra trap on it with that trap's hiddeness. |

The formatted status report ends with possessions.
When a position also exports its reports as data tables, separate tables list the building's skills, spell symbols, traps, stories and rewarded deeds.

<!-- TODO: the scale and effect of Watch Value, Reputation and Protective Magic Ward. The examples show watch value 0, reputation 3, hiddeness 0 to 1.5. -->
<!-- source: Myr_Exe.mdb (2004, 2006) MSysObjects has only rsub_building_x_item for buildings; Output_Tables_in_Format exports tbl_building_x_skill, tbl_building_x_spell_symbol, tbl_building_x_trap, tbl_building_x_story and tbl_building_rewarding_deed (Pos0172, Feb 2008). -->

See [Ownership and Location]({{< relref "/handbook/explanation/ownership-and-location.md#land-and-titles" >}}) for personal and titular possession.

## Sample

```text
                      Status - Buildings
              Game Date: 10th of Ice moon 501 A.R.
Building ID  Building Name                 Building Type
        789  the old mill                  town house
Location In Habitation                     Picture
Oldbridge (#321)
Site                           Condition
no unusual site                  100.00%
Personal Possession
Sir Edric of Millbrook (#123)
Titular Possession
no title (#0)
Watch Value   Reputation   Hiddeness
          0            3           0
Entry Fee     Inhabited?   Working?
          0
...
Possession              Amount  Condition  Weight (kg)  Hiddeness  Extra Trap
true bread (#508)            2    100.00%          0.9          0  no trap
```
