---
title: "Position"
weight: 90
---

<!--
source: web/mysticora.com/examrpts/public_play_position_01/turn000/Mys-Game010-Turn000-rpt_player_positiona.htm; schema/setup/myr_setup.sql (tkey_stp_play_position); web/setup/class.myrPosition.php; msim_set_parameter (Set_Position_Parameter); morg_player_report_generate_all (Fill_All_Report_Tables).
-->

The report "Status - Position" lists your position's identity, counters, report switches and order defaults.
In the original e-mail game it also showed how reports were mailed and compressed; those delivery fields are retired on the new website.

## When you get it

Every turn, unless your position's **Show Position Data?** setting is off.
All **Show Data** settings start on at setup.

## Fields

### Position and game

| Field | What it shows |
|---|---|
| Position ID | Your position's number. |
| Game | The game number. |
| Account | Your player account number. |
| Holiday Replacement Player | The account ID of a stand-in player, or `0` if none. |
| Setup Points Used | How many setup points the position spent at creation. |
| Play Start Real Date | The calendar date the position entered the game. |
| Play Start Module Date | The game day the position entered. |
| Free? | Whether the position plays in free mode. |
| Main Character | Your main character's name and ID. |
| Position Name | The name of your position. |
| Community Link | A web link for the position, if set. |
| Personal Message From Gamemaster | Any note from the gamemaster. |
| Coat Of Arms Text | The blazon or text for the position's coat of arms, plus its image if uploaded. |

### Order and report settings

Change these with [set_position_parameter]({{< relref "/handbook/reference/orders/set-position-parameter.md" >}}).

| Field | What it shows |
|---|---|
| Language | The report language, English or German. |
| Default Map | The default map used when coordinates omit a map number. |
| Default Order Urgency? | Whether orders default to urgent. |
| Default Retries | How many days an order retries by default (starts at 3). |
| Show Compiler Report? | Whether the Order Compilation section appears in the [Events]({{< relref "events.md" >}}) report. |
| Show Position Data?, Show Character Data?, Show Building Data?, Show Habitation Data?, Show Estate Data?, Show Group Data? | Switches that turn each status report on or off; all start on. |
| Group Events By Object? | Whether events are grouped by object. |
| Sort Objects By Id? | Whether objects in status reports are sorted by ID rather than name. |
| Hold Report Until Move Sent In? | Whether reports wait until a move is sent in. |

### Turn and move counters

| Field | What it shows |
|---|---|
| Number Of Reports Sent Out | Total reports generated for the position. |
| Last Report Sendout Date, Last Report Game Date | The real date and game day of the last report. |
| Number Of Moves Sent In | Total moves submitted. |
| Last Move Sendin Date, Last Move Game Date | The real date and game day of the last move. |
| Last Move Size (lines), Last Move Syntax Errors | The line count and syntax error count of the last move. |
| Current Turn Number | The turn number (`0` on the initial setup report). |

### Retired e-mail delivery fields

The original game exchanged moves and reports by e-mail, so the legacy report printed these fields as well.
On the new website moves and reports live in the browser portal, so these settings are no longer used:

- **Send Report Mode** and **Receive Move Mode** (e.g. "e-mail (with attached file)").
- **Compression Format** (e.g. `ZIP`) and **Password Protect Compressed**.
- **Translate Messages?** (whether player-to-player messages were marked for translation).

## Sample

```text
                       Status - Position
Position ID   Game   Account   Holiday Replacement Player
        174     10       191                            0
Setup Points Used    Play Start Real Date   Play Start Module Date
            99.95              2006-02-11                      213
Language      Default Map
english       Perditia
Free?         Default Order Urgency?        Default Retries
                                                          3
...
Current Turn Number: 0
Main Character: Donan (#90925)
Position Name: Donan And Friends
```
