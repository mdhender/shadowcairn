---
title: "Events"
weight: 20
---

<!--
source: examrpts/event.pdf (English 2002, German 2002) and examrpts/public_play_position_01/turn000 (setup locality knowledge); morg_player_report_generate_all (VBA, Modules_2008_01_06_00): Fill_All_Report_Tables ("events (tdta_report)"), Fill_Report_GOB_Event_Table, Generate_Setup_Location_Knowledge_Report and its _Rumors sub; mstd_report (Modules_2008_01_12_00): Player_Event_Report_As_Letter, Signature_Name; tfix_report_type in myr_nm_2008.sqlite.
-->

The event report tells you what happened since your last report.
The rules call it the most important report of all.
Your characters, groups and buildings write to you about what they did and saw, and the game adds the compilation report on your move.

## When you get it

Every turn.
It holds every event from the day after your last report up to the current game date, in date order.

Events reach you in two ways: those addressed to your position, and those about your characters, groups and buildings.

<!-- source: Fill_All_Report_Tables selects tdta_report rows for the position, then Fill_Report_GOB_Event_Table adds rows linked to the position's buildings, characters and groups, for dl_module_day from the day after the last report date to Current_Date. -->

## Sections

The events are sorted into sections, each with its own heading.
The game's table of report types gives them this order.

