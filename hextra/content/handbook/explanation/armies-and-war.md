---
title: "Armies and War"
weight: 60
---

The military subgame: armies, soldiers and battles.

Armies were part of the design from the start, but they were built later and less completely than the rest of the game.
This page explains how the military side works, why it is built the way it is, and how much of it players could actually use.
For the exact syntax of each order, follow the links to the [order reference]({{< relref "/handbook/reference/orders/_index.md" >}}).

<!-- source: extract/web/gamecomp.txt (2006 "Game Components" page); mysproj/Program & Game Mechanics/Military/Military.doc (16 May 2003); VBA modules msim_combat, msim_military, msim_military_battle in Code/Modules_2004_11_21_00; tfix_* tables in myr_nm_2008.sqlite -->

## What was built and what was only planned

This page relies on Channing's last Access code (late 2004) and the 2008 tables.
The new server's military code is a much shorter rewrite that leaves most of these rules out, so it is not used here.
<!-- source: ../game/sim/military.go and combat.go (Phase 5); see https://github.com/mdhender/shadowcairn/issues/2 -->

Players could do these things:

- buy a group with soldiers at setup;
- move groups, split and merge soldier units, and pass them between groups;
- set a group's strategy, tactic and operational feint;
- attack characters, groups, buildings, estates and habitations, with large fights resolved as battles.

The engine could also raise troops from a ruler's estates and habitations, and the order list has [call_to_arms]({{< relref "/handbook/reference/orders/call-to-arms.md" >}}) for it.
But nothing carried the order out from a move, so players could not use it.
<!-- source: msim_military.txt has Call_to_Arms (2003-2004), but nothing calls it: morg_player_order_code (2004 and 2008) has no myr_CALL_to_arms, which tfix_order names as its routine, the move archives hold no call_to_arms orders, and the new server registers no handler for CALL. -->

These were designed but never reached players: laying siege, blockades, raids, razing, sabotaging defenses, disbanding troops and the "online battles" in which two players would fight a battle live in a graphical program.
The siege check in the 2004 code is an empty function, so nothing in the game ever counts as being under siege.
There is no order to lay siege, raid, raze or disband in the 2008 order list.
<!-- source: msim_military.txt Under_Siege() and Under_Blockade() have empty bodies; tfix_order has 97 orders and none of these; Military_Realisierung_Onlineschlachten.doc (May 2002) is a feasibility study only -->

