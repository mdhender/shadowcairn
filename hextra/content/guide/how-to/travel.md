---
title: "Travel"
weight: 20
---

<!-- source: mysticora.com move.html (2005), BeginnersGuide3.doc; move, move_to, assign_duty, equip, exit_*/enter_* in tfix_order; checked against msim_movement (VBA, Modules_2004_11_25_00), see the Movement and Travel page -->

This guide shows how to move characters and groups across the map, and how to get in and out of towns, buildings and dungeons on the way.
For how the game works out travel speed, see [Movement and Travel]({{< relref "/handbook/explanation/movement.md" >}}).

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
You can also give coordinates on the same map, such as `"12/40"`.
The travelers head in a straight line towards where the target was on the first day, whatever lies in between, so use `move` to steer around mountains and water.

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

1. **Minimum speed:** a speed category; the travelers won't enter a square where their speed would fall more than 2 below it.
   Leave it out to accept almost any speed.
2. **Travel mode:** `$WALK`, `$FLY`, `$SAIL`, `$SWIM` or `$TELEPORT`.
   Leave it out to use any mode the travelers can.
3. **Enforce travel mode:** `$YES` to not travel at all if that mode isn't possible.
4. **Night travel:** `$YES` to travel by night; leave it out to let the travelers take whichever is faster.
   Avoid `$NO`: the 2004 engine then ignores terrain and moves the travelers about one square a day.
5. **Prefer downstream:** on a river where the route splits, take the downstream arm.
6. **Prefer left stream:** on a river where the route splits, take the left arm.
   With neither set, the arm is chosen at random.
7. **Use roads:** `$NO` gives up the speed of roads.
8. **Pay tolls:** meant for road tolls, but the 2004 engine has none, so it has no effect.

The example walks to Springfield by night and gives up the roads.

## Travel faster

- **Ride:** equip a mount in each character's travel equipment, for example a horse (item 6):

  ```text
  equip("c#123",$NO,,,,,"i#6")
  ```

  The `$NO` changes the travel equipment rather than the combat equipment.
  If the horses would slow the group down, for example because they are overloaded, nobody rides.
- **Take a scout or guide:** a group finds its way with the scouting skill of whoever has the duty to scout or to guide, or else its leader.
  Without a skilled one, travel through wilderness takes about 1.7 times as long.
  Someone from the region you are crossing helps most.
  Give a character the duty:

  ```text
  assign_duty("c#124","The Rat Pack","to scout")
  ```

  A scout counts its full skill but moves a little slower itself; a guide doesn't slow down but counts its skill less in wilderness.

- **Use roads:** roads make travel on foot or by ship about 1.4 times as fast.
- **Keep the group small or well led:** large groups are slower, less so with a leader skilled in leadership and tactics.
- **Don't overload:** if the group carries more than its people and pack animals can bear, everyone slows down.
- **Pack food:** every character and soldier eats one food a day.
- **Avoid heavy armor** in your travel equipment: it slows travelers on foot.

## Estimate how long it takes

Travel times vary from day to day, so plan with a margin.
For a rough estimate, add up the days for each square of the route:

1. Start from the days a traveler needs for one square of grassland.
   On foot, a human needs half a day; on horseback, about a third of a day.
2. Divide by the terrain's factor:

   | Terrain | Factor |
   |---|---|
   | grassland, sea, wasteland | 1 |
   | reefs, desert | 0.7 |
   | forest, hills | 0.5 |
   | forest hills, dense forest | 0.35 |
   | jungle | 0.25 |
   | mountains, marsh | 0.125 |

3. Multiply by 1.4 for a diagonal step, and divide by 1.4 on a road.
4. Multiply by 1.7 in wilderness without a skilled scout or guide.
5. In cold seasons, multiply by 1.4 in cold country and by 2 in extreme cold.

Then add a day to be safe before giving the travelers anything else to do.

<!-- The 2005 rules page gives these factors and says they are not the exact algorithm; it gives 1.5 for diagonals, roads and the missing guide. The 1.4 and 1.7 come from the engine: a diagonal step is √2 longer, a road adds one speed category (×√2), and a non-scouting guide in wilderness loses 1.5 categories (×2^0.75). Cold costs 1 and 2 categories (tfix_temperature). -->

Travel doesn't take up the whole day.
Travelers have about a fifth of each day for other orders.

## Arrive

`move_to` stops in the open of the target's square, not inside the town or building.
Order the travelers in:

```text
enter_habitation("The Rat Pack","Springfield")
enter_building("The Rat Pack","b#44")
```

`enter_habitation` has options for tolls, bribes, hiding goods and what to do if the guards refuse entry.
See [enter_habitation]({{< relref "/handbook/reference/orders/enter-habitation.md" >}}).
