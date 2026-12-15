---
title: "Travel"
weight: 20
---

<!-- source: mysticora.com move.html (2005), BeginnersGuide3.doc; move, move_to, assign_duty, equip, exit_*/enter_* in tfix_order -->

This guide shows how to move characters and groups across the map, and how to get in and out of towns, buildings and dungeons on the way.

The map is made of squares 20 km across.

## Leave where you are

A traveler must be out in the open before it can move: not inside a town, a building, a dungeon or someone else's group.
Characters never leave a place on their own, so order it first:

```text
exit_building("The Rat Pack")
exit_habitation("The Rat Pack")
```

Use `exit_dungeon` to leave a dungeon, and `leave_group` to take a character out of a group.

## Travel to a place

To travel to something with a place on the map, use `move_to`:

```text
move_to("The Rat Pack","Springfield")
```

The target can be a town, a building, a dungeon, a character or a group, as long as your travelers know where it is.

## Travel along a route

To choose the route yourself, use `move` with a string of directions, one digit for each square:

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
move("The Rat Pack","3332")
```

The Rat Pack goes three squares east, then one northeast.
Keep the quotation marks around the digits.

## Choose how to travel

`move` and `move_to` take the same optional parameters after the route or target.
Leave out any you don't need.

```text
move_to("The Rat Pack","Springfield",,$WALK,,$YES,,,$NO,$NO)
```

In order, they are:

1. **Minimum speed:** if the travelers can't reach this speed, they stop.
   Leave it out to accept any speed.
2. **Travel mode:** `$WALK`, `$FLY`, `$SAIL`, `$SWIM` or `$TELEPORT`.
   Leave it out to use any mode the travelers can.
3. **Enforce travel mode:** `$YES` to not travel at all if that mode isn't possible.
4. **Night travel:** `$YES` or `$NO`; leave it out to let the travelers decide.
5. **Prefer downstream:** on a river where the route is unclear, take the downstream arm.
6. **Prefer left stream:** on a river where the route is unclear, take the left arm.
7. **Use roads:** `$NO` keeps off roads, which avoids road tolls.
8. **Pay tolls:** `$NO` tries to avoid paying tolls.

The example walks to Springfield, travels by night, keeps off roads and tries not to pay tolls.

## Travel faster

- **Ride:** equip a mount in each character's travel equipment, for example a horse (item 6):

  ```text
  equip("c#123",$NO,,,,,"i#6")
  ```

  The `$NO` changes the travel equipment rather than the combat equipment.
  If the horses would slow the group down, for example because they are overloaded, nobody rides.
- **Take a scout or guide:** without one, travel through wilderness takes about half as long again.
  Give a character the duty:

  ```text
  assign_duty("c#124","The Rat Pack","to guide")
  ```

- **Use roads:** roads make travel about one and a half times as fast.
- **Pack food:** every character and soldier eats one food a day.
- **Avoid heavy armor** in your travel equipment: it slows travelers on foot.

## Estimate how long it takes

Travel times vary from day to day, so plan with a margin.
For a rough estimate, add up the days for each square of the route:

1. Start from the days a traveler needs for one square of grassland.
   On horseback, that is about a third of a day.
2. Divide by the terrain's factor:

   | Terrain | Factor |
   |---|---|
   | grassland, sea, wasteland | 1 |
   | reefs | 0.7 |
   | forest, hills | 0.5 |
   | forest hills, dense forest | 0.35 |
   | mountains, marsh | 0.125 |

3. Multiply by 1.5 for a diagonal step, and divide by 1.5 on a road.
4. Multiply by 1.5 in wilderness without a scout or guide.

Then add a day to be safe before giving the travelers anything else to do.

<!-- The 2005 rules page gives these factors and says they are not the exact algorithm. -->

Travel doesn't take up the whole day.
Travelers have about a fifth of each day for other orders.

## Arrive

`move_to` stops in front of a town or building, not inside it.
Order the travelers in:

```text
enter_habitation("The Rat Pack","Springfield")
enter_building("The Rat Pack","b#44")
```

`enter_habitation` has options for tolls, bribes, hiding goods and what to do if the guards refuse entry.
See [enter_habitation]({{< relref "/handbook/reference/orders/enter-habitation.md" >}}).
