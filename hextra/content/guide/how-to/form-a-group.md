---
title: "Form a Group"
weight: 80
---

<!-- source: create_group, join_group, leave_group, appoint_leader, dissolve_group and set_group_parameter in tfix_order; Create_Group (mstd_group, VBA Modules_2004_11_25_00); Join_Group (msim_organizational_actions, Modules_2004_11_25_00); FAQ.txt (website), "Join Group order: How do I create the first group?" -->

This guide shows how to bring characters together in a group, change its leader, and break it up again.
[Armies and War]({{< relref "/handbook/explanation/armies-and-war.md#groups-fellowship-band-and-army" >}}) explains what groups are for.

## Create the group

Have the character who will lead the group create it:

```text
create_group("c#123","The Rat Pack")
```

Character 123 creates The Rat Pack where they are, as its leader.
If character 123 is not in a group yet, they join the new group at once.
A leader who is already in another group leads the new one from outside, which makes their leadership less effective.

To set the group up somewhere else, give the place as a third parameter, such as an area, a habitation or a building.
The leader then leads it from outside, until they travel there and join it with `join_group`.

You don't learn the new group's ID until your next reports.
Until then, give the group orders by its name.

## Bring in the other characters

Give each other character a `join_group` order:

```text
join_group("c#124","The Rat Pack")
join_group("c#125","The Rat Pack")
```

A character can join only if:

- they are not in another group;
- they are where the group is; if both are in the same area but apart, the character goes over to the group;
- the group is not inside a dungeon.

To move a character from one group to another, write a `leave_group` order before the `join_group`; orders for the same day run in the order you write them:

```text
leave_group("c#125")
join_group("c#125","The Rat Pack")
```

## Join another player's group

Characters from different positions can travel together.
A character can join another position's group unless that group refuses strangers.
The group's owner controls this with `set_group_parameter`:

```text
set_group_parameter("The Rat Pack",$ALLOW_CHARACTER_TRANSFER,$NO)
```

`$GROUP_ALLOW_ITEM_TRANSFER` does the same for items handed to the group by strangers, and `$ALLOW_SOLDIER_TRANSFER` for soldiers.

## Change the leader

Appoint another member as leader:

```text
appoint_leader("The Rat Pack","c#124")
```

The leader owns the group, and a deposed leader may resent it.
A character joining the group can also take over as leader, with `$YES` as the last parameter of `join_group`.

## Break the group up

Have each member leave, then dissolve the empty group:

```text
leave_group("c#124","The Rat Pack")
dissolve_group("The Rat Pack")
```

Only an empty group can be dissolved.
