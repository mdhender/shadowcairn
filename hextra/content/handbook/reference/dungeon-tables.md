---
title: "Dungeon Tables"
weight: 110
---

<!-- source: tfix_dungeon_level_type, tfix_dungeon_challenge_level, tfix_dungeon_adventure_goal, tfix_door_type, tkey_trap and trel_dungeon_level_x_trap in myr_nm_2008.sqlite; constants in msim_dungeon_adventure and Generate_Lair in morg_generate_game_data (Modules_2004_11_25_00) -->

These are the tables behind dungeon adventures.
For how they are used, see [Dungeons and Lairs]({{< relref "/handbook/explanation/dungeons-and-lairs.md" >}}).

## Level types

| Id | Level type | Rooms | Staircases (most) | Corridor length (m) | Corridors per room | Clear space (m) | Levels in 2008 |
|---|---|---|---|---|---|---|---|
| 0 | no level type | 3 | 1 | 5 | 2 | 4 | 208 |
| 1 | a few rooms | 3 | 1 | 5 | 2 | 4 | 68 |
| 2 | a great hall | 1 | 1 | 0 | 1 | 20 | 1,264 |
| 3 | many rooms | 10 | 2 | 5 | 3 | 4 | 12 |
| 4 | labyrinth of corridors | 20 | 3 | 30 | 3 | 2 | 33 |
| 5 | labyrinth of corridors and rooms | 30 | 5 | 50 | 4 | 4 | 17 |

Corridor lengths are averages, and clear space varies by up to 20% each visit.
A level with no level type is built as "a few rooms".
<!-- Create_Level_Main: Create_Graph 3, 5, 2 and ci_DEFAULT_LEVEL_TYPE = 1 when fi_level_type is 0. -->

## Challenge levels

| Level | Challenge | Levels in 2008 |
|---|---|---|
| 0 | absolutely harmless | 545 |
| 1 | mostly harmless | 133 |
| 2 | novice challenge | 219 |
| 3 | veteran challenge | 185 |
| 4 | master challenge | 116 |
| 5 | expert challenge | 91 |
| 6 | genius challenge | 75 |
| 7 | ultimate challenge | 238 |

## Goals

| Id | Goal | Order constant | Needs an object | Morality |
|---|---|---|---|---|
| 0 | none | `$NOTHING` | no | 0 |
| 1 | take all treasures | `$TAKE_ALL_TREASURE` | no | 0 |
| 2 | kill all hostile beings | `$KILL_ALL_BEINGS` | no | −1 |
| 3 | get item | `$GET_ITEM` | item | 0 |
| 4 | get story | `$GET_STORY` | story | 0 |
| 5 | kill being | `$KILL_BEING` | character | −1 |
| 6 | capture being | none | character | −0.5 |
| 7 | free being | `$FREE_BEING` | character | 0.5 |
| 8 | scout dungeon | `$SCOUT_DUNGEON` | no | 0 |

Morality weighs on each member's willingness to enter: the primary goal counts three quarters and the secondary goal one quarter.

## Doors

| Id | Door | Strength | Barred | Magical | Lockedness |
|---|---|---|---|---|---|
| 0 | no door | 0 | | | 0 |
| 1 | light wooden door | 3 | | | 1 |
| 2 | wooden door | 4 | | | 2 |
| 3 | heavy wooden door | 6 | | | 2 |
| 4 | heavy wooden house door | 7 | | | 3 |
| 5 | heavy wooden house door with sturdy lock | 7 | | | 4 |
| 6 | heavy wooden gate | 9 | yes | | 3 |
| 7 | stone door | 14 | | | 3 |
| 8 | wooden portcullis | 11 | yes | | 5 |
| 9 | iron portcullis | 12 | yes | | 5 |
| 10 | heavy fortress gate | 13 | yes | | 5 |
| 20 | heavily rusted portcullis | 6 | | | 3.5 |
| 21 | magical stone door | 14 | | yes | 5 |
| 22 | somewhat rotten door | 2 | | | 2 |
| 23 | wooden trap door | 4 | yes | | 3 |
| 24 | magical wooden door | 10 | | yes | 4 |
| 25 | magical stone gate | 20 | yes | yes | 8 |
| 26 | worn stone door | 7 | | | 3 |

Barred and magical doors can't be picked, and magical doors can't be broken down.
<!-- tfix_door_type names door 20 "heavily ruste postcullis" and door 25 "magical stone door" (German "magisches, steinernes Tor"); corrected here. -->

## Traps

Activation is the chance the trap goes off.
Victims is the most members it can hit.
Damage below 0.5 is a nuisance, and 0 or less heals.
Placed is how many times the trap is placed in a dungeon level in the 2008 data.

