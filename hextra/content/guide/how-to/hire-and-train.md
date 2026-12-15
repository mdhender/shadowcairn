---
title: "Hire and Train"
weight: 30
---

<!-- source: hire, train, teach, dismiss in tfix_order; mysticora.com character.html (2005) notes on skills and fanaticism -->

This guide shows how to take new characters into your service, train their skills, and let them go.

## Hire a character

To hire a particular character, name them and offer a monthly wage in shillings:

```text
hire("c#123","c#5821",2,,10)
```

Character 123 spends two days preparing, then offers character 5821 a wage of 10 shillings a month.
The empty place is whether the order is urgent.

To hire someone of a particular class instead, leave out the target and give the class and class level:

```text
hire("c#123",,3,,15,"warrior",2)
```

Character 123 looks for a level 2 warrior willing to work for 15 shillings a month.
Use the class name exactly as it appears in [character classes]({{< relref "/handbook/reference/character-classes.md" >}}).

A hiring character does better with the persuasion and negotiation skills.
A main character who is a religious fanatic finds it hard to persuade people to join.

A new hire obeys you only as far as their loyalty goes.
Orders that clash with a character's beliefs or goals may be refused.

## Train a skill

Any character can learn any skill, but a skill that is basic for the character's class is learned most easily, a related skill less so, and an unrelated one with great difficulty.
See [skills]({{< relref "/handbook/reference/skills.md" >}}) to check which is which.

Training only pays off over weeks, not days.
Train with a teacher if you can: it is much more effective than training alone.

```text
train("c#124","trading","c#123",30,$YES,5)
```

Character 124 trains in trading with character 123 as the teacher, for 30 days.
`$YES` counts only the time actually spent training, so interruptions don't shorten it.
The last value is the most the pupil will pay the teacher.

The teacher has to make themselves available with `teach`:

```text
teach("c#123","trading",30,5,,"c#124")
```

Character 123 teaches trading for 30 days, for a salary of 5, to character 124.
The empty place limits the number of pupils, 10 by default.

To train alone, leave out the teacher.
To learn at a building, such as a school, give the building as the teacher; a teacher is assigned to you there.

To learn a language, give the language instead of a skill.
Use the prefixes `sk#` and `la#` if a name could be either.

{{< callout type="warning" >}}
A training order takes priority over the character's older orders, which are then ignored.
Schedule the other things you want done before the training starts.
{{< /callout >}}

## Let a character go

To dismiss a character, the order must come from their direct superior:

```text
dismiss("c#123","c#5821")
```

Character 123 dismisses character 5821.

