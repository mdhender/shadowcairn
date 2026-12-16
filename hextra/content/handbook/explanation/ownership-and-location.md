---
title: "Ownership and Location"
weight: 130
---

<!-- source: hierarchy_location.gif and hierarchy_ownership.gif (website, 2006); gamecomp.html (2006); character.html (2001), "Rules on Character Control"; appoint_leader, transfer_item, transfer_soldier_unit, dismiss, separate_from_group, switch_parent_group in tfix_order -->

Every object in the game world sits in two hierarchies at once.
The location hierarchy says where a thing is: a character is in a group, the group is in a town, the town is in an area of the map.
The control hierarchy says who commands it: the character follows your main character, and your main character is the heart of your position.

The two are separate.
Your character can stand inside a castle that belongs to someone else, and a group you lead can travel through a realm you don't rule.
Most orders care about both: the executor must be under your control, and it must be in the right place.

## Where things are

The world is divided into planes, maps and areas.

- A **plane** is a world of its own, such as Arthia, the material plane.
  Planes are reached from one another only by unusual means, such as magic or a portal.
- A **map** is part of a plane, laid out as a grid of areas.
  The maps of one plane share their coordinates, so travel from one to the next is natural.
- An **area** is one square of the map, 20 km across, with a single type of terrain.
  It is the smallest place the map knows about.

Inside an area there can be smaller places:

- **Habitations** (towns and cities) and **estates** lie in an area.
- **Buildings** lie in a habitation, on an estate, or out in an area.
- **Dungeons** lie in an area, in a habitation or in a building.

Movable things are inside one of these places:

- A **group** is in an area, a habitation, a building or a dungeon.
  A group can also be part of one larger group.
- A **soldier unit** is always in a group.
- A **character** is in an area, a habitation, a building, a dungeon or a group.
- An **item** is held by a character, a group, a building or a dungeon.
  Goods can also be held by population.

```text
plane
└─ map
   └─ area (20 km square)
      ├─ habitation ─┬─ building ── dungeon
      ├─ estate ─────┘
      ├─ dungeon
      └─ group, character
           group ── soldier units, characters, items
           character ── items
```

<!-- The text tree simplifies the location diagram: groups and characters can also be inside a habitation, building or dungeon at any level. -->

This is why you must order a character out of a building, then out of the town, before it can travel: it has to be out in the open of the area to move across the map.
See [Travel]({{< relref "/guide/how-to/travel.md" >}}).

Many orders need two things in the same place.
To hand over an item, the giver and the recipient must be in the same location, and the orders [in_same_area]({{< relref "/handbook/reference/orders/in-same-area.md" >}}), [inside_habitation]({{< relref "/handbook/reference/orders/inside-habitation.md" >}}) and [inside_building]({{< relref "/handbook/reference/orders/inside-building.md" >}}) let a move test where things are before acting.

## Who controls what

At the top of the control hierarchy is you, the player.
You have at most one position in each game.
Your **position** is everything you control, and no two positions share anything.
Items can be given away, and characters or soldiers can be lent, but they belong to one position at a time.

You control your position through your **main character**.
The main character is the only person in the world who always does what you say.
Every other character in your position follows the main character, either directly or through one other character.

### Followers and their superiors

Each follower has a direct superior: the character it answers to.
That is usually your main character, but it can be another of your characters who has followers of their own.
The rules allow at most one such intermediate superior between the main character and any follower.

If you gain a character who already leads followers of their own, each of those followers decides for themselves whether to come along.
One who comes along stays under the character you gained if that leaves only one intermediate superior, and otherwise answers to the superior above.
One who does not come along leaves both positions and serves no one.
The same limit applies to the character you gain: if the character who won them over is already an intermediate superior, they answer to that character's superior instead.

<!-- source: character.html (2001), "Rules on Character Control"; the control diagram shows the same limit as "max. 2x controller". Confirmed by msim_character_actions_diplomatic Change_Following (VBA, Modules_2004_11_25_00): cl_MAX_LEVEL_OF_CONTROLLING_TREE = gci_MAX_CHARACTER_CONTROL_TREE_DEPTH (2, mstd_global_constants) + 1; each follower of the recruit runs Change_Following itself, and one who does not change is set to fi_controlling_character = 0. -->

Some orders depend on this chain.
For example, only a follower's direct superior can [dismiss]({{< relref "/handbook/reference/orders/dismiss.md" >}}) them.

Control is never absolute below the main character.
A follower obeys according to their loyalty and character, and may refuse an order that goes against their beliefs or goals.
See [Characters]({{< relref "/handbook/explanation/characters.md" >}}).

### Groups and soldiers

A group is led by a character, and the leader owns the group.
Changing the leader with [appoint_leader]({{< relref "/handbook/reference/orders/appoint-leader.md" >}}) changes who owns it, and a deposed leader may not take it well.

Soldier units are owned by the group they are in.
To move soldiers to another group, use [transfer_soldier_unit]({{< relref "/handbook/reference/orders/transfer-soldier-unit.md" >}}), which can also hand the soldiers over to the new group's owner.

A group can join a larger group as a subgroup, and leave it again with [separate_from_group]({{< relref "/handbook/reference/orders/separate-from-group.md" >}}) or move to another with [switch_parent_group]({{< relref "/handbook/reference/orders/switch-parent-group.md" >}}).
This is how an army is made of smaller units with their own tactics.
See [Armies and War]({{< relref "/handbook/explanation/armies-and-war.md" >}}).

### Items

An item is owned by whatever holds it: a character, a group or a building.
Giving an item to someone else, with [transfer_item]({{< relref "/handbook/reference/orders/transfer-item.md" >}}), changes both where it is and who owns it.
A greedy or disloyal character may refuse to part with an item.

### Land and titles

Land is controlled through **titles**.
A title is the recognized right to rule, such as the title of a count or an emperor, and it is held by a character.
[Titles]({{< relref "/handbook/reference/titles.md" >}}) lists the kinds of title.

- A habitation or an estate is ruled by the holder of its title.
- A region is ruled by the holder of its title, and belongs to a realm.
- A realm is ruled by the holder of its title, or by an alliance.
- A title can grant lesser titles, which is how a ruler gains vassals.

Habitations and estates belong to the region whose area they lie in.
A building is owned either by a character or by a title, so a castle can belong to the office of the count rather than to the person who is count today.

Holding the right title is what lets you rule population and command armies properly.
Holding a region's title does not, by itself, give you the habitations and estates inside it: each has its own title.

<!-- source: setup.html (2001) "a basic region ... Does not include control over the other estates and habitations herein". -->

### Alliances

An **alliance** is a political faction, led by a character, that characters from several positions can join.
Members of a common alliance can cooperate more closely than players with an informal agreement.
For example, items can be handed to a character of another position more easily when both belong to the same economic alliance.

No order creates or joins an alliance.
Alliances were set up with the game world, and players could not form new ones themselves.
A player could only ask the game master through [`special_action`]({{< relref "/handbook/reference/orders/special-action.md" >}}), and in the surviving game 10 data no real player character belonged to an alliance.
<!-- source: tfix_order (2008) has no alliance order; mstd_alliance (VBA) only reads alliances; tkey_alliance rows (23) come from game-data generation (morg_generate_game_data); in myr_nm1_2004.sqlite only test position 1's character (#1) has fi_primary_political_affiliation > 0, and tdta_gamemaster_task has no alliance requests. -->