| Id | Trap | Trigger | Activation | Victims | Damage | Magical | Discover skill | Disarm skill | Placed |
|---|---|---|---|---|---|---|---|---|---|
| 1 | pit | touch | 0.95 | 1 | 2 | | traps | traps | 21 |
| 2 | spear trap | touch | 0.9 | 1 | 3 | | traps | traps | 15 |
| 3 | fire ball rune | proximity | 1 | 3 | 3 | yes | arcane lore | arcane lore | 5 |
| 4 | death rune | proximity | 1 | 1 | 5 | yes | arcane lore | arcane lore | 4 |
| 5 | basilisk trap | proximity | 1 | 2 | 3 | yes | arcane lore | animism | 1 |
| 10 | pit trap with sharp stones | touch | 0.95 | 1 | 2.3 | | traps | traps | 2 |
| 11 | pit trap with spears | touch | 0.95 | 1 | 2.5 | | traps | traps | 2 |
| 12 | old pit trap | touch | 0.75 | 1 | 1 | | traps | traps | 5 |
| 13 | crossbow trap | touch | 0.85 | 1 | 2 | | traps | traps | 2 |
| 14 | bolt trap | touch | 0.85 | 1 | 2.5 | | traps | traps | 3 |
| 15 | poisoned bolt trap | touch | 0.85 | 1 | 3 | | traps | traps | 2 |
| 16 | poison needles | touch | 0.95 | 1 | 3 | | traps | traps | 2 |
| 17 | poisonous dust | touch | 0.85 | 3 | 2.5 | | traps | traps | 10 |
| 18 | blade trap | touch | 0.85 | 1 | 2 | | traps | traps | 2 |
| 19 | club trap | touch | 0.85 | 1 | 2 | | traps | traps | 0 |
| 20 | needle trap | touch | 0.8 | 5 | 1.5 | | traps | traps | 1 |
| 21 | falling stone trap | touch | 0.9 | 1 | 2.5 | | traps | traps | 2 |
| 22 | collapsing roof trap | proximity | 0.85 | 4 | 2.5 | | traps | traps | 5 |
| 23 | bear trap | touch | 0.95 | 1 | 2 | | traps | traps | 1 |
| 24 | collapsing wall | touch | 0.9 | 3 | 2 | | traps | traps | 3 |
| 25 | acid trap | touch | 0.9 | 1 | 3 | | traps | traps | 1 |
| 26 | old poisoned needle | touch | 0.8 | 1 | 0.2 | | traps | traps | 5 |
| 27 | dagger trap | touch | 0.9 | 1 | 2 | | traps | traps | 2 |
| 28 | inflammable wall | proximity | 0.9 | 3 | 2.2 | | traps | traps | 3 |
| 29 | dagger-out-of-rock trap | touch | 0.9 | 1 | 1.5 | | traps | traps | 1 |
| 30 | hole-in-wall trap | touch | 0.9 | 1 | 2 | | traps | traps | 0 |
| 31 | ice rune | touch | 0.95 | 3 | 2.8 | yes | arcane lore | arcane lore | 4 |
| 32 | rust water | proximity | 0.9 | 3 | 2.1 | yes | traps | traps | 2 |
| 33 | bug swarm trap | touch | 0.9 | 6 | 1.9 | | traps | traps | 3 |
| 34 | splashing acid | touch | 0.7 | 3 | 2.7 | | traps | traps | 1 |
| 35 | life draining rune | touch | 1 | 1 | 3 | yes | arcane lore | arcane lore | 3 |
| 36 | flying sickle trap | proximity | 0.98 | 4 | 2.5 | yes | arcane lore | arcane lore | 1 |
| 37 | flying shards trap | touch | 1 | 1 | 3 | yes | traps | traps | 1 |
| 38 | tipping corridor | proximity | 0.9 | 4 | 2 | | traps | traps | 1 |
| 39 | tipping corridor with spears | proximity | 0.9 | 5 | 2.5 | | traps | traps | 0 |
| 40 | exploding rock | touch | 0.99 | 2 | 2 | yes | arcane lore | arcane lore | 1 |
| 41 | lightning trap | touch | 0.99 | 1 | 3 | yes | arcane lore | arcane lore | 2 |
| 42 | morning star trap | touch | 0.99 | 1 | 3 | | traps | traps | 0 |
| 43 | disease curse | proximity | 0.99 | 7 | 3.5 | yes | arcane lore | arcane lore | 2 |
| 44 | clasp knife trap | touch | 0.9 | 1 | 1.5 | | traps | traps | 1 |
| 45 | terrifying screams | proximity | 0.95 | 20 | 1.5 | yes | arcane lore | traps | 5 |
| 46 | freezing cold | proximity | 0.95 | 20 | 1 | yes | arcane lore | arcane lore | 3 |
| 50 | corridor filled with water and something biting | proximity | 0.95 | 5 | 0.5 | | adventuring | adventuring | 7 |
| 51 | loose stones | proximity | 0.95 | 4 | 0.4 | | mining | mining | 8 |
| 52 | poisonous mushrooms | proximity | 0.95 | 10 | 0.7 | | mining | mining | 3 |
| 53 | sharp-edged stones | touch | 0.95 | 10 | 0.2 | | adventuring | adventuring | 1 |
| 54 | noxious gases | proximity | 0.95 | 10 | 0.9 | | alchemy | alchemy | 4 |
| 55 | slippery floor | touch | 0.95 | 1 | 0.4 | | adventuring | adventuring | 7 |
| 56 | stinging insects | proximity | 0.85 | 20 | 0.2 | | adventuring | adventuring | 2 |
| 57 | dilapidated corridor | touch | 0.7 | 5 | 0.9 | | mining | mining | 2 |
| 58 | seeping acid | touch | 1 | 20 | 0.5 | | mining | mining | 3 |
| 59 | tremors in the corridor | proximity | 0.8 | 20 | 0.5 | | mining | mining | 0 |
| 60 | sulphuric gases | proximity | 0.8 | 20 | 0.2 | | mining | mining | 2 |
| 3800 | cake throwing machine | proximity | 0.4 | 1 | 0.01 | | traps | traps | 1 |
| 3801 | Jack in the box | touch | 0.95 | 1 | 0.01 | | traps | traps | 1 |
| 3802 | biting stone trap | touch | 0.75 | 1 | 0.1 | | traps | traps | 0 |
| 3803 | burp trap | proximity | 0.7 | 1 | 0.2 | | traps | traps | 0 |
| 4010 | terrible voice | touch | 1 | 1 | 0 | | traps | traps | 1 |
| 4500 | fire trap | touch | 1 | 1 | 4 | yes | arcane lore | arcane lore | 3 |
| 4501 | chest trap | touch and proximity | 1 | 1 | 3.1 | yes | traps | traps | 2 |
| 4502 | anvil trap | touch | 1 | 1 | 4 | | traps | traps | 1 |
| 7000 | (no name) | proximity | 1 | 20 | 7 | yes | adventuring | praying | 5 |
| 7001 | (no name) | proximity | 1 | 20 | 10 | yes | adventuring | praying | 2 |
| 7002 | (no name) | proximity | 1 | 20 | 15 | yes | adventuring | praying | 0 |
| 7003 | (no name) | proximity | 1 | 20 | 8 | yes | adventuring | praying | 2 |
| 7005 | book of indoctrination | touch | 0.7 | 1 | 0 | yes | arcane lore | arcane lore | 1 |

