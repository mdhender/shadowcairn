---
title: "Explore a Dungeon"
weight: 60
---

<!-- source: explore_dungeon, exit_dungeon, find, has_ableness, treat_wounds, revoke_orders in tfix_order; BeginnersGuide3.doc -->
<!-- source: msim_dungeon_adventure and myr_EXplore_DUngeon / myr_EXIt_Dungeon (Modules_2004_11_25_00), for the defaults and the settings the code ignores; see the Dungeons and Lairs page -->

This guide shows how to find a dungeon, explore it without getting killed, and get out again.
Dungeons include ruins, lairs, caves and monster dens.
For how an adventure runs, see [Dungeons and Lairs]({{< relref "/handbook/explanation/dungeons-and-lairs.md" >}}).

## Put together a party

Explore with a group, not a lone character.
A lone character can't leave anything at the entrance, and may not be able to carry on or leave an adventure that lasts more than one day.
A group of five to twelve works well.
The order's help says groups larger than about 10 to 20 people can't explore a dungeon.

Leave behind what the dungeon won't take: members who can't breathe there, races that can't go underground, members who are badly hurt, and animals without a handler.
The game leaves them at the entrance, and if too many would be left, the whole group stays outside.

Bring these skills:

- **adventuring**, the main skill for exploring.
- **mining/surveying** to find the entrance to a cave, or **discovering/disarming traps** for a building; **construction** also helps.
- **healing/medicine**, to treat wounds between days.

Travel to the dungeon first; see [Travel](../travel/).

## Find the entrance

Exploring includes looking for the way in, but a well-hidden dungeon can take a long time to find, and that time comes out of the exploring.
For a dungeon in difficult terrain, search first:

```text
find("The Rat Pack","Shrieking Swamp",5)
```

The Rat Pack spends five days searching for the Shrieking Swamp.
The more searchers with scouting skill and sharp perception, the better the chances.

## Explore

```text
explore_dungeon("The Rat Pack","Shrieking Swamp",2,$YES,$SOME_DANGER)
```

The Rat Pack explores for up to two days.
The levels of danger are `$NO_DANGER`, `$SLIGHT_DANGER`, `$SOME_DANGER`, `$GREAT_DANGER` and `$EXTREME_DANGER`.

{{< callout type="warning" >}}
Channing's code ignores both the danger level and the `$YES`/`$NO` for leaving when time runs out.
The party does not turn back from danger, and if its days run out before it has finished, it stays inside whatever you set.
Give enough days, or plan an `exit_dungeon` (see [Get out](#get-out)).
{{< /callout >}}

A party leaves by itself once it has explored every level it can reach, or has met its goals.

## Choose how the party behaves

More options follow the danger level, in this order:

1. **Parley:** `$YES` (the default) to talk with anyone the party meets.
2. **Steal treasures:** `$YES` (the default) to try to take treasure by stealth.
3. **Assassinate:** `$YES` to consider killing opponents in a surprise attack; someone with the skill must be in the party.
   The default is `$NO`.
4. **Primary goal:** what the party is there for.
5. **Primary object:** the character or item the goal is about, with its type, such as `"i#555"`.
6. **Secondary goal** and **secondary object:** a second aim.
7. **Concise report:** `$YES` for a shorter report that leaves out less important events.

These settings are stored with the adventure the first time, and later `explore_dungeon` orders for the same party carry on with them.

The goals are:

| Goal | Needs an object |
|---|---|
| `$TAKE_ALL_TREASURE` (the default) | no |
| `$KILL_ALL_BEINGS` | no |
| `$SCOUT_DUNGEON` | no |
| `$GET_ITEM` | yes |
| `$GET_STORY` | yes |
| `$KILL_BEING` | yes |
| `$FREE_BEING` | yes |

The get-item and get-story goals count as met when the party carries any item or knows any story, not only the one you named.

For example, to scout a dungeon carefully and talk rather than fight:

```text
explore_dungeon("The Rat Pack","Shrieking Swamp",1,$YES,$SLIGHT_DANGER,$YES,,,$SCOUT_DUNGEON)
```

## Explore day by day

To explore over several days, treat wounds between days, and only go on while the party is still able:

```text
explore_dungeon("The Rat Pack","Shrieking Swamp",1,$NO,$SOME_DANGER)
treat_wounds(1,,"c#126","The Rat Pack")
if has_ableness("The Rat Pack")>=0.5 then explore_dungeon(2,,"The Rat Pack","Shrieking Swamp",1,$NO,$GREAT_DANGER)
exit_dungeon(3,,"The Rat Pack")
```

1. On the first day, the party explores, and stays inside.
2. The next day, character 126 treats the party's wounds.
3. If the party's ableness is at least half, it explores a day more, carrying on where it stopped.
4. Then it leaves.

The numbers at the front are days after the default date.
`has_ableness` gives a group's average ableness, from 0 (unable) to 1 (fully able).
Wounds, ailments, fatigue and heavy loads lower it.

## Get out

A party that stays in a dungeon remains there until you order it out:

```text
exit_dungeon("The Rat Pack")
```

The party walks back to the way it came in, or another exit it found, and comes out there with whatever it left at the entrance.
Give the order to the group: a character whose group is in the dungeon can't leave alone.

If you revoke an `explore_dungeon` order, the party heads straight for the exit instead of exploring.
