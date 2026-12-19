---
title: "Create a Position"
weight: 10
---

<!-- source: ../handlers/registrations, ../handlers/setupentities, ../handlers/setupsubmissions, ../resources/js/pages/Setup and ../resources/js/components/SetupCharacter.tsx; game 10 prices (#94), ../game/setup/rules.go and ../tests/feature/setup_test.go -->

Your **position** is everything you control in a game.
In this lesson you'll register, spend 100 setup points on a warrior named Edric and submit your position for the game master to import.

{{% steps %}}

### Register on the Mysticora home page

Choose **Register** and fill in **Display Name**, **Login Handle**, **Email** and **Password**.
Use at least eight characters for your password and leave **Preferred Language** on **English** for this lesson.
<!-- source: morg_download_setups.bas Setup_Language, handlers/setuppositions and game/reports/generate.go -->
Your new position uses this language for reports by default.
Choose **Create Account**.
You should see your account number and login handle on the **Account** page.

If you already have an account, choose **Sign in** instead.

### Start a draft

Choose **Setup** in the navigation menu.
You can have one position per game, and a draft already counts.
If you started earlier, find your position under **Your Setup Drafts** and choose **Open Builder** to continue.

Under **Start a New Position Draft**, check the **Game** number before you continue.
This example uses **Game #10 (100 pts)**.
If your game master gave you a different number, select that game instead.

Enter `Reed Company` as the **Position Name** and choose **Create Draft**.
The **Validation Checklist** says your position needs a main character.
You'll clear that error next.

### Add your main character

Under **Characters**, enter `Edric` in **First name** and choose **Add Character**.
The first character you add gets the **(Main)** label.
Choose **Customize** beside Edric and fill in **Name and descriptors** in this order:

| Field | Choice |
|---|---|
| Race | human |
| Sex | male |
| Age | middle |
| People | Arran |
| Class | warrior |
| Social class | middle class |
| Faith | Church of Light |
| Class level | 4 |

Leave the other values as they are and choose **Save** below **Attributes**.
Look at **Used** at the top of the page.
The main character is free, but [class level 4]({{< relref "/handbook/reference/setup-points.md#class-level" >}}) costs 64 points, leaving 36.

### Claim two free skills

Under **Skills**, choose **personal combat (basic)**, enter `4` in the level box and choose **Add**.
The total jumps to 112 and the checklist reports an error because you've gone over budget.

In the new **personal combat** row, check **granted by class level** and choose **Save** on that row.
The total drops back to 64.
Repeat both steps for **using blades (basic)** at level 4.
You've now claimed two free [warrior skills]({{< relref "/handbook/reference/character-classes.md#warrior" >}}).

### Spend the remaining 36 points

Add **using shields (basic)** at level 2 and leave **granted by class level** unchecked.
It costs 12 points, bringing the total to 76.
Add **adventuring (related)** at level 2 for another 24 points.
At the same level, a [related skill costs twice as much as a basic skill]({{< relref "/handbook/reference/setup-points.md#skills" >}}).

### Submit and confirm

Check that **Used** reads **100.00 / 100.00 pts** and the checklist says **[OK] Position setup passes all checks.**
If **Submit Position** is disabled, correct each **[ERROR]** and save the changes.
If you're over budget, check that you saved both free skills.

<!-- source: ../mysticora/web/setup/class.myrPosition.php::unsubmit and ../handlers/setupsubmissions (#121) -->
Review your choices before you select **Submit Position**.
The button changes to **Submitted** and you can no longer withdraw the position yourself.
If you spot a mistake, ask an administrator to return it to draft before import.
Choose **All Drafts** and look for **Submitted** beside Reed Company under **Your Setup Drafts**.
If it still says **Draft**, choose **Open Builder** to finish submitting.

{{% /steps %}}

**Submitted** means your position is waiting for import.
Once the game master imports it and your first reports are ready, continue to [Read Your First Reports]({{< relref "/guide/tutorial/02-read-your-first-reports.md" >}}).
