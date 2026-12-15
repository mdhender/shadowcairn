---
title: "Running Issues"
weight: 140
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
  The engine never handled death, though a 1990s draft and the German website's FAQ have an heir take over.
  ([Characters](../characters/#condition-health-freshness-ailments-and-age))
- Which words the group report used for its members' health; the example shows only "healthy".
  ([Attributes and Levels]({{< relref "/handbook/reference/attributes-and-levels.md#health-and-freshness" >}}))
- How an area's weather changed from day to day; the routine for it is never called.
  ([Movement and Travel](../movement/#weather-and-the-seasons))
- How the bounties on the 2008 warrants, from about 110 to 9,800 shillings, were set, and whether `query_quest` ever worked, given the debugging stop in its code.
  ([Warrants, Justice and Quests](../warrants-justice-and-quests/))
- How far from the starting place the setup locality knowledge reached; the table that holds it is not in the recovered databases.
  ([Reports]({{< relref "/handbook/reference/reports/_index.md" >}}))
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
| Healing in hospital | Draft: six weeks in hospital, twice that at home. Engine: the same rates, but no order keeps a character in hospital all day. | the engine | [Characters](../characters/#condition-health-freshness-ailments-and-age) |
| Freshness and health | 2001 rules: freshness never above health. Engine: not enforced. | the engine | [Characters](../characters/#condition-health-freshness-ailments-and-age) |
| Body decay, forced march, social class and leadership | Rules: working. Engine: never built. | not built | [Characters](../characters/), [Armies and War](../armies-and-war/) |
| Preparation days | 2000 draft: criminal orders and rituals. Engine: about 29 orders, and no rituals. | the engine | [Turns and the Calendar](../turns-and-the-calendar/) |
| Aura below 0% | Design note: harms health. Engine: allowed down to −100%, with no harm. | the engine | [Magic](../magic/) |
| Casting from books | Website and tables: scholastics cast from written symbols. Engine: known symbols only. | the engine | [Magic](../magic/) |
| Health at exactly 0% in a fight | Characters: collapsed. Combat: dead. | both, each where it applies | [Character Combat](../character-combat/#out-of-the-fight) |
| Hiring skills and wage | Order help: persuasion and negotiation; the wage may be left out. Engine: leadership or oratory counts too, and a missing wage fails. | the engine | [Hiring](../hiring/) |
| Travel distances for `move_to` | Order help: 400 km on land, 1,000 km at sea. Engine: 200 and 500, or 400 and 1,000 to a habitation. | the engine | [Movement and Travel](../movement/#knowing-the-way-move_to) |
| River and night options for `move` | Order help: the stream options default to `$NO`; night travel can be refused. Engine: no preference means a random arm, and refusing night travel breaks the speed. | the engine | [Movement and Travel](../movement/) |
| Rumors in taverns | Order help: `$LOCAL` by default. Engine: 0, so no rumors at all. | the engine | [Rumors and Stories](../rumors-and-stories/) |
| Dungeon settings | Order help: a max danger level, and leaving when time runs out. Engine: neither is read, so a party stays inside until `exit_dungeon`. | the engine | [Dungeons and Lairs](../dungeons-and-lairs/) |
| Kidnapping by groups | Website FAQ: a single character only. Engine: a character or a group. | the engine | [Warrants, Justice and Quests](../warrants-justice-and-quests/#kidnap-or-capture) |
| Pure training time | Website FAQ: `$YES` counts only real training, `$NO` stops when the calendar days have passed. Engine: neither setting counts calendar days. | the engine | [train]({{< relref "/handbook/reference/orders/train.md#notes" >}}) |
| Second "Willpower" in the character report | Report: a second willpower, always 0. German report and character table: probably power. | power, with a note | [Characters report]({{< relref "/handbook/reference/reports/characters.md" >}}) |

## Errors in the old data

These are mistakes in Channing's data or code, not in the port.
The reference generator fixes spelling and wrong help text in its corrections file, so those no longer show on the pages.
Bugs in Channing's code are tracked in the issue tracker, so the port can decide for each one whether to copy it for replay parity or fix it:

- Dungeon adventures, and trap and door data: [#50](https://github.com/mdhender/shadowcairn/issues/50).
- Character combat: [#51](https://github.com/mdhender/shadowcairn/issues/51).
- Hiring: [#52](https://github.com/mdhender/shadowcairn/issues/52).
- Movement and town gates: [#53](https://github.com/mdhender/shadowcairn/issues/53).
- Quests, deeds, rumors and justice: [#54](https://github.com/mdhender/shadowcairn/issues/54).
- Divine magic, hospital visits, ailments, event-letter signatures and markets: [#55](https://github.com/mdhender/shadowcairn/issues/55).
- Training with a building as teacher, kidnapping and building magic services: [#57](https://github.com/mdhender/shadowcairn/issues/57).

Other errors:

- When the teacher of `train` is a building, the order hands its parameters to the training routine one place out, so the maximum salary is compared with the number of training days; see [train]({{< relref "/handbook/reference/orders/train.md#notes" >}}).
- The 2004 `Kidnap` routine, the newest copy, starts with a debugging `Stop` from 2001, like `Query_Quest`; whether kidnapping ran in the live game is not known.
- `Has_Advancement_by_People` compares a people's civilization with the people's own id, so it checks the wrong civilization.
- Some soldier types carry weapon type numbers where item numbers belong, and the Schreckenskaarst skeletons carry test data; the [Soldier Types]({{< relref "/handbook/reference/soldier-types.md" >}}) page shows the intended items.
- The Gampelian crossbowmen are in the warband category rather than bows.
- Two language names spell the same place Asmalinot and Asmanilot.
- The special ability is "golden tune" in the tables and "golden tone" on the website.
- In the battle code, the defender's battle report is built from the attacker's account.
  Every snapshot from October 2003 to November 2004 has this.
- The shortage effects for estates read the estate's supply but never apply anything, because the code that applies them sits inside the case for habitations.
  So estates never suffered shortages.
