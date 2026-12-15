---
title: "Delayed Deliverables"
weight: 90
---

<!-- Keep in step with plan.md. When a document here is converted, remove it from this page. -->

This handbook is converted from Mysticora's surviving sources in waves.
This page lists the sources and pages that are not converted yet, and why: some wait on the port, some on a decision, and some are left out on purpose.
[Running Issues](../running-issues/) lists the open rule questions inside the pages that are already written.

## Pushed to a later wave

These are planned, and wait only on the work before them.

| Deliverable | Sources | Wave |
|---|---|---|
| A reference page for each report type | the example reports in `examrpts/` and Channing's report code (`morg_player_report_generate_all`); the new server's reports leave out many fields | 2 |
| Tutorial lesson 2 rewritten around the real reports, which give numbers | the example reports in `examrpts/` | 2 |
| Lesson 1's setup steps on the new server | the new server's registration and setup pages (Phase 6) | 2 |
| Ailments, building types, special abilities, character traits and advancements | the `tfix_*` tables, through the reference generator | 3 |
| Soldier types, races, items, languages and titles | the `tkey_*` tables, through the reference generator | 3 |
| A FAQ page | `FAQ.txt` and the FAQ app's questions | 4 |
| Checks of the generated pages | `skilltab.html`, `skill_info_table.html`, `ordconst.html`, `player_orders.rtf` | 4 |

## To convert from Channing's code

These design notes describe parts of the engine whose rules now need converting.
The new server has a new version of each (phase 5 of its port), but it is a much shorter rewrite that leaves many rules out, so the rules have to come from Channing's own code, with the design notes as background.

| Topic | Design notes | Channing's code |
|---|---|---|
| Dungeon adventures and lairs | `Dungeon_Adventure`, `Dungeon_Adventure_Tables`, `Lair_Auto-Texts` | `msim_dungeon_adventure` |
| Rumors and stories | `Rumors` | `mstd_rumor_and_story` |
| Hiring, including new characters the game creates | `Hiring` | `msim_character_actions_diplomatic` |
| Movement and travel times | `Movement`, `Movement_Texts` | `msim_movement`, `mstd_terrain_and_area` |
| Character combat | | `msim_character_combat` |
| Warrants, justice and quests | | `mstd_warrant_and_justice`, `msim_quest`, `msim_query_quest` |

The explanation pages also still rest partly on the 2001 rules and the design drafts, such as healing times and the amateur skill levels.
Each of those claims needs checking against Channing's code in the same way.

## Left out

These are not planned.

| Source | Why |
|---|---|
| `Character_Attribute_Level_Descriptions` | Marked "for internal use only" for copyright reasons. [Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md" >}}) uses the 2001 and 2006 website instead. |
| `multimod.html` | Describes planned multi-mode play (MUDs, online battles, pen-and-paper sessions) that was never built. |
| Land of Legends | World lore, which belongs in a later world section. |
| Mysticora Battles, Mysticora Baron, the RTS prototype and the FUDGE roleplaying game | Separate games that share the setting. |
| Regions, realms, peoples and races bought at setup | In the 2001 setup rules, but game 10 offered none of them. See [Setup Points]({{< relref "/handbook/reference/setup-points.md#basic-purchases" >}}). |