Few players used armies at all.
The surviving move archives hold only two `attack` orders, and in the 2008 database only 14 groups belonging to player positions have soldiers, about 280 soldiers in all.
<!-- source: rg over channing/mysproj/Games/*/Moves_Archive (6 positions, 2 attack calls, 1 assign_duty, 0 call_to_arms/set_group_parameter); tkey_group joined to tkey_soldier_unit where cf_ordering_game_position>0 -->
The trial scenario "Eternal War" in the Land of Legends (2006) was the one game built around fighting, with each player starting as a baron with a home town to defend.
<!-- source: mysticora.com land_of_legends.html, thegame_realms.html -->

## Groups: fellowship, band and army

Characters and soldiers travel and fight inside a **group**.
The game uses one kind of object for all of them, and the words fellowship, band and army only describe what a group looks like:

| Name | Rough size and make-up |
|---|---|
| fellowship | up to about 20 individuals, mostly characters |
| band | up to about 50 soldiers with a few characters |
| army | at least about 100 soldiers |

These are not hard rules.
The website notes that 40 disciplined elite soldiers may count as an army, while 80 brigands are only a band.
<!-- source: extract/web/gamecomp.txt, "Army/Band/Fellowship" -->

A group can sit inside another group, so a large army can be made of smaller groups that split off and rejoin.
See [ownership and location]({{< relref "/handbook/explanation/ownership-and-location.md" >}}) for how groups hold characters, soldiers and items.

Splitting a group up carries no special risk on the road, because travel has no [encounters]({{< relref "/handbook/explanation/movement.md#encounters" >}}).
A small group is weaker in a fight, so it is more at risk in a dungeon or when another group attacks it.

<!-- source: German FAQ.txt ("sind kleine Gruppen überproportional gefährdet?": lone characters have good chances, especially in civilized areas, but entering dungeons unprepared is reckless). Move_to_Subarea has the encounter call commented out (see movement.md). -->

### Sending a group to gather information

Most orders that gather information can be given to a group instead of one of its characters.
The whole group then spends its time on the order.
In return, the order usually draws on the group's best member, so a group has a slightly better chance of learning more.
It doesn't always help, though: a few checks take the group's average, and one order rewards a single character.

| Order | What a group gains or loses |
|---|---|
| [visit_taverns]({{< relref "/handbook/reference/orders/visit-taverns.md" >}}) | Hears rumors with its best [spying]({{< relref "/handbook/reference/skills.md#spying" >}}) or [adventuring]({{< relref "/handbook/reference/skills.md#adventuring" >}}) skill and its best speaker of the local language, and everyone who is there learns each rumor. It describes the people it meets with its best [arcane lore]({{< relref "/handbook/reference/skills.md#arcane-lore" >}}), and spots a hidden dungeon entrance with its best spying. It meets no more people than a character would. |
| [visit_building]({{< relref "/handbook/reference/orders/visit-building.md" >}}) | Understands the stories told with its best speaker, reads written ones if anyone in it can read the language, and sees through lies with its best adventuring or spying skill. |
| [examine_habitation]({{< relref "/handbook/reference/orders/examine-habitation.md" >}}) | Learns the laws with its best speaker of the local language. When it describes the people in town, its average perception and arcane lore count, not its best. |
| [market_prices]({{< relref "/handbook/reference/orders/market-prices.md" >}}) | Uses its best [trading]({{< relref "/handbook/reference/skills.md#trading" >}}) skill. |
| [chart]({{< relref "/handbook/reference/orders/chart.md" >}}) | Uses its best [charting]({{< relref "/handbook/reference/skills.md#charting" >}}) and [navigation]({{< relref "/handbook/reference/skills.md#navigation" >}}) skills, but spots things with a searching skill that drops as the group grows, as for find. |
| [find]({{< relref "/handbook/reference/orders/find.md" >}}) | Searches faster, because every member searches at once. Its searching skill is the members' total divided by their number to the power 1.25, so it drops a little with each member, and every soldier counts as a member while a whole soldier unit adds only one soldier's skill. |
| [examine_building]({{< relref "/handbook/reference/orders/examine-building.md" >}}) | Reports the entry fee less exactly, because only a single character gets the bonus for exact reports. |
| [query_quest]({{< relref "/handbook/reference/orders/query-quest.md" >}}) | Learns the same as a character. |

Orders such as [chat]({{< relref "/handbook/reference/orders/chat.md" >}}), [spy]({{< relref "/handbook/reference/orders/spy.md" >}}) and [examine_item]({{< relref "/handbook/reference/orders/examine-item.md" >}}) take only a character.

<!-- source: FAQ.txt ("Will I find more info if I use a group code ...?": "a slight chance of getting more info", at the cost of everyone's time). Executor types: tfix_order.fi_executor_parameter_type (14 = character or group, 7 = character). VBA, newest snapshots: Understand_Others_Level_GOL (mstd_game_object) takes each language's best speaker among Check_For_Ableness members; Filter_Rumors (mstd_rumor_and_story) uses the maximum spying/adventuring; Taverns_Tell_Rumor_Of_List calls Character_Knows_Rumor for each visitor; Taverns_Main_Event_Handling sets the number of events from tavern type and time only; Taverns_Meet_Other_Character uses Eff_Skill_Level_GOL(..., ARCANE_LORE, True); Enter_Dungeon_By_Accident uses Eff_Skill_Level_GOL(..., SPYING, True); Building_Knowledge_Gain (b_anyone_can_read; anti-lying maximum); Examine_Habitation passes the group to Description_Of_Long, where Arcane_Lore_Skill_Level_Lookup calls Eff_Skill_Level_GOB without b_use_maximum (average) and Recognize_Gob uses Perception_Of (mstd_game_object, group = average); Market_Prices uses Eff_Skill_Level_GOB(..., TRADING, True); Chart_Init (msim_chart) uses the maximum charting and navigation and Detect_Ability; Find_Main (msim_find): Detect_Ability divides the summed skills by number^cd_EXPONENT_INCREASING_GROUP_SIZE (1.25), counting Soldier_Unit_Size per unit, and Time_Searching_Modifier sums every searcher; Examine_Building adds Character_Report_Exactness_Bonus only for a character; Query_Quest has no skill test. -->

## Soldiers and characters

A **character** is an individual with attributes, skills, equipment and a will of their own.
A **soldier** is much simpler.
Soldiers always come in **soldier units**: a number of soldiers of the same type, origin and experience, such as "7 veteran Akhian knights".
Their work is limited to fighting and logistics.
<!-- source: extract/web/gamecomp.txt, "Soldier" -->

This split keeps large armies manageable.
The engine tracks one row per soldier unit, not one per soldier, so an army of thousands costs no more to run than a party of adventurers.
You manage units with [split_soldier_unit]({{< relref "/handbook/reference/orders/split-soldier-unit.md" >}}), [combine_soldier_units]({{< relref "/handbook/reference/orders/combine-soldier-units.md" >}}) and [transfer_soldier_unit]({{< relref "/handbook/reference/orders/transfer-soldier-unit.md" >}}).

### Soldier types

Each soldier type belongs to a category, which decides how it fights.
[Soldier Types]({{< relref "/handbook/reference/soldier-types.md" >}}) lists them all.
The 2008 tables list bows, longbows, harassers, warband, blades, spears, pikes, heavy cavalry, huge mounted, light cavalry and militia, plus airborne, aquatic, immaterial, monster and heroic troops.
Workers and civilians are non-combatants.
<!-- source: tfix_soldier_type_category (19 rows) -->
Which types you can get depends on the people the soldiers come from.
At setup, better-equipped types cost extra per soldier; see [setup points]({{< relref "/handbook/reference/setup-points.md#groups-and-soldiers" >}}).

<!-- conflict: the setup rules on the website (2001 copy) use the older categories light infantry, light cavalry, heavy infantry, heavy cavalry, special training and magical, with extra setup costs of +0 to +4 per soldier. The 2008 table uses the finer categories above, which Military.doc (2003) introduced to replace the old ones. This page follows the table. The game 10 setup system priced each soldier type on its own, at +0 to +2 (tkey_stp_conf_soldier_type in myr_setup.sqlite). -->

### Experience

Soldier units have an experience level:

| Level | Name |
|---|---|
| 0 | inexperienced |
| 1 | standard |
| 2 | veteran |
| 3 | elite |
| 4 | heroic |
| 5 | legendary |

At setup you can buy standard soldiers (four for 1 setup point) or veterans (one for 1 setup point).
<!-- source: tfix_soldier_experience_level; tfix_setup_soldier_experience_level (0.25 and 1.0 points); extract/web2001/setup.txt section 5.1 -->
Soldier units gain experience points from battles, and their level rises with those points.
They gain nothing from a fight in which their side outnumbers the enemy ten to one or more.
<!-- source: msim_military_battle.txt Update_Soldier_Unit, Soldier_Unit_Experience_Gain, cn_EXP_PT_GAIN_MAX_SUPERIORITY = 10 -->
Soldier units also gain experience from drill with the [train]({{< relref "/handbook/reference/orders/train.md" >}}) order.
They need a character as drill instructor, whose skill must be higher than the unit's.
The bigger the gap, the faster they learn, and soldiers who dislike their instructor learn more slowly.
Drilling in barracks is a fifth faster.
<!-- source: msim_character_actions_training (VBA, Modules_2008_02_04_00): soldiers "HAVE to have a drill instructor"; instructor factor from the skill gap and 0.85 per level of dislike (cd_MODIFIER_FOR_SOLDIERS_DISLIKING_THEIR_TRAINER); cd_MODIFIER_FOR_LEARNING_IN_BARRACKS = 1.2; adds to dd_experience_points. -->

## Leadership and titles

Every group has a leading character, who owns the group.
Changing the leader with [appoint_leader]({{< relref "/handbook/reference/orders/appoint-leader.md" >}}) can offend the old one.
A leader can lead from a distance, but that works less well.
<!-- source: appoint_leader and create_group help text in tfix_order -->

In battle the leader's **tactics** skill matters most.
A skilled leader adds to the whole army's fighting value, is more likely to split the army sensibly into a center and two flanks, and can read the enemy's army before the fight.
Each level of the leader's tactics skill above 1 adds 0.25 to the army's leadership bonus.
If the group's own leader is absent, the bonus drops by 0.5.
<!-- source: msim_military_battle.txt Battle_Main_Build_Attackers/Defenders, Bonus_For_Leader_Tactics = (tactics - 1) * 0.25, cn_BATTLE_ORIG_LEADER_MISSING_BONUS = -0.5 (all 13 snapshots, 2003-2004) -->
<!-- conflict: Military.doc gives the missing-leader penalty as -0.25, which is the code's per-level tactics bonus. The handbook follows the code. -->

Titles matter at a larger scale.
The website says that only a holder of the right title can properly control population and armies.
The rules add that a noble main character who rules estates or habitations can call their people to arms, though players could not issue that order (see above).
The 2001 setup rules warn that a character of low social class will struggle to lead a large group, but no engine code makes it so.
Social class only adds to how much other characters dislike a character, which weighs on loyalty and slows drill.
<!-- source: extract/web/gamecomp.txt "Title"; call_to_arms help text; extract/web2001/setup.txt section 4 warning on social class. Checked: no VBA routine in msim_military, msim_military_battle, msim_movement or mstd_group reads the leader's fi_social_class; it is read in mstd_game_object Dislike_Level (Modules_2004_11_25_00), and in mstd_character Loyalty_Check, where bonded followers are treated like those given urgent orders. -->
See [characters]({{< relref "/handbook/explanation/characters.md" >}}) for skills, loyalty and social class.

## Raising and keeping troops

There are two ways to get soldiers.
You can buy them at setup, which needs a basic group (15 setup points) and at least 5 soldiers.
<!-- source: extract/web2001/setup.txt sections 2 and 5.1; see /handbook/reference/setup-points/ -->
The design also let a ruler mobilize the people of an estate or habitation they own or are feudal lord of with [call_to_arms]({{< relref "/handbook/reference/orders/call-to-arms.md" >}}), but players could not issue that order (see above).
A levy drains the population and lowers its morale, and places with low morale refuse to send troops.
Levied troops serve for a limited feudal duty, 40 days in the Eternal War scenario, after which they expect pay.
<!-- source: msim_military.txt Call_to_Arms, Call_to_Arms_Morale_Loss; tkey_soldier_unit.db_levied, dl_feudal_duty_left, dn_daily_pay; land_of_legends.html -->

<!-- conflict: land_of_legends.html (2006) tells players they can "hire mercenaries", but the hire order in tfix_order only hires characters and no order hires soldier units. The design (Military.doc) describes a "Hire Troops" order that was never added. This page does not offer mercenary hiring. -->

An army marches on food.
Every soldier and every character eats about 1 food a day, taken from the group's own stores first.
Starving soldiers lose health day by day.
<!-- source: extract/web/gamecomp.txt; extract/web2001/move.txt; msim_day_end.txt Effects_Of_Supply_Read_Possession_Lists, cd_HEALTH_LOSS_STARVING -->
A hundred soldiers on a month's march need about 3,000 food, so supply quickly becomes the real limit on how far an army can go.
See [economy]({{< relref "/handbook/explanation/economy.md" >}}) for where food comes from.

## Moving armies

Groups move with the same orders as anyone else; see [travel]({{< relref "/guide/how-to/travel.md" >}}).
An army moves at the pace of its slowest member.
The bigger it is, the slower it goes, and a leader skilled in leadership and tactics softens that.
Overloading and moving stealthily slow it down.
The 2001 rules also name forced marches and supply, but the engine's forced march is an unfinished placeholder, and no movement code looks at food.
<!-- source: extract/web2001/move.txt; msim_movement (VBA, Modules_2004_11_25_00): Speed_Calculation uses Lowest_Speed of all travelers; Speed_Modifier_for_Leadership_and_Size = -log10(persons) / (0.5 + leadership factor + tactics factor); Overload_Speed_Bonus; cd_SPEED_MODIFIER_FOR_FULL_APPLICATION_OF_STEALTH = -2; the forced-march branch is "### TO DO ###". -->
Large armies are hard to hide, but a 20 km square leaves plenty of room for small groups to slip past an enemy.

[assign_duty]({{< relref "/handbook/reference/orders/assign-duty.md" >}}) gives a group or character a standing job, such as scouting, guarding, garrisoning, patrolling or acting as vanguard or rear guard.
<!-- source: tfix_duty_type -->
"To besiege" is on the list, but sieges were never implemented, as explained above.

## Standing orders: strategy, tactic and feint

Most of what an army does in a fight happens while you are not watching, so you set its behavior in advance with [set_group_parameter]({{< relref "/handbook/reference/orders/set-group-parameter.md" >}}).
The constants are listed under [order constants]({{< relref "/handbook/reference/order-constants.md" >}}).

**Strategy** says what the group does when it meets a hostile group: fight, flee or lie in ambush.
You can give one strategy for enemies within a size range and a default for all others, for example "fight anything up to 200, flee from anything bigger".
The engine uses these settings when deciding whether a battle happens at all.
Only the enemy's size counts: you can't set a strategy for a kind of enemy, such as attacking all orcs.
<!-- source: tfix_group_strategy; mstd_group.txt Get_Group_Strategy uses dl_minimum_size, dl_maximum_size, fi_default_strategy; msim_combat.txt Combat_Main_Battle. German FAQ.txt asks for behavior parameters like "attack all orcs" ("How a Unit moves", 2001 rules): not built; Get_Group_Strategy takes only the number of opponents. -->

**Operational feint** disguises the army while it travels: hide its presence, make it look weaker, or make it look stronger.
When two armies meet, a feinted strength or weakness changes how big each side looks to the other, depending on the two leaders' tactics skills, and so changes whether the enemy chooses to fight.
Hiding the army's presence was never built and does nothing.
The order help says every feint slows the group down, but no code that does so has been found.
<!-- source: tfix_operational_feint (speed modifiers -2, -1, -1); msim_combat.txt Get_Operational_Feint_Factor handles only strength and weakness; ci_OPERATIONAL_FEINT_HIDE is declared but used in no snapshot (2001-2004). -->

**Tactic** names a battle style: armored charge, barbarian, classical, combined or oriental.
A leader using a style foreign to the soldiers' culture needs to know it.
<!-- source: tfix_group_tactic; set_group_parameter help text -->
<!-- conflict: the order help says the tactic is used in combat, but in the VBA (2001-2004) tkey_group.fi_tactic is only stored and shown in reports; no combat module reads it. The handbook follows the code. -->
The tactic is stored and shown in the group report, but the battle code never uses it, so it has no effect.

Separately, each character in a group has a personal combat tactic set with [set_tactic]({{< relref "/handbook/reference/orders/set-tactic.md" >}}), such as charging into melee, shooting only, treating the wounded or coordinating the fight.

The group setting "accept honor duel" was meant to let a duel between champions decide a confrontation instead of a battle.
It was never built: the setting only shows up in spy reports.
<!-- source: set_group_parameter help text; db_accept_honor_duel read only in msim_set_parameter and msim_character_actions_criminal (spy text) -->

## How a fight is resolved

An [attack]({{< relref "/handbook/reference/orders/attack.md" >}}) on a character or group starts a fight if the defender cannot get away.
A side that wants to flee escapes if it is fast enough; armies are compared by speed.
<!-- source: msim_combat.txt Combat_Main_Battle, Speed_Decides_Escape; Military.doc "Successful Retreat" -->

Small fights use the detailed [character combat]({{< relref "/handbook/explanation/character-combat.md" >}}), where each person acts on their own.
The engine switches to a **battle** when one side has more than about 20 to 30 people and the other more than about 5 to 10.
<!-- source: msim_combat.txt Choose_Combat_Algorithm with ci_BOUND_* constants 20+rnd*10 and 5+rnd*5 -->

A battle is fought in rounds of about a quarter of an hour.
Each soldier and character becomes a fighting piece, the army is split into a center and two flanks, and each round both sides roll hits and remove losses.
Experience, equipment, race, the leader's skill, terrain, weather, mud and night all change the odds, and some troop types do better against others.
If a flank collapses, the winners there attack the enemy center from the side.
The battle ends when one side's center is beaten, and the loser takes a last round of hits while it retreats.
<!-- source: msim_military_battle.txt Battle_Exec_Kernel, Separate_Into_Flanks, Give_Outflank_Bonus, Bonus_For_Weather, Give_Arms_Combination_Bonus; Military.doc "Scale" -->
The 2004 code still marks morale breaks and spellcasting in battle as unfinished, so armies fight until beaten rather than routing early.
<!-- source: msim_military_battle.txt comments "# TO DO: side flees if morale breaks" and "1) Spellcasting ... # TO DO" -->

If you attack a building, estate or habitation and win, it is conquered and passes to the character leading the attacking group.
To hold it, the winners need about one fighter for every 150 inhabitants, give or take a tenth, and at least one.
Every character who can still act counts as one, and soldier units count by their size and condition.
A population that dislikes the conqueror needs fewer troops to hold down, as the code stands.
<!-- source: msim_combat.txt (2004) Transfer_Habitation and the estate equivalent: troops needed = Maximum(1, inhabitants / (150 * 2 ^ dislike)) * Random_Variation(0.1); characters with ableness >= 0.1 count as one; soldier units as size * ableness, scaled. -->
<!-- conflict: the attack help text says a group needs about 20 people to attack a habitation; no code sets a flat 20. Military.doc agrees with the code. The handbook follows the code. -->

## Walls and defenders

Walls make defenders much harder to beat.
The 2008 tables list over 40 kinds of fortification, from a ditch or wooden palisade through castle and city walls to dwarven and "fabled" defenses, each rated for wall height, wall strength, moat and features such as drawbridges.
<!-- source: tfix_fortification_type (46 rows) -->
The battle code turns these into a bonus for the defenders and limits how many people can fight along the walls.
A town's militia joins its defense.
<!-- source: msim_military_battle.txt Calc_Fortfication_Bonus, Battle_Main (fortress combat, wall length), militia from tkey_habitation.dn_militia -->
At setup you could buy a fortified manor, a castle or a town wall.
<!-- source: extract/web2001/setup.txt section 6.2 -->

The design pictured a long contest around these walls: blockades to starve a town, mining and siege engines to breach it, and traitors to open a gate.
None of that was built, so the only way into a fortified place was a direct attack.
<!-- source: Military.doc "Attack options", "Laying Siege options", "Lay Siege"; empty Under_Siege() -->
