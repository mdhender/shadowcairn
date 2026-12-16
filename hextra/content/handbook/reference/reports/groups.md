---
title: "Groups"
weight: 50
---

<!--
source: examrpts/group.pdf (English 2002, German 2002); morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Fill_All_Report_Tables ("groups") and Fill_Report_Table cases ttmp_rpt_group, ttmp_rpt_group_member_character and ttmp_rpt_group_member_soldier_unit; cd_PLAYER_REPORT_GROUP_MEMBER_HEALTH_DIGITS (health rounded to quarters).
-->

The report "Status - Groups" gives the state of each group your position leads: its settings, its stock of items, its members and its soldiers.
[Armies and War]({{< relref "/handbook/explanation/armies-and-war.md" >}}) explains groups, strategies and tactics.

## When you get it

Every turn, unless your position's **Show Group Data?** setting is off.
If your position has no groups, the report says "No Groups".

## Fields

| Field | What it shows |
|---|---|
| Group ID | The ID to use in orders, as `g#` and the number. |
| Group Name | A group with no name shows only its ID. |
| Location | Where the group is: a map area, a habitation, a building, a dungeon or a larger group. |
| Leading Character | The group's leader. |
| Max. Leave Behind | The highest share of the group it may leave behind when relocating, entering a town or dungeon, or facing arrest; no order changes it, so in play it stays at 0%. |
| Morale | The group's spirit, such as 2.45, where 3 is average; see [group morale]({{< relref "/handbook/reference/attributes-and-levels.md#group-morale" >}}). |
| Current Strategy | What the group does when it meets a hostile group within the size limits: fight, flee or ambush. |
| Maximum Size, Minimum Size | The size limits, in people, of the hostile groups the current strategy is for. |
| Default Strategy | What the group does otherwise. |
| Operational Feint | How the group disguises itself while traveling. |
| Combat Tactic | The group's tactic. |
| Accept Honor Duel? | Whether to settle a confrontation by a duel of champions. |
| Allow Character Transfer?, Allow Item Transfer?, Allow Soldier Transfer? | Whether the group accepts characters, items or soldiers from other positions. |
| Travel Mode | How the group travels. |
| Currently Moving? | Whether the group is on the move. |
| Cache Hiddeness | How well the group's cache is hidden. |
| Possession | Each item the group holds as a group, with its amount, condition and weight. |
| Applying Stealth | How hard the group is trying not to be noticed, from 0% to 100%. |

<!-- source: tkey_group.dn_max_leave_behind is read by Relocate_GObject_with_Text (mstd_game_object), msim_enter_habitation, msim_dungeon_adventure, msim_movement and mstd_warrant_and_justice (via Max_Leave_Behind / Max_Leave_Behind_Exceeded in mstd_group), but Set_Group_Parameter (msim_set_parameter) does not expose it, so it stays at 0%. -->

Change the settings with [set_group_parameter]({{< relref "/handbook/reference/orders/set-group-parameter.md" >}}).
The tactic, honor duel and feints have no effect in the engine; see [Armies and War]({{< relref "/handbook/explanation/armies-and-war.md" >}}).

### Group Members

One line for each character in the group.

| Column | What it shows |
|---|---|
| Character ID, Name Presented | The member. |
| Imprisoned? | Whether the member is a prisoner. |
| Current Health | How healthy the member is, as a word such as "healthy" or "injured". |
| Character Tactic Ordered | The tactic you ordered for the member inside the group. |

The group report shows health less exactly than the character report: the engine rounds it to quarters before printing it as a word.
The six bands in `Health_Description` are **dead** (0% or below), **nearly dead** (below 12.5%), **heavily wounded** (below 37.5%), **wounded** (below 62.5%), **lightly wounded** (below 87.5%) and **healthy** (87.5% or above).
Because health is rounded to quarters first (0%, 25%, 50%, 75%, 100%), the group report in practice prints **dead**, **heavily wounded**, **wounded**, **lightly wounded** or **healthy**.

<!-- source: Fill_Report_Table rounds dd_current_health with Random_Round to multiples of 0.25; Health_Description (mstd_character) maps <=0 dead/tot, <0.125 nearly dead/fast tot, <0.375 heavily wounded/schwerverletzt, <0.625 wounded/verletzt, <0.875 lightly wounded/leicht verletzt, else healthy/gesund. English Turn 12 group example (Mys-Game010-Turn012-rpt_player_groupa.htm) prints "lightly wounded"; German Turn 12 example prints "verletzt". -->

### Soldier units

One line for each soldier unit in the group.

| Column | What it shows |
|---|---|
| Soldier Unit ID | |
| Soldier Type | |
| Amount | How many soldiers. |
| Exp. Level | Their experience, rounded like an attribute. |
| Unwounded | The share of them unwounded, rounded to quarters. |
| Daily Pay | Their pay per day. |
| Equipped? | Whether they are equipped. |
| Prisoners? | Whether they are prisoners. |
| Owning Character | The character who owns them. |

<!-- source: Fill_Report_Table case ttmp_rpt_group_member_soldier_unit; the examples have no soldiers. -->

## Sample

```text
                       Status - Groups
              Game Date: 10th of Ice moon 501 A.R.
Group ID   Group Name
     456   Edric and friends
Location
Oldbridge (habitation #321)
Leading Character                Max. Leave Behind     Morale
Sir Edric of Millbrook (#123)                0.00%       2.45
Current Strategy   Maximum Size  Minimum Size  Allow Character Transfer?
no strategy             1000000             0
Default Strategy   Operational Feint           Allow Item Transfer?
flee               no operational feint
...
Possession                  Amount  Condition  Weight (kg)  Applying Stealth
shilling (#1)                 90.9    100.00%         2.04             0.00%

Group Members
Character ID  Name Presented        Imprisoned?  Current Health
         124  Mira 'the Wren'                    healthy
```
