---
title: "Commit a Crime"
weight: 70
---

<!-- source: steal, spy, kidnap, assassinate, odd_jobs in tfix_order; BeginnersGuide3.doc (Rogueries); msim_character_actions_criminal and mstd_deed (Modules_2004_11_25_00) for warrants and infamy -->

This guide shows how to steal, spy, kidnap or assassinate, and how to improve the odds.

Crimes are illegal, bring infamy, and can go badly wrong.
If an attempt fails, the guards or the victim may let you go, take a bribe, arrest you or fight.

## Steal

```text
steal("c#127","c#5821",2,,20)
```

Character 127 prepares for two days, then tries to steal from character 5821, with up to 20 shillings for bribes.
The empty place is whether the order is urgent.

Without more, the thief takes the most valuable things they can carry.
To steal something in particular, add the amount and the item:

```text
steal("c#127","b#44",2,,20,1,"i#555")
```

The target can be a character, a group, a town or a building.
A thief needs stealth or adventuring, and stealing, legerdemain or spying.

## Spy

```text
spy("c#127","b#44",2,,$NO,20,$MILITARY)
```

Character 127 prepares for two days, then spies on building 44 for military information, without going inside (`$NO`).
The goals are `$GENERAL` (the default), `$ECONOMICAL`, `$MILITARY`, `$CONTENTS`, `$TRAPS`, `$INHABITANTS` and `$SPY_ALL`; you can give several.

## Kidnap

```text
kidnap("The Rat Pack","c#5821",3,,$YES,20)
```

The Rat Pack prepares for three days, then kidnaps character 5821, going into the building where the victim is (`$YES`).
Unlike the other crimes, kidnapping can be done by a group, and is best done by one.
If the attempt fails, there is a fight.

## Assassinate

```text
assassinate("c#127","c#5821",5,,$YES,50)
```

Character 127 prepares for five days, then tries to kill character 5821, going into their building and spending up to 50 shillings on bribes.
An assassin needs the assassination skill, and stealth or adventuring; discovering/disarming traps helps too.
If the attempt fails and the order is urgent, a fight starts.

## Improve the odds

- **Prepare:** preparation days, the first value after the target, greatly improve the chance of success compared with acting on the spur of the moment.
- **Bribe:** the bribe amount is the most you will spend to make guards look the other way.
  `$ALL` sets no limit.
  Fighting your way through may be cheaper than bribing.
- **Decide whether to go in:** entering the building where the victim is risks discovery and traps, but is often unavoidable.

To make money from crime without planning a job, let a character take illegal odd jobs:

```text
odd_jobs("c#127",1,$YES)
```

Illegal jobs pay more than honest ones, but the character risks waking up in prison.

## If you are noticed

A crime that is noticed puts a warrant on the criminal in the region where it happened.
A clean job leaves none: a thief who gets away unseen with the goods, or an assassin who kills and slips away, is not wanted.
Most towns check for wanted characters at the gate, so a wanted character needs stealth to come and go.
Assassination, kidnapping, spying and theft also cost prestige, whether or not they succeed.

[Warrants, justice and quests]({{< relref "/handbook/explanation/warrants-justice-and-quests.md" >}}) explains warrants, arrest and prison in full.
