---
title: "Position Summary"
weight: 10
---

<!--
source: examrpts/player_position_summary.pdf (English and German, 2003); examrpts/public_play_position_01/turn000 (Mys-Game010-Turn000-rpt_player_position_summary.htm); morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Fill_All_Report_Tables, the inserts into ttmp_rpt_game_object_summary; tfix_report_type_output_group ("a summary of everything that belongs to your position").
-->

A one-page list of everything that belongs to your position, with each thing's ID and where it is.
It is the first report of every turn.
Use it to find the IDs you need for your orders, and to see at a glance where everyone is.

## When you get it

Every turn, including the first.
It does not depend on any of your position's report settings, but each kind of object is only listed if its status report is switched on.

## Layout

The heading gives the report name and the game date.
Below it, objects are listed by kind, each kind under a line giving how many there are, such as "5 Characters" or "3 Groups".

| Column | What it shows |
|---|---|
| ID | The object's ID. Use it in orders, such as `c#123` or `g#456`. |
| Name | The object's name. A group with no name shows only its ID. |
| Location | Where the object is (see below). |

The kinds, and what **Location** shows for each:

| Kind | Name | Location |
|---|---|---|
| Characters | the name the character presents, with title or appellation | where the character's body is: a map area, a habitation, a building, a dungeon or a group |
| Groups | the group name | where the group is |
| Soldier units | the soldier type | the group the unit is in |
| Buildings | the building name | where the building stands |
| Habitations | the habitation name | its map coordinates, such as `22/16` |
| Estates | the estate name | its map coordinates |

<!-- source: Fill_All_Report_Tables inserts characters with ds_body_location, groups and buildings with ds_location, soldier units with Report_GOB_Name of their group, habitations and estates with fi_x_coord & '/' & fi_y_coord. The examples show only characters and groups. TODO: the order in which the kinds are listed; the examples list characters before groups. -->

A character in a group shows the group's name and ID as its location.
To see what the group itself is doing, look up the group in the same report.

## Sample

```text
                       Position Summary
              Game Date: 20th of Ice moon 501 A.R.
ID      Name                          Location

3 Characters
123     Sir Edric of Millbrook        Edric and friends (#456)
124     Mira 'the Wren'               Edric and friends (#456)
125     Tobin                         Perditia (22/17)

1 Groups
456     Edric and friends             Oldbridge (habitation #321)
```

Here characters 123 and 124 are in the group 456, which is in the town of Oldbridge.
Character 125 is on his own, out in area 22/17 of the map Perditia.
