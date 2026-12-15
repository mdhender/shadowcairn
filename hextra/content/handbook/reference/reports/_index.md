---
title: "Reports"
weight: 100
---

<!--
source: tfix_report_type_output_group in myr_nm_2008.sqlite (the report list, its order and the one-line explanations); morg_player_report_generate_all (VBA, Modules_2008_01_06_00), Generate_All_Player_Reports, Fill_All_Report_Tables and Output_Reports_in_Format; the example reports in mysticora.com/mysticora.com/examrpts/ (2002–2003) and mysticora.de/examrpts/.
-->

The reports you receive after each turn, one page per report.
[Turns and the Calendar]({{< relref "/handbook/explanation/turns-and-the-calendar.md" >}}) explains how moves and reports fit together.

## The reports

Every turn brings the same set of reports, in this order.

| Report | What it shows | Page |
|---|---|---|
| Position Summary | Everything that belongs to your position, with its ID and where it is. | [Position Summary]({{< relref "position-summary.md" >}}) |
| Events | What happened to your characters, groups and buildings since your last report, told as letters and diary entries. | [Events]({{< relref "events.md" >}}) |
| Status - Buildings | The current state of each of your buildings. | [Buildings]({{< relref "buildings.md" >}}) |
| Status - Characters | The current state of each of your characters: attributes, skills, health, possessions and equipment. | [Characters]({{< relref "characters.md" >}}) |
| Status - Estates | The current state of each of your estates. | none yet |
| Status - Groups | The current state of each of your groups, with their members. | [Groups]({{< relref "groups.md" >}}) |
| Status - Habitations | The current state of each of your habitations (towns), with their defenses and laws. | [Habitations]({{< relref "habitations.md" >}}) |
| Status - Orders | Your orders that have not finished yet. | [Pending Orders]({{< relref "pending-orders.md" >}}) |
| Status - Position | Your position's settings: its number, game, account and report options. | none yet |

<!-- TODO: no example shows a filled-in estate report (the examples hold only an empty "Status Estates" page), so it has no page yet. The engine fills it from tkey_estate and tkey_rural_pop_group: ruler, bailiff, size, tillage, special produce, inhabitants, and each population group's people, race, faith, morale and loyalty. -->
<!-- TODO: the Status - Position report (examrpts/public_play_position_01/turn000) mostly lists the old e-mail delivery settings. Its fields: Position ID, Game, Account, Holiday Replacement Player, Setup Points Used, Play Start Real Date, Play Start Module Date, Compression Format, Send Report Mode, Receive Move Mode, ZIP Password Protect Compressed, Language, Default Map, Translate Messages?, Free?, Default Order Urgency?, Default Retries, the Show Position/Character/Building/Habitation/Estate/Group Data? switches, Group Events By Object?, Sort Objects By Id?, Hold Report Until Move Sent In?, report and move counters, Current Turn Number, Main Character, Position Name, Community Link, Personal Message From Gamemaster and Coat Of Arms Text. -->

A status report for buildings, characters, estates, groups or habitations only comes if your position's matching setting is on, such as **Show Building Data?** for buildings.
You change these settings with [set_position_parameter]({{< relref "/handbook/reference/orders/set-position-parameter.md" >}}).
A status report for something your position doesn't have is printed empty, such as "No Buildings".

<!-- source: Output_Reports_in_Format skips a report whose db_show_*_data flag is set when the position's matching flag is off; the turn000 example prints "No Groups", "No Buildings", "No Habitations". The default of each flag is not in the code. TODO: confirm that the Show Data settings start on. -->

The status reports cover what your position controls: your characters, the groups they lead, and the buildings, habitations and estates they hold.

## When reports come

You get your first reports, for turn 0, as soon as your position is set up.
They show your position as you set it up, and the event report holds what your characters know about the land around them.

After that, a new set of reports comes each time the game's report cycle has passed since your last one.
Each game sets its report cycle in game days.
When the report cycle and the move cycle are the same, the report also waits until a full cycle, less one day, has passed since your last move, so that moves and reports stay in step.

<!-- source: Generate_All_Player_Reports: a report is due when Current_Date >= last report date + report cycle, or, when move and report cycles are equal and a move has been sent in, >= max(last report date + cycle, last move date + cycle - 1); always due if no report has gone out yet. -->

A position can also ask for its reports to be held until it has sent in a move.
That is the **Hold Report Until Move Sent In?** setting.

The event report covers the game days from the day after your last report up to the current game date.
The status reports show things as they stand on the current game date.

## Reading the values

These conventions hold in every report.

- **Names and IDs:** a game object's name is followed by its ID, such as `Oldbridge (#321)`.
  Use the ID to name the object in your orders, such as `c#123` for a character.
- **Nothing:** `(#0)` means none, as in `nobody (#0)`, `no item (#0)` or `no title (#0)`.
- **Places:** an area is shown as its map and coordinates, such as `Perditia (22/17)`.
  A character or group inside something else is shown in that place, such as `Oldbridge (habitation #321)` or the name of a group.
- **Dates:** status reports give the game date at the top, such as "10th of Ice moon 501 A.R.".
  See [Calendar]({{< relref "/handbook/reference/calendar.md" >}}).
- **Numbers:** attributes, skill levels, class levels and morale are rounded to about two figures, so a report never tells you exactly how strong someone is.
  Health, freshness and condition are percentages.
  See [Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md" >}}).
- **Decimals:** the example reports print a decimal comma, such as 3,40, because they were produced on a German system.
  The samples on these pages use a decimal point.
- **Yes/no fields:** a field ending in a question mark, such as **Imprisoned?**, is a checkbox; blank means no.

<!-- source: example reports throughout; Report_Round (mstd_report, Modules_2008_01_12_00) and cn_PLAYER_REPORT_ATTRIBUTE_EXACTNESS = 2.2 -->

The samples on these pages are shortened, and use made-up names in place of the real players' characters.

## German reports

A position that plays in German gets the same reports with German labels, such as "Status - Charaktere" and "Spielweltdatum".
The order and the fields are the same.
