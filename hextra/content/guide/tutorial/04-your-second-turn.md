---
title: "Your Second Turn"
weight: 40
---

<!-- source: BeginnersGuide2.doc and mymove2.txt (2003), checked against tfix_order in myr_nm_2008.sqlite and the compiler tests in ../game/orders -->

In this lesson you go shopping, form a group, and write orders that react to what happens.

Start a new move the same way as last time, on your position's move page.
The examples again use the characters `c#123` and `c#124`.

{{% steps %}}

### Read what happened

Open your event report first.
It shows how your characters carried out last turn's orders.

Find the results of `market_prices`.
You need them to decide what to pay at the market.

### Go shopping

Add a `buy` order:

```text
buy("c#124",2.5,2,4,1,124,5)
```

Character 124 goes to the market and buys 2.5 units of food (item 2) for at most 4 shillings each, and 1 dagger (item 124) for at most 5 shillings.
Use prices from your own market report.

Each item takes three values: how many, which item, and the highest price.
You can give an item by its number or by its name.
To buy several kinds of item, add three more values for each.

Market prices are haggled over, so send someone with the trading skill if you can.
If you are stuck for something to buy, buy food: you will always need it.

{{< callout type="info" >}}
You can leave out the highest price when you buy a single item, but then the character pays whatever it takes.
{{< /callout >}}

### Form a group

A group lets characters travel and act together, which lowers the risk of many actions.
Group members can also share supplies, such as food.

Watch the group's morale, though.
Characters who don't get on, and things going badly, lower morale, and a group with low morale can fall apart.

Add:

```text
create_group("c#123","The Rat Pack")
```

Character 123 creates a group called The Rat Pack, as its leader.
Since character 123 is not in a group yet, it joins the new group at once.
<!-- source: Create_Group (mstd_group, VBA 2004) calls Join_Group when the leader is at the new group's location -->

You don't learn a new group's ID until your next reports.
To give the group orders this turn, use its name.

### Join the group

Add a `join_group` order for each other character who should be in the group:

```text
join_group("c#124","The Rat Pack")
```

A leader who is actually in the group does a lot for its morale.

### Hand over supplies

Characters in a group can take food from the group's own stock.
Have character 124 hand over all of the food they carry:

```text
transfer_item("c#124","The Rat Pack",,$ALL,2)
```

The place after the recipient says whether the order is urgent; leave it empty.
Then come the amount and the item, here `$ALL` of item 2, food.
To hand over more kinds of item, add an amount and an item for each.

### React to what happens

You don't have to wait for next turn to react to how an order went.
An `if ... then` line carries out an order only when a condition holds.

Add:

```text
if has_item("c#123",124)=0 then buy("c#123",1,124)
```

If character 123 has no dagger, they buy one.

This is useful at the end of a move, so that nobody wastes time:

```text
if has_time_left("The Rat Pack") then visit_taverns("The Rat Pack",,,,5)
```

If the group has time left at the end of the day, it goes to the taverns, spending at most 5 shillings.

### Ask about quests

Quests bring rewards such as money or a title.
<!-- source: msim_quest Claim_Reward (VBA, Modules_2004_11_25_00) gives no experience and no prestige; see handbook/explanation/warrants-justice-and-quests.md -->
Certain characters and buildings hand them out, such as a town's city hall.

Find the ID of a building in your `examine_habitation` report from last turn, and add:

```text
query_quest("The Rat Pack","b#44")
```

The Rat Pack asks at building 44 about the quests on offer there.
Replace `b#44` with your building's ID.

### Check and submit the move

Your move should now look like this:

```text
begin_mys(mygame,myposition,"myname",myaccount,"mypassword")

buy("c#124",2.5,2,4,1,124,5)
create_group("c#123","The Rat Pack")
join_group("c#124","The Rat Pack")
transfer_item("c#124","The Rat Pack",,$ALL,2)
if has_item("c#123",124)=0 then buy("c#123",1,124)
query_quest("The Rat Pack","b#44")
if has_time_left("The Rat Pack") then visit_taverns("The Rat Pack",,,,5)

end_mys()
```

Submit it as before.

{{% /steps %}}

You now have a group with supplies, and maybe a quest.
In the next lesson the group leaves town.

Next: [Your Third Turn](../05-your-third-turn/)

<!--
Changes from the 2003 guide:
- gb#222 became b#…: the 2008 game object table gives buildings the letter b.
- transfer_item examples gained the empty urgent? place that its syntax requires.
- visit_taverns("The Rat Pack", , , 5) became ,,,,5: money amount is the fourth parameter after the executor.
-->
