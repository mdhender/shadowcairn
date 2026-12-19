---
title: "Setup Points"
weight: 70
---

<!--
source: the 2003–2006 Setup System PHP app (mysticora/Setup System: class.myrCharacter.php, class.myrGroup.php, class.myrSoldierUnit.php, class.myrEstate.php, class.myrHabitation.php) with the game 10 settings in myr_setup.sqlite (tkey_stp_conf_game and the tfix_stp_conf_* and tkey_stp_conf_* tables, fi_game = 10).
Checked against setup.html (2001), which gives the same formulas and nearly all the same prices; the differences are noted where they occur.
-->

What each purchase costs when you set up a position.
[Create a Position]({{< relref "/guide/tutorial/01-create-a-position.md" >}}) walks through a setup.

The restarted game uses the same prices as game 10, the last game in the recovered data.
Each game sets its own prices, so a future game may differ.

<!-- source: restarted game keeps game 10's setup point prices (#94). -->

## The budget

- Each position has **100 setup points**.
- Each player can have one position in each game.
- Each position has one main character, the first character you add.
  You can remove it only after removing every other character.
- The main character is free; changes to it cost points like those to any other character.
- Some choices, such as old age or a low social class, give points back.
  These count only toward the character they belong to, and at most 20 per character.
- Every character other than the main character must cost at least 5 points net.
  The main character must cost at least 0.

<!-- source: tkey_stp_play_position.fi_main_character; class.myrCharacter.php offers Delete only for other characters (SC-P2-08, SC-P2-09). -->

## Basic purchases

