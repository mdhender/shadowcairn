---
title: "Your Third Turn"
weight: 50
---

<!-- source: BeginnersGuide3.doc and mymove3.txt (2003), checked against tfix_order in myr_nm_2008.sqlite -->

In this lesson your group leaves town, travels across the map, and explores a dungeon.
It takes two moves: one to travel, and one to explore when the group has arrived.

You need a place to go.
Look in your reports for a dungeon, perhaps one a rumor told you about.
The examples use a dungeon called the Shrieking Swamp.

{{% steps %}}

### Leave town

Characters only enter and leave places when you tell them to.
Before your group can travel, it must leave the town.

Start a new move and add:

```text
exit_habitation("The Rat Pack")
```

### Travel to the dungeon

Add:

```text
move_to("The Rat Pack","Shrieking Swamp")
```

The Rat Pack travels to the Shrieking Swamp.
The target can be anything with a place on the map: a town, a dungeon, even another character or group.
Your characters must know where it is, though.

`move_to` takes the group next to a town or building, not inside it.
To go in, you would follow it with `enter_habitation` or `enter_building`.

Travel orders have no repeats parameter.

### Or plot the route yourself

Instead of naming a target, you can give the route as a list of directions with `move`.
Each digit moves one square on the map:

| Digit | Direction |
|---|---|
| 1 | north |
| 2 | northeast |
| 3 | east |
| 4 | southeast |
| 5 | south |
| 6 | southwest |
| 7 | west |
| 8 | northwest |

```text
move("The Rat Pack","132")
```

The Rat Pack goes one square north, then one east, then one northeast.
Keep the quotation marks around the digits.

<!-- source for directions: BeginnersGuide3 ("132" = north, east, northeast; "6" = southwest; "12345678" goes round in a circle). -->

You only need one of `move_to` and `move` in this move.

### Submit the move and wait

Your move should look like this:

```text
begin_mys(mygame,myposition,"myname",myaccount,"mypassword")

exit_habitation("The Rat Pack")
move_to("The Rat Pack","Shrieking Swamp")

end_mys()
```

Submit it.
When your reports arrive, check the event report to see whether the group has reached the dungeon.

### Explore the dungeon

When the group has arrived, start your next move with:

```text
explore_dungeon("The Rat Pack","Shrieking Swamp",1,$YES,$SOME_DANGER)
```

The Rat Pack explores the Shrieking Swamp for one day.
`$YES` says to leave the dungeon when the day is up.
`$SOME_DANGER` is the most danger the group will accept: if things get worse than that, it leaves early.

The danger levels, from safest to deadliest, are `$NO_DANGER`, `$SLIGHT_DANGER`, `$SOME_DANGER`, `$GREAT_DANGER` and `$EXTREME_DANGER`.

{{< callout type="warning" >}}
Dungeons are dangerous.
A group of five to twelve is better suited to exploring one than two characters on their own.
{{< /callout >}}

If you leave a group in a dungeon, it stays there until you order it out with `exit_dungeon`.

{{% /steps %}}

You have now played through the basics: reading reports, writing orders, working in a group, and traveling.

## What next

- Look through the [order reference]({{< relref "/handbook/reference/orders/_index.md" >}}) for things your characters could do.
  `explore_dungeon` alone has many more options for how the group goes about it.
- Read about [leading parameters]({{< relref "/handbook/reference/orders/_index.md#leading-parameters" >}}) to plan orders over several days.
- The [how-to guides]({{< relref "/guide/how-to/_index.md" >}}) cover common tasks in more detail.

<!--
Changes from the 2003 guide:
- leave_habitation and leave_dungeon became exit_habitation and exit_dungeon, their names in the 2008 order list.
- move's step directions are quoted, as move's own description requires.
- The guide's rogueries section (assassinate, kidnap, steal) is left for a how-to guide.
-->