"Traps" is discovering/disarming traps, and "mining" is mining/surveying.
The trap table also gives each trap a discover level and a disarm level, but dungeon adventures don't use them: every check is made against the hiddeness the trap was placed with.
Trap 0, "no trap", is placed twice in the 2008 data.
<!-- tkey_trap 7000-7003 have no name in either language. -->

## Time

Each step of an adventure takes time out of the order's days.
Most times vary by up to 80% either way.

| Step | Time |
|---|---|
| A member's skill check | 30 seconds |
| A member's trait check | 5 seconds |
| Reading or drawing the map | 45 seconds |
| Setting off along a corridor | 2 seconds, plus the walk |
| Entering a new level | 20 seconds |
| Handling an item | 1 minute |
| Handing an item over | 30 seconds |
| Reading a story | 2 minutes |
| A trap | 3 minutes |
| A locked door | 3 minutes |
| A meeting with others | 2 minutes |
| A short rest | 5 minutes |
| First aid for one member | 6 minutes |
| Casting rescue from death | 2 minutes |
| Leaving a member behind | 5 minutes |
| Plundering | 20 minutes |
| Preparing for combat | 4 minutes |
| Changing into combat equipment at the start | up to a tenth of the order's time |

Assassinating, stealing, capturing and freeing take four times their usual time.

## Lair types

The lair generator names a lair from an adjective and a type, rolled on 1 to 21 and 1 to 18.

**Adjectives:** smelly, dark, threatening, gloomy, sinister, haunted, dangerous-looking, overgrown, forgotten, inhospitable, wet, dirty, unknown, cursed, foul creature's, beast-infested, vile monster's, man-eating, plain, mostly harmless, sleepy.

| Roll | Type | Building type |
|---|---|---|
| 1–4 | cave | |
| 5 | grotto | |
| 6–8 | lair | |
| 9 | cavern | |
| 10 | den | |
| 11 | mine shaft | mine |
| 12 | underground chamber | |
| 13 | dugout | |
| 14 | quarry | |
| 15 | ruined farmhouse | manor |
| 16 | old mill | mill |
| 17 | hollow | |
| 18 | hideout | |

<!-- Generate_Lair has a second Case 6 ("hidden") and second Cases 11 and 12 ("limestone cave", "crevice"); VBA takes the first match, so those can never be rolled. Lair Auto-Texts.doc lists all 15 types. -->
The code also has a "hidden" adjective and "limestone cave" and "crevice" types, with their own descriptions, but repeats the roll numbers of earlier entries, so they never come up.