<!-- source: Setup/Show.tsx lists existing holdings without purchase forms (#130). -->
You can buy characters, groups, soldiers and items in the builder.
You can view existing estates, habitations and buildings there, but you cannot buy them yet.

| Purchase | Cost | Includes |
|---|---:|---|
| main character | 0 | |
| another character | 5 or more | the minimum net cost of the character |
| group | 15 | a group; add at least 5 soldiers |
| item | by price | see [money and items](#money-and-items) |

<!-- conflict: setup.html (2001) also offers regions (200), realms (500), peoples (600) and race definitions (200), bought jointly with other players for up to 50% of a position's points. Game 10's setup tables (tfix_stp_conf_game_object) offer none of these, and the setup app has no code for joint purchases. This page follows game 10. -->

## Characters

### Race, people, class and faith

Choosing a race, people, sex, character class and faith costs nothing.

### Class level

A class level costs 4 × level².

| Class level | 1 | 2 | 3 | 4 | 5 |
|---|---:|---:|---:|---:|---:|
| Cost | 4 | 16 | 36 | 64 | 100 |

A class level of at least 1 also gives the character two basic skills of the class, at the class level, for free.
Instead you can take one or two basic skills whose levels squared add up to no more than twice the class level squared.
For example, class level 2 allows two skills at level 2, or one at level 2.8.

Changing class keeps the skills but clears all free grants.
Even if a skill is basic for both classes, its **granted by class level** box clears when you save the new class.
The new class sets each skill's price until you claim the new class's free skills.

A class level must be 0 or at least 1.

<!-- source: setup.html (2001), "class level cost = 4 * (class level ^ 2)" and the free-skill rule; class.myrCharacter.php updateSkillsSetupCost repeats the rule in a comment and charges nothing for skills marked as granted by the class level. -->

### Skills

A skill costs its level squared, times a factor that depends on how the skill relates to the character's class.
Each skill bought must be at level 1 or higher.

| Skill level | 1 | 2 | 3 | 4 |
|---|---:|---:|---:|---:|
| basic skill (3 × level²) | 3 | 12 | 27 | 48 |
| related skill (6 × level²) | 6 | 24 | 54 | 96 |
| unrelated skill (12 × level²) | 12 | 48 | 108 | 192 |

[Character classes]({{< relref "/handbook/reference/character-classes.md" >}}) lists each class's basic and related skills.

The first skill that needs literacy automatically adds literacy at level 1 if the character lacks it.
While any skill needs literacy, the character must keep it at level 1 or higher.
The first level is free once per character, even if you bought literacy first.
If the checklist flags missing literacy in an older draft, add literacy at level 1 before submitting.

<!-- source: class.myrCharacter.php saveSkills and updateSkillsSetupCost; setup.html (2001) says the character "automatically" gets literacy at level 1. -->

The [skills]({{< relref "/handbook/reference/skills.md" >}}) page shows which skills need literacy.

### Attributes

Each race has a standard value for each attribute.
Raising an attribute above the standard costs points, and lowering it gives points back.
The cost depends on the difference, called the bonus:

- a bonus of up to 1 costs 5 × bonus;
- a bonus of more than 1 costs 5 × bonus².

| Bonus | 0.5 | 1 | 1.5 | 2 | 2.5 | 3 |
|---|---:|---:|---:|---:|---:|---:|
| Cost | 2.5 | 5 | 11.25 | 20 | 31.25 | 45 |

A bonus below the standard gives back the same amount, within the 20-point limit.

<!-- source: class.myrCharacter.php (main loyalty and life, lines 1214–1221; saveAttributes), handlers/setupcharacters and game/setup/rules.go -->

- No attribute can be set below 0.5.
- Size must stay between 75% and 125% of the racial standard (2.25 to 3.75 for a human).
- Lowering size or supernaturalism gives nothing back.
- Life is fixed at the racial standard for every character.
- Your main character's loyalty is fixed at the racial standard.
- Morality is chosen freely between 1 and 9, at no cost.
- Starting weight costs nothing and depends only on race: 75 kg for humans and 80 kg for dwarves and orcs.

<!-- source: class.myrCharacter.php::saveRace stores the racial weight; morg_download_setups.bas Download_Character copies it into the game. -->

If the checklist flags your main character's loyalty in an older draft, save that character again to restore the standard value.

Each character other than the main character gets free loyalty equal to half the charisma of the character they follow.
For example, if the main character has charisma 3.5, a human follower starts with loyalty 4.75 at no cost.

<!-- conflict: setup.html (2001) gives the loyalty bonus as one fifth of the main character's charisma. Game 10 sets dn_character_loyalty_bonus_factor = 0.5, and the setup app uses the charisma of the controlling character. This page follows game 10. -->

The racial standards in game 10:

| Attribute | human | dwarf | orc |
|---|---:|---:|---:|
| size | 3 | 2 | 3 |
| charisma | 3 | 2.5 | 2 |
| intelligence | 3 | 3 | 2 |
| supernaturalism | 3 | 2 | 3 |
| willpower | 3 | 4 | 2.5 |
| consistency | 3 | 3.5 | 2.5 |
| loyalty | 3 | 3 | 3 |
| agility | 3 | 3 | 3 |
| beauty | 3 | 2 | 1 |
| constitution | 3 | 4.5 | 4 |
| life | 3 | 3 | 3 |
| quickness | 3 | 2 | 3 |
| strength | 3 | 4 | 4 |
| perception | 3 | 4 | 4 |

[Attributes and levels]({{< relref "/handbook/reference/attributes-and-levels.md" >}}) describes each attribute.

### Personality traits

A character can have at most one trait of each pair.

| Trait | Cost | Opposite | Cost |
|---|---:|---|---:|
| ambitious | 7 | lazy | −5 |
| brave | 5 | fainthearted | −5 |
| rational | 3 | maniacal | −7 |
| prudent | 3 | reckless | −3 |
| tight-lipped | 2 | loose-tongued | −3 |
| ruthless | 1 | compassionate | −1 |
| humble | 1 | arrogant | −1 |
| generous | 1 | greedy | −1 |
| calm | 1 | irate | −1 |

<!-- source: tfix_stp_conf_character_trait (game 10). setup.html (2001) has the same prices without calm/irate, and spells "loose-mouthed". -->

### Languages

Your character starts fluent in the language of their people for free.
If you change peoples, a language you already bought becomes free if it is the new native language.
Characters with literacy can read and write all their languages.

<!-- source: class.myrCharacter.php::savePeople and morg_download_setups.bas::Download_Character -->

| Each other language | Cost |
|---|---:|
| basic | 3 |
| fluent | 6 |

### Spell symbols

A spell symbol costs 1, 1.5, 2 or 3 points, depending on the symbol.
Game 10 offered 33 symbols.

### Divine grace

A character with a faith other than atheism can buy divine grace.

| Divine grace | 1 | 2 | 3 |
|---|---:|---:|---:|
| Cost for a tolerant believer | 1 | 10 | 100 |
| Cost for a fanatic | 1 | 5 | 25 |

A priest gets half a point of divine grace free, or a whole point if a fanatic.

### Other choices

You choose young, middle or old age.
When the game master imports your position, the game picks a random age within that phase for your character's race.

<!-- source: mstd_character.bas::Age_Phase_Boundaries and morg_download_setups.bas::Download_Character -->

| Choice | Cost |
|---|---:|
| young or middle age | 0 |
| old age | −5 |
| privileged, priest or middle class | 0 |
| common class | −1 |
| bonded class | −5 |
| monthly wage paid to a follower by the main character | −1 per 10 shillings a month |

Only followers can receive a monthly wage.
If an earlier draft lists a wage for the main character, save that character again to clear it.

<!-- source: SC-P2-07 owner ruling, class.myrCharacter.php checks fi_controlling_character before offering monthly pay. -->

<!-- conflict: setup.html (2001) charges 3 points for a character "of incorrect social class". Game 10 sets dn_character_wrong_social_class_cost = 3, but the setup app never charges it. This page leaves it out. -->

The 2001 rules warn that a main character with a low social class will find it hard to lead or rule.
A bonded character is taken to have escaped, and may have a warrant out for them, unless they follow a noble main character who holds land.

## Groups and soldiers

A group costs 15 points and must have at least 5 soldiers.
The minimum applies to each group separately and counts all its units together.
Under **Groups & Soldier Units**, choose a soldier type, experience and number of soldiers, then choose **Add Unit**.
Your main character's race and people determine which types are available.
If you change either, remove any units that no longer qualify and choose replacements.
Each soldier costs according to experience, plus a cost for the soldier type.

| Experience | Cost per soldier |
|---|---:|
| standard | 0.25 (4 soldiers per point) |
| veteran | 1 |

| Soldier type | Extra per soldier | Who can have them |
|---|---:|---|
| archers, axemen, bandits | 0 | humans |
| orc-hunters, orc-warriors | 0 | orcs |
| crossbowmen, horse archers, men-at-arms, swordsmen | 1 | humans |
| Thelarian legionaires | 1 | humans of one people only |
| Hwordal axefighters, Hwordal crossbowmen | 1 | dwarves of one people only |
| battle engineers | 2 | dwarves of one people only |

<!-- source: tkey_stp_conf_soldier_type (game 10): fi_race and fi_people_restriction. The people IDs (90000, 90004, 24) are not named in the setup tables. -->

For example, 20 standard swordsmen cost 20 × (0.25 + 1) = 25 points, plus 15 for the group.

## Estates and habitations

The builder does not yet offer estates or habitations.
These game 10 prices include a manor for an estate or a tower for a habitation.

| Option | Estate | Habitation |
|---|---:|---:|
| basic cost, with 500 inhabitants | 50 | 80 |
| each extra inhabitant | 0.02 (50 per point) | 0.04 (25 per point) |
| a different residence | the difference from a manor | the difference from a tower |
| free town | | +5 |
| gives up its legal charter | | −10 |
| town wall | | +10 |
| harbor, on the coast or a navigable river | | +10 |

For example, an estate with a castle instead of a manor costs 50 + (40 − 10) = 80 points.

## Buildings

The builder does not yet offer buildings at these game 10 prices.

| Building | Cost |
|---|---:|
| cave, hideout, hut | 1 |
| cottage, small townhouse, storehouse | 5 |
| inn, manor, shrine, tavern, town house, workshop | 10 |
| fortified manor, large workshop, luxurious townhouse, magic laboratory, mine, tower | 20 |
| motte-and-bailey | 30 |
| castle, merchant's guild, wizard's tower | 40 |
| castle on hilltop, castle with moat | 45 |

## Money and items

One setup point buys 200 shillings.
An item costs its price in shillings divided by 200.
