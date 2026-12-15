---
title: "Running Issues"
weight: 80
---

<!-- Gathered from the TODO and conflict comments in the other explanation pages. Keep the two in step: when an issue is settled, change the page it affects and remove it here. -->

This handbook is rebuilt from Mysticora's surviving rules, design notes, code and data, and these sources don't always agree or cover everything.
This page lists what is still open: rules nobody has found yet, conflicts the handbook has settled for now, and errors in the old data.
Each issue links to the page it affects, where a comment in the source records the evidence.

The handbook trusts its sources in this order: the engine, then what the 2003–2008 website told players, then the 1996–2000 design drafts and notes.
The engine means Channing's last code and tables.
The handbook records the original rules as faithfully as the sources allow, because it is the standard the new server is checked against.
Where the new server's simulation differs, the difference is a gap in the port, not a change to the rules, and is recorded in the project's [issue tracker](https://github.com/mdhender/shadowcairn/issues).

## Rules not yet known

No source found so far settles these.

- The minimum time between moves in the restarted game.
  Game 10 used 5 game days.
  ([Turns and the Calendar](../turns-and-the-calendar/))
- What happens to a position when its main character dies.
  The engine never handled death, though a 1990s draft has an heir take over.
  ([Characters](../characters/#condition-health-freshness-ailments-and-age))
- Which words the group report used for its members' health; the example shows only "healthy".
  ([Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md#health-and-freshness" >}}))
- Whether the game master set laws, tolls and tax rates, or added players to alliances, when asked.
  No order or engine code does either.
  ([Economy](../economy/), [Ownership and Location](../ownership-and-location/#alliances))

## Conflicts settled for now

The handbook has picked a side on each of these.
Revisit them if better evidence turns up.

| Topic | The sources say | The handbook follows | Page |
|---|---|---|---|
| Size of Perditia | Website: 30 × 30 squares. Map table: the same 350 × 250 grid as every map. | the website; the table gives the grid, not the land | [The Game World](../the-game-world/) |
| Class levels | Website: six, from "untrained". Table: five, novice to genius. | the table | [Characters](../characters/) |
| Personality traits | Website: seven pairs, "courageous". Table: ten pairs, "brave". | the table | [Characters](../characters/) |
| Literacy for heraldry | Website: not needed. Table: needed. | the table | [Characters](../characters/) |
| Loyalty bonus at setup | 2001 setup rules: a fifth of the main character's charisma. Game 10 setup: half the charisma of the character followed. | game 10 | [Setup Points]({{< relref "/handbook/reference/setup-points.md#attributes" >}}) |
| Joint purchases at setup | 2001 setup rules: regions, realms, peoples and races, bought jointly. Game 10 setup: none offered. | game 10 | [Setup Points]({{< relref "/handbook/reference/setup-points.md#basic-purchases" >}}) |
| Wrong social class at setup | 2001 setup rules: costs 3 points. Game 10 setup app: never charged. | the app | [Setup Points]({{< relref "/handbook/reference/setup-points.md#other-choices" >}}) |
| Soldier categories | 2001 setup rules: six broad ones. Table: nineteen finer ones. | the table | [Armies and War](../armies-and-war/) |
| Hiring mercenaries | Land of Legends: possible. Orders: `hire` takes only characters. | the orders | [Armies and War](../armies-and-war/) |
| Noble productivity | Website: none. Table: same as fighters. | no claim made | [Economy](../economy/) |
| Estate supply categories | Website: four in places. Code: five. | the code | [Economy](../economy/) |
| Growth, laws and tolls | Website: working. Code: missing or placeholders. | the code | [Economy](../economy/) |
| Schools of magic | 2000 draft: six. Website and tables: three. | three | [Magic](../magic/) |
| Legerdemain | Website: not magic. Tables: scholastic magic. | the website | [Magic](../magic/) |
| Chronomancy | Website: not listed. Tables: scholastic, no literacy needed. | the tables | [Magic](../magic/) |
| Talent attributes | Website: one per school. Skill table: varies by skill. | the skill table | [Magic](../magic/) |
| Skill and attribute levels | 2001 rules: words such as "very charismatic" and five skill levels. 2006 German page: beginner = 1, genius = 6. Report code and example reports: rounded numbers. | the reports | [Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md" >}}) |
| Health at 0% | Draft: dead. Engine: collapsed at 0%, dying or dead below. | the engine | [Characters](../characters/) |
| Seasons | 2006 calendar page: Frost moon is January. Engine: Frost moon is early spring. | the engine | [Calendar]({{< relref "/handbook/reference/calendar.md#seasons" >}}) |
| Dating orders ahead | 2006 rules: up to four weeks. Engine: no limit. | the engine | [Turns and the Calendar](../turns-and-the-calendar/) |
| Raising troops | Order list: `call_to_arms`. Engine: nothing carries the order out. | the engine | [Armies and War](../armies-and-war/) |
| Where taxes go | Website: to the ruler, and to a town treasury. Engine: to the ruler's residence, or the merchants if that fails. | the engine | [Economy](../economy/#owning-land-taxes-and-titles) |
| Taking a habitation | Attack help: about 20 people. Engine: one per 150 inhabitants. | the engine | [Armies and War](../armies-and-war/#how-a-fight-is-resolved) |
| Missing-leader penalty | Design: −0.25. Engine: −0.5. | the engine | [Armies and War](../armies-and-war/) |
| Group tactic | Order help: used in combat. Engine: stored and reported only. | no effect | [Armies and War](../armies-and-war/) |
| Honor duel, hide presence, feint speed | Order help: working. Engine: never built. | not built | [Armies and War](../armies-and-war/) |
| Spell formula separator | Website: dashes. Engine since 2003: plus signs only. | plus signs | [Magic](../magic/) |
| Memorization limit | Website: 2 × level², doubled for intuitionism. Tables: factors 4, 2 and 3. Engine: no limit. | no limit, with the design described | [Magic](../magic/) |
| Learning and forgetting spells | Website: teachers, books, inspiration, forgetting. Engine: none of these. | the engine | [Magic](../magic/) |
| Module objectives | Website: modules are decided by objectives. Engine: never checks them. | the engine | [The Game World](../the-game-world/) |

## Errors in the old data

These are mistakes in Channing's data or code, not in the port.
Fix the first two in the reference generator's corrections file if they show on a page.

- The help for the order constant `$TRANSFER_SPELLS` repeats the text for `$TRANSFER_ABILITIES`, and shows on the [set_character_parameter]({{< relref "/handbook/reference/orders/set-character-parameter.md" >}}) page.
- The ailment "missing left hand" has the German name "fehlende rechte Hand" (right hand).
- The special ability is "golden tune" in the tables and "golden tone" on the website.
- In the battle code, the defender's battle report is built from the attacker's account.
  Every snapshot from October 2003 to November 2004 has this.
- The shortage effects for estates read the estate's supply but never apply anything, because the code that applies them sits inside the case for habitations.
  So estates never suffered shortages.
