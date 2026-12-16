---
title: "Dungeons and Lairs"
weight: 100
---

<!-- source: Channing's VBA msim_dungeon_adventure (Modules_2004_11_25_00), with myr_EXplore_DUngeon and myr_EXIt_Dungeon in morg_player_order_code, Visit_Taverns in msim_character_actions_information, and Generate_Lair in morg_generate_game_data -->
<!-- source: tfix_dungeon_level_type, tfix_dungeon_challenge_level, tfix_dungeon_adventure_goal, tfix_door_type, tkey_dungeon, tkey_dungeon_level, tkey_trap and the trel_dungeon_level_x_* tables in myr_nm_2008.sqlite -->
<!-- background: the 1999 design notes "Dungeon Adventure.doc" and "Lair Auto-Texts.doc" (channing/mysproj/Program & Game Mechanics/); "Dungeon Adventure Tables.doc" turned out to be about combat tables, not dungeons -->
<!-- The new server has no dungeon code yet; this page is the standard for dungeon parity (Phase E.3, https://github.com/mdhender/shadowcairn/issues/46). -->

This page explains how a dungeon adventure runs: how a party gets in, how it moves from room to room, what it meets there, and how the adventure ends.
For the steps of sending a party in, see [Explore a Dungeon]({{< relref "/guide/how-to/explore-a-dungeon.md" >}}).
For the tables behind the rules (level types, doors, traps, goals and lair types), see [Dungeon Tables]({{< relref "/handbook/reference/dungeon-tables.md" >}}).
For the orders themselves, see [`explore_dungeon`]({{< relref "/handbook/reference/orders/explore-dungeon.md" >}}) and [`exit_dungeon`]({{< relref "/handbook/reference/orders/exit-dungeon.md" >}}).

The page follows Channing's code.
Where the code does something that looks unintended, the page says so and still describes what the code does.

## What a dungeon is

A dungeon is any place a party explores room by room: ruins, caves, mines, lairs and monster dens.
It has one or more levels, numbered up and down from level 0.
In the 2008 data there are 1,260 dungeons with 1,602 levels between them, and 147 dungeons have more than one level.

Each level has a level type, which sets how many rooms it has, how they are joined and how much room there is to fight.
Most levels (1,264 of them) are a single great hall, which is what the lair generator makes.
208 levels have no level type, and the code builds them as "a few rooms".

A level also has a challenge level from "absolutely harmless" (0) to "ultimate challenge" (7), a size, a random seed and an optional door to the level above.
Traps, items, stories, exits and the people who live there are tied to a level, not to a room.
The game spreads them over the rooms each time the level is built.

The level's random seed makes its layout the same on every visit.
Rooms, corridors and where things lie come out the same each time, so a party that comes back finds the dungeon as it left it, less whatever it took or disarmed.

## Getting in

### The order

A character or a group gives [`explore_dungeon`]({{< relref "/handbook/reference/orders/explore-dungeon.md" >}}) at the dungeon's location.
The first time, the game stores the order's settings for the adventure, filling gaps with defaults:

| Setting | Default |
|---|---|
| Days | 1 |
| Leave when time runs out | yes |
| Maximum danger | `$SLIGHT_DANGER` |
| Parley | yes |
| Steal treasures | yes |
| Assassinate | no |
| Primary goal | `$TAKE_ALL_TREASURE` |
| Secondary goal | none |
| Concise report | no |

Later `explore_dungeon` orders for the same party continue the stored adventure with its stored settings.
A character whose group is already in a dungeon can't give the order alone; the game rejects it without a message.

{{< callout type="warning" >}}
The maximum danger setting is stored and passed along, but the code never reads it.
A party does not turn back when things get more dangerous than its setting.
The "leave when time runs out" setting has no effect either (see [How the adventure ends](#how-the-adventure-ends)).
{{< /callout >}}

### Finding the dungeon and an entry

If the party is not already inside, the game first runs the [`find`]({{< relref "/handbook/reference/orders/find.md" >}}) rules against the dungeon, and the search uses up part of the order's days.
If the dungeon or an entry is not found, the report says so and the adventure ends for the day.

The party then tries the dungeon's open entries in order of hiddeness, lowest first, and goes in through the first one it can open.
An entry can be a place on the map, a building or a habitation, and it leads to a particular level.
A door on the entry is handled like any other door (see [Doors](#doors)).

<!-- Could_Open_Dungeons_Entry multiplies the entry's hiddeness by d_dungeon_hiddeness_modifier, which is never set, so the test level is 0 and the check always succeeds. -->
The code also makes a skill check to open the entry, but a missing modifier makes that check always succeed.

### Who goes in

When a group enters, the game sets some things aside in a cache group at the entrance, to be picked up on the way out:

- the group's own possessions (as distinct from what members carry);
- large items that can't be split, when the cube root of their bulk is at least ten times the smallest level size, give or take 20%;
- animals, unless a member passes an animism check against 3 or an adventuring check against 5, or has the animal empathy ability at 5.

Members are also left at the entrance if they:

- can't breathe in the dungeon (a sea-bottom dungeon, or air for those who need water);
- belong to a race that can't go underground;
- are too weak: physical ableness under 10%, raised by 1.5 for each step of ambition above 3 and each step of greed below 3.

If a larger share of the group would be left behind than the group's leave-behind limit allows, the whole group stays outside.

Before the first level, every member makes a loyalty check against the dungeon's challenge.
Members judge the challenge from the level's hiddeness of challenge, and a member who fails an adventuring check misjudges it, swayed by greed, prudence and bravery.
The party's goals also weigh on the check: killing goals count as evil, freeing a being as good, and the rest as neutral.
The leader may talk a reluctant member round with a willpower check.
If the leader refuses, the whole group stays out; otherwise refusers are taken back to the nearest exit and left there.
On later levels each new level asks for a routine loyalty check, and a level that has been explored before needs none.

A member who is larger than 1.2 times the level size can't enter that level.
Otherwise there is no limit on how many characters go in.

Soldiers take no part in a dungeon adventure.
A group's soldier units stay in the group and aren't left at the entrance, but the adventure counts only its characters.
Soldiers don't fight, search or carry anything, and they don't count toward the leave-behind limit.

<!-- source: msim_dungeon_adventure (newest snapshot) never mentions soldiers. Read_Group_Data reads members only from tkey_character; Group_Enters_Dungeon checks and relocates only characters, and divides by the number of characters for dn_max_leave_behind; Leave_Group_Possesions_Behind moves items, not soldier units, to the cache group. No member limit exists; the 1.2 rule is the only size check. The FAQ.txt answer ("we will also soon enable this for soldiers too", "only about groups of 15-20 people or so can enter dungeons") was never implemented. -->

{{< callout type="info" >}}
A lone character has no cache group, so it can't leave anything or anyone at the entrance.
The code uses the cache group to tell whether a party is already inside, so a lone character probably can't resume or leave an adventure that runs past one day.
{{< /callout >}}

## The shape of a level

When a party enters a level, the game builds it from the level's seed:

1. It places the rooms at random in a square, keeping them at least 2.5 metres apart.
2. It joins them with corridors until every room can be reached, trying up to 50 times for a layout where no corridors cross.
3. It puts the level's contents in rooms, in this order: traps, groups, lone characters, exits and entries, items the dungeon started with, stories and other items.
4. It adds staircases, as many as the smaller of the two levels' staircase counts allows.

Traps always sit in a corridor, between two rooms.
Items are spread over about half the rooms, and the items a dungeon started with over about a third.
Rooms with nothing in them get an empty event, which the party will still visit: always if the party is scouting, taking all treasure or killing all hostile beings, and 85% of the time otherwise.

Each level has a clear space, the room there is to fight in, from its level type, give or take 20%.
A level is underground if its number is below 0 or the dungeon is not a building.

## Moving through a level

### The plan

At the start, the party decides the order of its levels.
70% of the time it explores downwards first, then all the way up, and then back to the level it came in on.
30% of the time it goes up first, then down, then back.

<!-- Init_Job_Field: Rnd < cd_PROBABILITY_OF_MOVING_DOWNWARDS_FIRST (0.3) sends the party up first. -->
The code's constant for this is named as the chance of going down first, so the two chances may be the wrong way round.

On each level the party visits every room with something it hasn't dealt with yet, then takes the staircase to its next level.
When the plan is used up, it heads for the exit.

### Choosing the next room

The party takes one room at a time:

1. If a room next door holds something new, it goes there.
2. Otherwise it spends 45 seconds on its map and makes a charting check, with adventuring at half value as the alternative.
3. On a success, it works out the shortest way to the nearest room with something new, keeping clear of rooms with traps or people it has decided to avoid, and takes the first step.
4. On a failure, it loses its way and walks to a neighbouring room at random.

The charting check gets harder as levels get larger: the test level is 0.075 times the number of rooms, times a modifier.
The modifier starts at 1.1 and drops by 0.05 for each room the party has already explored, and by a hundredth of a random member's intelligence after each check, down to 0.1.

When the party wants to leave and the level has no exit, it makes another charting check to work out which level the nearest exit is on.
If that fails, it heads up or down at random.

### Walking

Walking from room to room takes 2 seconds plus the corridor's length divided by the party's speed, which is the speed of its slowest member.
The report gives the distance and the compass direction.
If a trap lies in the corridor, the party meets it on the way (see [Traps](#traps)), and if it decides to avoid it, it turns back.

### Resting

Every third room where nothing happens, the party rests if it needs to.
The rest takes about five minutes, longer with a compassionate leader and shorter with an ambitious one.
Only members who have lost at least 10% of their freshness recover.
A spell to restore freshness is tried on any member still at 80% or less.

## What the party meets

In each room the party handles what it finds in this order: exits and entries, items, traps, people, stories, staircases.
It marks the room explored.

### Exits and entries

An exit or entry can lead to the map, a building or a habitation.
The party notes an exit it finds and may use it later to leave.
The way it came in is always known.

### Doors

Exits, entries and staircases can have a door.

1. A hidden door must be found first, with adventuring, construction, or mining/surveying in a cave and discovering/disarming traps in a building (at a fifth of its value), against the door's hiddeness.
2. A broken door, or one that is not locked, lets the party through.
   Spirits pass through any door.
3. A locked door takes about three minutes.
   If anyone in the party carries the door's key item, it opens.
4. Otherwise someone tries lock picking against the door's lockedness, unless the door is barred or magical.
5. If it is still locked and not magical, the party tries to break it down.
   The members' strength times ableness is added up, strongest first, each counting half as much as the one before, and tested against the door's strength.
6. If it is still shut, the party tries an unlock-door spell.

<!-- Sub_Simulation_Party_Meets_Door: b_door_locked = (Do_Group_Skill_Check(...) > 0), so a successful lock picking check leaves the door locked. -->
In the code, lock picking works backwards: a success leaves the door locked and reports failure, and a failure opens it.

### Items

Items in the room are found with the best of spying, discovering/disarming traps at half value, or adventuring, against each item's hiddeness.
A party in the spirit world finds things five times harder, unless they are magical.
An item can hide a trap or a door, which the party then has to deal with first.

The party judges what an item is worth: each member tests trading to estimate its price, and arcane lore to see its magic.
It values an item by worth for its weight, and compares that with what it already carries.
A greedy party, and one that wants all the treasure, rates more things as worth taking.

Members take items in two rounds, starting with a random member.
Greed raises how much a member will carry.
In the second round a party out for all the treasure takes up to one and a half times its normal load.
A party can take part of a pile, in tenths.
A goal item is always taken.
Each item takes a minute.

<!-- Estimate_Item_Value: price * Sgn(Rnd - 0.5) * (1 - 1/2^successes). -->
The code multiplies each estimate by plus or minus one at random, so half the time an item is judged to have negative worth.

### Traps

A trap lies in a corridor, or under an item or a door.
Each trap is a kind from the trap table (a pit, a death rune, poisonous gas and so on) placed with its own hiddeness.
Meeting a trap takes three minutes.

1. **Discover.**
   The party tests against the placed trap's hiddeness, made harder by each member's prudence trait.
   A mundane trap is found with discovering/disarming traps, construction at 0.3 or the trap's own discover skill.
   A magical trap is found with arcane lore, discovering/disarming traps at half value or the trap's discover skill.
2. **Identify.**
   A found trap is identified with the same skills, without the trap's own skill.
3. **Disarm.**
   An identified trap is disarmed with the same skills and the trap's own disarm skill.
   All three checks use the placed trap's hiddeness, not the trap's discover and disarm levels from the trap table.
4. **Other ways round.**
   If the party found the trap but can't identify it, a ruthless member may drive an animal or a slave over it.
   Otherwise the party may try a spell to disarm it, and with an unidentified trap it may cast the wrong spell first.
   A trap it found but can't disarm, it walks around, back the way it came, if it can.
5. **Springing.**
   If the trap is still armed, it goes off.
   A touch trap lets members past one by one, each with a discovering/disarming traps check against the trap's activation chance (larger members do worse).
   A proximity trap goes off by its activation chance.
   A magical trap's chance follows the local magic flux.
6. **Damage.**
   The trap hits up to its number of victims, chosen at random, with the leader less likely to be picked.
   Each victim takes the trap's damage, halved on a roll of 0.1 or less and doubled on 0.9 or more.

A trap that has gone off counts as disarmed and never goes off again.
A trap with no damage, or negative damage, heals instead of hurting.

{{< callout type="info" >}}
107 of the 190 placed traps in the 2008 data have a hiddeness of 0.
A check against 0 always succeeds, so those traps are found, identified and disarmed every time.
{{< /callout >}}

<!-- Sub_Simulation_Party_Meets_Trap: "If b_suffered_physical_attack Or b_suffered_physical_attack", so injuries from a special attack alone are never counted. -->
A trap's special attack (such as poison) does its harm, but a typo in the code means the report and the healing afterwards only notice physical wounds.

### People and monsters

Groups and characters that live in a dungeon, or other parties in it, are met in their rooms each time the party passes through.
Each meeting takes about two minutes on top of whatever happens.

**Seeing each other.**
Each side tests spying, with adventuring at 0.3, against the other's hiddeness.
If neither side sees the other, nothing happens.
If only one side is in the spirit world, nothing happens either.
A side that isn't seen has surprise.

**What the others do.**
If they saw the party, half the time they repeat what they did last time.
Otherwise they may run away, more likely the more they fear the party.
If they stay, they fight with a chance set by how much they dislike the party (even at a dislike of 1.5, one in ten at 0.5).
One in twenty of the would-be fighters just wait instead, and the rest greet the party.

**What the party does.**
The party's choice depends on its settings and goals:

1. A being named in a kill, capture or free goal is targeted.
   For a kill goal the party makes a compassion check against 3: if it passes, it attacks; otherwise it captures the being instead.
2. Parley lowers the party's dislike by 1, and refusing to parley raises it by 0.5.
   A kill-all-hostile-beings goal raises it by 2 (by 1 as a secondary goal).
3. If the party hasn't been seen, it may strike first.
   Against a single being with assassinate set, it assassinates if it passes a compassion check against 2.
   Against up to four beings with steal set, it steals, and then talks if its dislike is 2 or less, or assassinates a single being with assassinate set.
4. If the others hold prisoners, the party frees them when at least half its members pass a compassion check against 3.
5. Otherwise the party chooses as the others do: run, wait, fight or greet.
6. If everyone on the other side is dead, a greed check against 3 decides whether the party plunders the bodies.

Two parties that belong to the same player only fight if both dislike each other at 5 or more.
If the party is attacked and doesn't want to fight, it tries to charm the enemy leader with a spell.

<!-- Calc_Actions: Do_Group_Trait_Check(..., gci_TRAIT_COMPASSIONATE) passing leads to FIGHT/ASSASINATE, failing to CAPTURE. -->
In the code it is passing the compassion check that leads to killing, which looks backwards.

**How it plays out.**

- Assassination, stealing, capturing and freeing call the ordinary character actions, by the member with the best skill, at four times their usual time.
- Running away succeeds only if the pursuers are no faster than the party.
- A fight is a normal combat with a budget of one day, at the level's clear space, with four minutes to prepare unless a side is surprised.
  The winners may plunder the losers after a greed check against 3.
- Friendly meetings start with duels between blood enemies (dislike of 4.5 or more) on the two sides.
  Then each side greets the other, and understands it only if their languages allow.
  Greetings are left out of a concise report.

<!-- Sub_Simulation_Run_Away: d_slowest_speed_adventurer starts at 0 and only goes down, so the party is never faster than a pursuer. -->
In the code the party's running speed always comes out as 0, so it can only get away from beings that don't chase it.

After any fight or trap, the party's best healer (healing/medicine of 1 or more) gives first aid to every member.
Healing spells follow: rescue from death for a member who died in the last three minutes, heal severe wounds at 60% health or less, heal light wounds at 90% or less.
A member left with less than 10% health is carried along if the party passes a morale check (against 1 for the dead, 4 for the wounded); otherwise the body is left where it fell.
The others share out a dead member's belongings.
If the party passes a compassion check against 2, it plans to carry its fallen to the nearest exit and leave them there.

### Stories

A story takes two minutes.
Each member tries to understand it, and if anyone does, all members learn it.
A party in the spirit world can't read stories.

### Staircases

A staircase leads to the matching staircase on the level above or below, behind a door if it has one.
The report says where it leads.

## Magic in dungeons

The dungeon code never casts a spell.
Whenever it calls for one (charm a person, disarm a magical or mundane trap, heal light or severe wounds, rescue from death, restore freshness, or unlock a door), `Do_Some_Magic` looks for a party member with a matching row in `trel_character_x_magic_use_event` for that purpose, and if one exists the spell simply works.
Nothing in the VBA ever writes to `trel_character_x_magic_use_event`, the `msim_magic_*` spell-casting rules never connect to it, and the table is empty in 2008—so knowing spells or spell symbols never qualifies a character to use magic in a dungeon.
<!-- source: Do_Some_Magic (msim_dungeon_adventure, lines 5555–5595) queries trel_character_x_magic_use_event for fi_magic_use_event (tfix_magic_use_event ids 1, 7, 8, 10, 11, 15, 16, 17) and returns True with only a "' * Cast_Spell" placeholder; no module in vba/ writes trel_character_x_magic_use_event, and myr_nm_2008.sqlite leaves it empty. -->

## How the adventure ends

The adventure runs room by room until one of these happens:

- the party's time for the day is used up;
- the party leaves through an exit;
- everyone in the party is dead;
- everyone left the party at the leave-behind limit.

A party whose goals are all met heads straight for the exit.
So does a party whose `explore_dungeon` order is revoked.

**Time up.**
The report says the time is up, and the party stays where it is, with its place and plan saved for the next `explore_dungeon` or `exit_dungeon` order.

{{< callout type="warning" >}}
The order's "leave when time runs out" setting has no effect in the code: a party whose time runs out always stays inside.
To get it out, give `exit_dungeon`, or plan enough days for it to finish and walk out.
{{< /callout >}}
<!-- Dungeon_Main calls Done(l_cache_id, b_exit, ...) without an exit event when time is up; Done then sets the event number to LBound(level_events) = 0 and only leaves when it is > 0, so b_exit never takes the party out. -->
<!-- The loop's extra 1.5 hours "if short before exit" (cd_TIME_ADDED_TO_LIMIT_IF_SHORT_BEFORE_EXIT) never applies, because the plain time-limit test is joined to it with Or. -->

**Leaving.**
The party leaves through the exit it came in by, or another exit it found.
It comes out where that exit leads, picks up the cache group and gains adventuring experience of one point for every eight rooms explored, at difficulty 1.
The dungeon then forgets which rooms the party explored.

**All dead.**
The report says the whole party has died.

**The order's result.**
The order counts as successful when both goals are met, half successful when only the primary goal is, and unsuccessful otherwise.
<!-- Done receives the goals ByVal; its reset of TAKE_ALL/KILL_ALL/SCOUT does not reach Dungeon_Main, so a default run returns unsuccessful. -->
Taking all the treasure, killing all hostile beings and scouting are never marked met in the result, so an adventure with the default goal reports success in its text but counts as unsuccessful.

## Goals

| Goal | Met when |
|---|---|
| Take all treasure | never marked met; the party just explores and takes what it judges worth taking |
| Kill all hostile beings | never marked met; it makes the party more hostile |
| Get an item | any member carries an item |
| Get a story | any member knows a story |
| Kill a being | the being is dead |
| Capture a being | the being is in the party, captured |
| Free a being | the being is in the party, free |
| Scout the dungeon | never marked met; the party visits every room |

<!-- Goal_Already_Fulfilled: the GET_ITEM and GET_STORY checks don't filter on the object id. -->
The item and story checks in the code don't look at which item or story was asked for, so any item or story counts.
The capture goal has no order constant, so players can't choose it.

## What the report says

The report follows the party room by room: the dungeon's description and picture, each level's entry text, distances and directions walked, doors, finds, traps, meetings and fights, wounds and deaths, and the way out.
A concise report leaves out most of the room-by-room detail and keeps the key events.
Once in a while the report adds a sentence of colour (2.5% of the time).

## Stumbling into a dungeon

A character visiting taverns in a particular building can stumble on a hidden dungeon entrance there.
For each entrance in the building, the character tests spying against twice the entrance's hiddeness.
If the character finds one, there is a 1 in 15 chance of going in.
The character then explores with slight danger, no parley, stealing or assassination, no goals, and a concise report.

## Lairs

The lair generator was a game master's tool from 1999 for filling the map with monster lairs.
It names each lair from an adjective and a lair type (cave, den, old mill and so on; see [Dungeon Tables]({{< relref "/handbook/reference/dungeon-tables.md#lair-types" >}})).
Each lair has one level, a great hall, with an entry text for its type.

The generator picks a monster race that fits the terrain and puts a pack of them in the lair.
The pack's size sets the challenge level, which is the pack's threat divided by the square root of its size, from 0 to 7.
The lair's hiddeness grows with the terrain's hiding value and the challenge, up to 8.
Its treasure grows with the threat, partly in coins and partly in items.

The design notes give each lair type a description of the outside and the inside, and those became the entry texts.

## Where the design notes differ

The 1999 design notes describe a larger plan than the code carries out:

- The notes say a party won't go past its maximum danger; the code ignores the setting.
- The notes have a party interrupted by time save its place and go on later; the code does this, but also ignores the order's setting to leave instead.
- The notes have animals entering with a good enough handler; the code leaves them at the entrance unless a member passes the animism or adventuring check, or has animal empathy.
- The notes put up to 30 rooms on a level; the 2008 level types have 1 to 30.
- The notes set the empty-room chance at 100% for scouting and 85% otherwise; the code also uses 100% for taking all treasure and killing all hostile beings.
- The notes let a party stuck in a labyrinth give up; the code instead lets it wander at random when its charting fails.
- The notes plan to tell an item's worth from all members together; the code uses each member's trading.

## Related pages

- [Explore a Dungeon]({{< relref "/guide/how-to/explore-a-dungeon.md" >}})
- [Dungeon Tables]({{< relref "/handbook/reference/dungeon-tables.md" >}})
- [`explore_dungeon`]({{< relref "/handbook/reference/orders/explore-dungeon.md" >}}) and [`exit_dungeon`]({{< relref "/handbook/reference/orders/exit-dungeon.md" >}})
- [Magic]({{< relref "/handbook/explanation/magic.md" >}})
