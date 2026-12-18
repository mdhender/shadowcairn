---
title: "Write Your First Move"
weight: 30
---

<!-- source: BeginnersGuide1.doc and mymove1.txt (2003), checked against tfix_order in myr_nm_2008.sqlite -->

In this lesson you write your first move and submit it.
Your characters will look around town, visit a tavern, find out market prices and earn some money.

The examples use two characters, `c#123` and `c#124`.
Use your own characters' IDs instead.

This lesson assumes your characters start inside a town.
If they don't, see [Starting outside a town](#starting-outside-a-town) at the end first.

{{% steps %}}

### Start the move

Log in to the game's website, open **Moves**, and choose your position on the **Submit Moves** page.
You write your orders in the **Move File** box, one per line.

<!-- source: ../handlers/moves/moves.go ensureMoveFraming adds begin_Mys/end_Mys when the text has none. -->

A complete move file starts with a `begin_mys` line and ends with `end_mys`:

```text
begin_mys(mygame,myposition,"myname",myaccount,"mypassword")
end_mys()
```

On the website you can leave both lines out: it adds them for you, filled in from your login.
The complete moves in these lessons include them.
If you keep the `begin_mys` line, replace `mygame` and `myposition` with your game and position numbers, or leave both lines out.
See [Move File Format]({{< relref "/handbook/reference/move-file-format.md" >}}) if you want to write the whole file yourself.

### Look around town

Add this line to the **Move File** box:

```text
examine_habitation("c#123")
```

Character 123 walks around the town and looks at it.

A character is written as `c#` and its ID, in quotation marks.
A group is written the same way with `g#`.
You can also write a character's or group's name instead, such as `"Walter Freebeere"`.

### Visit a tavern

As in any good role-playing game, a tavern is a place for fun, work and news.
Add:

```text
visit_taverns("c#123",,,,10)
```

Character 123 visits the local taverns and spends at most 10 shillings.
Check the character report to see how much money the character has.

The empty places between the commas are parameters you leave out: which tavern, how many days, and whether the order is urgent.
Leaving one out gives it its default.
If you leave out the money too, there is no limit.

### Find out market prices

Next turn, you will want to buy things at the market.
To prepare, send someone to find out the prices now.
A character with the trading skill does this best.
Add:

```text
market_prices(,,1,"c#124")
```

The three places before the character are the **leading parameters**: date, retries and repeats.
You usually leave them out, but here you set repeats to 1.
Character 124 checks the prices, then checks them once more, so you can compare the two results.

<!-- source for repeats: morg_player_order_execution (VBA) runs an order once, then once per repeat. BeginnersGuide1 used 2 and said "twice", which would actually run three times. -->

### Earn some money

A character with nothing else to do can take odd jobs, such as cutting wood or performing for a crowd, depending on their class.
It won't make them rich, but it should pay for their keep.
Add:

```text
odd_jobs("c#123",1,$NO)
```

Character 123 works odd jobs for one day.

The `$NO` says the character won't take illegal jobs.
A thief or an assassin takes risks when practicing their trade, and so does a magician working magic in a town that forbids it.
Illegal jobs pay more, but the character might wake up in prison.

Names that start with `$` are **constants**: fixed values that orders understand, such as `$YES` and `$NO`.

### Check the whole move

Your move should now look like this, with your own values:

```text
begin_mys(mygame,myposition,"myname",myaccount,"mypassword")

examine_habitation("c#123")
visit_taverns("c#123",,,,10)
market_prices(,,1,"c#124")
odd_jobs("c#123",1,$NO)

end_mys()
```

Keep every quotation mark shown, and don't add others.

As a guideline, give each character no more than five substantial orders per turn, about one a day.

### Submit the move

Click **Compile & Submit Move**.

The page shows a message at the top and the **Latest Compilation Report** below the form.
The report lists each line of your move as OK, or with the error found.
A line with an error is dropped, so check that all four orders say OK.

If the message says the move was postponed, it will be compiled on the day it names, and you don't need to do anything.
See [Submit a Move]({{< relref "/guide/how-to/submit-a-move.md#submit-and-check-the-result" >}}) for the other messages.

{{% /steps %}}

When the turn has run, your reports show how your characters got on.
In the next lesson you use the market prices to go shopping.

Next: [Your Second Turn](../04-your-second-turn/)

## Starting outside a town

If your characters start somewhere other than a town, change the move like this.

**In a building inside a town:** first leave the building, then go on as above.
Put this before the other orders:

```text
exit_building("c#123")
```

**On an estate:** there is no town to examine and no odd jobs to find.
Leave the estate's castle with `exit_building` first, then try these instead:

```text
examine_item("c#123","i#124")
forage("c#123",1,,$NO)
```

`examine_item` looks at an item the character carries.
Replace `i#124` (a dagger) with one of your character's items.
`forage` hunts and gathers food for a day.
The `$NO` tells the character not to harvest the fields, because a group stripping the fields won't make friends.

<!-- 2003 guide wrote leave_building; the 2008 order list names this order exit_building and has no leave_building. -->
