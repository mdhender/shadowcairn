---
title: "Hire and Train"
weight: 30
---

<!-- source: hire, train, teach, dismiss in tfix_order; mysticora.com character.html (2005) notes on skills and fanaticism; msim_character_actions_diplomatic Hire and Dismiss (VBA, 2004), see the hiring explanation page -->

This guide shows how to take new characters into your service, train their skills, and let them go.
[Hiring and new characters]({{< relref "/handbook/explanation/hiring.md" >}}) explains the rules behind the hiring steps.

## Hire a character

To hire a particular character, name them and offer a monthly wage in shillings:

```text
hire("c#123","c#5821",2,,10)
```

Character 123 spends two days talking to character 5821, then offers a wage of 10 shillings a month.
The empty place is whether the order is urgent.
Always give a wage: without one the target will not even consider the offer.

To hire someone of a particular class instead, leave out the target and give the class, and optionally a minimum class level:

```text
hire("c#123",,3,,15,"warrior")
```

Character 123 looks for a warrior in the town they are in and offers 15 shillings a month.
Use the class name exactly as it appears in [character classes]({{< relref "/handbook/reference/character-classes.md" >}}).
Leave out the class to take whoever turns up.

Hiring by class only works inside a habitation of at least about 100 people that has people of that profession.
Whether a class can be found there is fixed for the day, so repeating the order at once does not help.
A new character's class level is usually between 1 and 2.
A minimum class level only rejects weaker candidates: asking for level 2 fails about three times in four, and level 3 always fails.

A hiring character does better with the persuasion, negotiation or leadership/oratory skill, more preparation days and good charisma.
A hirer who is a religious fanatic finds it hard to persuade people to join.
On success the hirer pays roughly one to two months' wages in advance, as far as their purse allows.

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
The `$YES` asks for 30 days of pure training time; in the 2008 engine both settings count only the time actually spent training, so interruptions don't shorten it.
The [train]({{< relref "/handbook/reference/orders/train.md#notes" >}}) notes give the details.
The last value is the most the pupil will pay the teacher a day.

The teacher has to make themselves available with `teach`:

```text
teach("c#123","trading",30,5,,"c#124")
```

Character 123 teaches trading for 30 days, for a salary of 5, to character 124.
The empty place limits the number of pupils, 10 by default.

To train alone, leave out the teacher.
To learn at a building, such as a school, give the building as the teacher; a teacher is assigned to you there.
Leave the maximum salary empty when you do: the building charges its own daily fee, and the 2008 engine wrongly compares a maximum salary with the number of training days.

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
The dismissed character becomes free and stays where they are, and may bear a grudge.