| Section | What it holds |
|---|---|
| Company News | News from the game's publisher; in the VBA, also used when a building pays visitors (such as a tavern paying out). |
| Player Account | Account errors when `set_account_parameter` is given the wrong position ID. |
| Setup Locality Knowledge | First report only: what your characters know about the land around them. See [below](#setup-locality-knowledge). |
| Positional Orders | Results of position-level orders (`set_position_parameter`, valid `set_account_parameter`), and notices to a pupil's position when a teacher is overloaded or not accepting pupils. |
| Order Compilation | The compilation report on each move you sent in. See [Submit a Move]({{< relref "/guide/how-to/submit-a-move.md" >}}). |
| Character Events | What your characters did and saw. |
| Group Events | What your groups did and saw, including their travels and dungeon explorations. |
| Battles | Battles your characters or groups fought in. |
| Building Events | What happened at your buildings. |
| Habitation Events | What happened in your habitations. |
| Estate Events | What happened on your estates. |
| Production | Despite the name, in the surviving VBA this section holds day-end supply and wage events: starvation summaries, automatic odd jobs by characters short of money, and characters or soldiers quitting over unpaid wages. |
| Special Order Results | Errors when `special_action` names an object outside your position (normal `special_action` results go under the acting object's event section). |
| Game World News | News of the world. |

<!-- source: tfix_report_type, di_sequence; Create_Report / Get_Current_Orders_Report callers across vba/: COMPANY_NEWS in Paying_For_Building_Visit (msim_character_actions_information); PLAYER_ACCOUNT in myr_SET_Account_parameter wrong-position error (morg_player_order_code); POSITIONAL_ORDER_EXECUTION in myr_SET_Position_parameter, Get_Current_Orders_Report default, and myr_TEACh teacher-unavailable notices; PRODUCTION in msim_day_end (unpaid wages quitting, automatic odd jobs, starvation reports); SPECIAL_ORDER_RESULTS in myr_SPecial_ACtion wrong-position error. Both the English and German Turn 12 examples show only Order Compilation and Character/Group Events. -->

A section with no events is left out.
The Order Compilation section is left out if your position's **Show Compiler Report?** setting is off.

<!-- source: Fill_All_Report_Tables deletes fi_report_type = gci_REPORT_TYPE_ORDER_COMPILATION rows when db_show_compiler_report is false. -->

## One event

Each event is a short letter or diary entry, laid out like this:

| Part | What it shows |
|---|---|
| Report ID | The event's number. The [pending orders report]({{< relref "pending-orders.md" >}}) uses it to point to an order's event. |
| Order line | The order that caused the event, as you wrote it, such as `forage("c#125",2,,$YES)`. Events that no order caused, such as a daily supply report, have none. |
| Date | The game date of the event, such as "6th of Ice moon 501 A.R.". |
| Sender | "Entry in *name*'s Diary:" if the main character writes; otherwise "From:" and the name and ID of each character, group, habitation or estate the event is about. |
| Text | What happened, told as a story. |
| Signature | "yours most obediently," and the sender's first name. A diary entry has none. |
| Pictures and maps | Pictures of places seen, and a map section of the areas a group traveled through. |

<!-- source: Player_Event_Report_As_Letter (diary entry for the main character, otherwise a From list of characters, groups, habitations and estates and a signature); Signature_Name gives a character's first name, a group's name, "bailiff of" an estate and "steward of" a habitation; Fill_All_Report_Tables copies ds_presentation_line of the connected order into ds_player_order_line; Create_Area_Explored_Maps. -->

<!-- conflict: Signature_Name has the English and German words swapped for estates and habitations, so an English report signs "Büttel von ..." or "Verwalter von ..." and a German one "bailiff of ..." or "steward of ...". -->

The text is written as a story, not as a table.
Amounts are given as the characters would say them: fractions such as "5 3/10 food", and times such as "about three quarters of an hour".

Some events list what was seen in a table, such as the groups and buildings in a town when a character examines it.
Each line gives the object's ID, so you can use it in later orders.

Places and beings your characters sight are also remembered for your position, with their ID, their name and their kind.
The report's table of sightings gives the kind as a number:

| Number | Kind | Recorded by |
|---|---|---|
| 4 | area | [spy]({{< relref "/handbook/reference/orders/spy.md" >}}) |
| 5 | building | spy |
| 6 | character | spy |
| 8 | dungeon | travel, setup locality knowledge, spy |
| 10 | estate | travel, setup locality knowledge, spy |
| 12 | group | spy |
| 13 | habitation | travel, setup locality knowledge, [examine_habitation]({{< relref "/handbook/reference/orders/examine-habitation.md" >}}), spy |

<!-- source: FAQ.txt (German) answers 8 = dungeon, 10 = estate, 13 = habitation for tbl_area_report_sighting. The numbers are tfix_game_object.id_game_object. Fill_Report_Area_Sighting_Table (morg_player_report_generate_all) copies fi_game_object_sighted_type into ttmp_rpt_report_area_sighting. Writers: Area_Sightings (msim_movement), Generate_Setup_Location_Knowledge_Report (habitations, dungeons, estates), Examine_Habitation, and Spy (msim_character_actions_criminal), which records its target whether or not it succeeds. myr_nm1_2004.sqlite holds 788 dungeon, 6,401 estate, 208 habitation, 1 building and 1 group sightings. -->

## Common events

These come up in most turns:

- **Supply report:** a daily summary of who ate, who went hungry, and what was bought or foraged to feed them.
  Your characters buy food and look for odd jobs on their own when they need to.
- **Order results:** one event for each order carried out, with the order line above it.
- **Travel:** for each area a group passes through, its terrain, its region and the habitations and estates sighted there, with a map.

<!-- source: event.pdf (2002) supply reports, revoke_orders, forage, odd jobs, examine_habitation, chat, move and explore_dungeon events. BeginnersGuide1.doc: characters find odd jobs on their own when they need money for food. -->

## Setup locality knowledge

The first report holds one event of this kind: what your characters know about the land around their starting place.
It covers the areas within 4 map areas (straight-line distance, about 40 km) of the main character.

<!-- source: SeaJay.mdb tkey_Mystic_Realms_game.di_setup_location_knowledge_radius = 4 for games 1, 2 and 10; Generate_Setup_Location_Knowledge_Report checks Sqr((x - cx)^2 + (y - cy)^2) <= n_radius. -->

It lists:

1. **Inhabited Towns and Cities:** each habitation in reach, with its ID, its map coordinates and how it looks.
2. **Dangerous Places That People Avoid:** each known dungeon in reach, with its coordinates and how it looks.
   For dungeons close to the starting place, it may also say what lives there.
3. **Rumors:** some of the public rumors from the regions around, at most about eight.
4. **Quests:** deeds that a character or building nearby will reward, with who rewards them, where, and what to bring.

<!-- source: Generate_Setup_Location_Knowledge_Report and Generate_Setup_Location_Knowledge_Report_Rumors: only habitations and dungeons with hiddenness at most 1; dungeon residents revealed within half the radius; rumors at most 8 (varied by up to 25%), each public rumor from the last 90 days with a 20% chance; each quest with an 80% chance if its rewarder is within the radius. The turn000 example shows towns, a quest and a map; no dungeons or rumors. -->

Only some of the rumors and quests are included, chosen at random, so two positions starting in the same place may learn different things.

## Sample

```text
                       Character Events
                       Report ID: 3671

                  forage("c#125",2,,$YES)

                                   6th of Ice moon 501 A.R.

From:
Tobin Hale (#125)

On your command Tobin went about two days into a large wooded
area, so that the food supply may be replenished. [...] This was
found to contain most delicious honey, supplementing our stocks
with approximately one day of food.

     yours most obediently,
     Tobin
```

```text
                  Setup Locality Knowledge
                       Report ID: 10944

                                   3rd of Lion moon 501 A.R.

You have the following knowledge of the nearby lands of Perditia
(map #10):
Inhabited Towns and Cities:
Oldbridge (habitation #321) at map coordinates (23/4): [...]

One has heard of the following quests to be done: [...]
```
