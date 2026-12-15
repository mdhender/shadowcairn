---
title: "Read Your First Reports"
weight: 20
---

<!-- source: BeginnersGuide1.doc (The Reports, Preparation), tutorial_play.html (Receive First Turn); the example reports in mysticora.com/mysticora.com/examrpts/ (turn 0 of a public play position, and turn 12); morg_player_report_generate_all (VBA, 2008) -->

In this lesson you read the reports of your first turn, and write down what you need for your first move: who your characters are, where they are, and what they have.

Nothing has happened yet in your first turn.
Its reports show your position as you set it up, and tell you a little about the land around you.

The examples use made-up characters: Sir Edric (ID 123), the main character, and Mira (ID 124), a thief.
Your own characters will have other names and IDs.

{{% steps %}}

### Open your reports

Log in to the game's website, open **Reports**, and choose your position, in **English** or **Deutsch**.

Your first turn comes with a whole set of reports, one for each kind of thing a position can have.
Some of them will be empty, such as "No Buildings" if you didn't buy a building.
You can ignore those for now.

{{< callout type="info" >}}
The website's reports are a first version, and may not yet show every field these lessons mention.
{{< /callout >}}

<!-- TODO: recheck this step once the website's report page (../handlers/reports, ../resources/js/pages/Reports) shows the full reports; see issue #6. -->

### Find your characters in the position summary

Open the **Position Summary**.
It lists everything in your position, by kind, with an ID and a location for each:

```text
2 Characters
123     Sir Edric of Millbrook        Oldbridge (#321)
124     Mira 'the Wren'               Oldbridge (#321)
```

Write down each character's **ID**.
You will use these IDs to tell your characters what to do, as `c#123` and `c#124`.

Then look at the **Location** column.
Here both characters are in the town of Oldbridge, so they can start with town orders next lesson.
If your characters are somewhere else, such as on an estate or out on the map, note that too.

See [Position Summary]({{< relref "/handbook/reference/reports/position-summary.md" >}}) for every column.

### Look over a character

Open the **Status - Characters** report and find your main character.
Each character has a page or two of fields.
Don't try to read them all: look for these four things.

1. **Class and Class Level** at the top, such as "noble 2.00".
   This is what the character does best.
2. **Skills** and their **Effective Level**.
   A level of 1 means the character has properly learned the skill, and higher is better.
   Look for useful skills such as trading, which you need for the market next lesson.
3. **Possession**: what the character carries.
   Find **shilling (#1)**, the character's money, and **food (#2)**.
   Note how many shillings each character has, because you will spend some next lesson.
4. **Current Health**, which should be 100% at the start.

Attributes such as Charisma 3.40 are on a scale where 3 is average for a human.
The report rounds them, so treat them as a guide.

Do the same for each of your other characters.

See [Characters]({{< relref "/handbook/reference/reports/characters.md" >}}) for what every field means.

### Read the event report

Open the **Events** report.

This is the most important report of all.
From now on, it is where your characters tell you what they did and what happened to them, each event as a short letter or a diary entry by your main character.

In the first turn, it holds one event, **Setup Locality Knowledge**: what your characters know about the land around them.
It can list:

- the towns and cities nearby, with their IDs and map coordinates;
- dangerous places that people avoid, such as dungeons;
- rumors heard in the region;
- quests that someone nearby will reward.

Write down anything that catches your eye.
Rumors and quests tell you where adventure might be found, and the town IDs let you travel there later.

If the first page looks empty, scroll down.

See [Events]({{< relref "/handbook/reference/reports/events.md" >}}) for the layout of the event report.

### Check the orders report

Open **Status - Orders**.
For now it says "No Orders".

Once you have sent in a move, this report lists every order still waiting to run, so you can check that your orders arrived and see which ones failed and will be tried again.
See [Pending Orders]({{< relref "/handbook/reference/reports/pending-orders.md" >}}).

{{% /steps %}}

You now know your characters' IDs, where they are, what they are good at and how much money they have.
The [Reports]({{< relref "/handbook/reference/reports/_index.md" >}}) reference describes the other reports when you need them.
In the next lesson you use what you wrote down to write your first move.

Next: [Write Your First Move](../03-write-your-first-move/)
