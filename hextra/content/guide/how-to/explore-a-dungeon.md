---
title: "Explore a Dungeon"
weight: 60
---

<!-- source: explore_dungeon, exit_dungeon, find, has_ableness, treat_wounds, revoke_orders in tfix_order; BeginnersGuide3.doc -->

This guide shows how to find a dungeon, explore it without getting killed, and get out again.
Dungeons include ruins, lairs, caves and monster dens.

## Put together a party

Explore with a group, not a lone character.
A group of five to twelve works well, and groups larger than about 10 to 20 people can't explore a dungeon at all.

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

The Rat Pack explores for two days and then leaves (`$YES`).
`$SOME_DANGER` is the most danger it will accept; where things get worse, it turns back.
The levels are `$NO_DANGER`, `$SLIGHT_DANGER`, `$SOME_DANGER`, `$GREAT_DANGER` and `$EXTREME_DANGER`.

With `$NO` instead of `$YES`, the group stays in the dungeon when the days are up.

## Choose how the party behaves

More options follow the danger level, in this order:

1. **Parley:** `$YES` to talk with anyone the party meets.
2. **Steal treasures:** `$YES` to try to take treasure by stealth.
3. **Assassinate:** `$YES` to consider killing opponents in a surprise attack; someone with the skill must be in the party.
4. **Primary goal:** what the party is there for.
5. **Primary object:** the character or item the goal is about, with its type, such as `"i#555"`.
6. **Secondary goal** and **secondary object:** a second aim.
7. **Concise report:** `$YES` for a shorter report that leaves out less important events.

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

1. On the first day, the party explores where there is no more than some danger, and stays inside.
2. The next day, character 126 treats the party's wounds.
3. If the party's ableness is at least half, it explores a day more, accepting great danger.
4. Then it leaves.

The numbers at the front are days after the default date.
`has_ableness` gives a group's average ableness, from 0 (unable) to 1 (fully able).
Wounds, ailments, fatigue and heavy loads lower it.

## Get out

A party that stays in a dungeon remains there until you order it out:

```text
exit_dungeon("The Rat Pack")
```

{{< callout type="warning" >}}
`revoke_orders` can't call off a party in a dungeon.
Plan the way out when you send the party in.
{{< /callout >}}
