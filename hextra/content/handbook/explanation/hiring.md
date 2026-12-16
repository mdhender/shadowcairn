---
title: "Hiring and New Characters"
linkTitle: "Hiring"
weight: 50
---

How the [hire]({{< relref "/handbook/reference/orders/hire.md" >}}) order wins characters into your service, how the game creates a new character when you hire by class, and how [dismiss]({{< relref "/handbook/reference/orders/dismiss.md" >}}) lets them go.

<!-- source: msim_character_actions_diplomatic (Channing's VBA, newest copy Modules_2004_11_25_00): Hire, Hire_Generate_NPC, Hire_NPC_Available_In_Habitation, Hire_NPC_Probability, Hire_NPC_Calculate_Class_Level, Hire_NPC_Get_Start_ID_Number, Apply_Money_Modifier_For_Hire, Dismiss, Social_Interaction, General_Diplomatic_Factor, Change_Following, Give_Up_Following, Failure_In_Social_Interaction. morg_generate_game_data (newest copy Modules_2008_01_06_00): Generate_Character and the routines it calls. morg_player_order_code (Modules_2008_02_04_00): myr_HIRE and myr_DISMISS parameter handling. mstd_character (Modules_2008_01_06_00), mstd_character_actions (Modules_2004_12_18_00), mstd_math (Modules_2004_11_25_00) for the helper functions. Design note: mysproj/Program & Game Mechanics/Hiring.doc (German, 22 November 2000). -->

This page explains the rules as Channing's code ran them.
The design note `Hiring.doc` (2000) describes the same feature, and the code was written from it a few weeks later.
Where the two disagree, the code is followed and the note is recorded in [the design note and the code](#the-design-note-and-the-code).
For the steps a player takes, see [hire and train]({{< relref "/guide/how-to/hire-and-train.md" >}}).

## Two ways to hire

<!-- source: Hire header comment and parameter list; myr_HIRE in morg_player_order_code (2008) -->

The hire order has two forms.

- **Hire a named character.**
  You give a target character who is in the same place as the hirer.
  The hirer tries to talk the target into leaving their present service, if they have one, and joining yours.
- **Hire by class.**
  You leave the target out (or give 0) and may name a character class and a minimum class level.
  The game first looks for a suitable person among the inhabitants of the habitation the hirer is in.
  If it finds one, it creates them as a new character, and the hirer then tries to win them over exactly as with a named target.

In both forms you offer a monthly wage in shillings.
The wage is not optional in practice: the order's default for it is "as much as needed" (`-1`), and `Hire` refuses any negative offer with the report line "Excuse me, sir, but … will probably not take up the offer to work for you if you don't offer some money at least."
The other defaults are 1 preparation day, your default urgency, no class and a minimum class level of 0.

<!-- source: myr_HIRE default d_money_amount = gcd_USE_AS_MUCH_MONEY_AS_NEEDED (-1); Hire: "If (d_offer_amount < 0)" -> cl_TEXT_CHARACTER_WILL_NOT_CHANCE_FOR_NOTHING (text 2496), gci_EXE_USER_ERROR -->

The hirer uses the best of their persuasion, negotiation and leadership/oratory skills.
They gain experience in all three afterwards, whether the hire succeeds or fails.

<!-- source: Hire: Multiple_Eff_Skill_Level(l_character, gci_SKILL_PERSUASION, gci_SKILL_NEGOTIATON, 1, gci_SKILL_LEADERSHIP_ORATORY); Multiple_Try_Get_Skill_Experience_by_Doing with the same three skills. The order reference lists only persuasion and negotiation. -->

```mermaid
flowchart TD
    A[hire order] --> B{target given?}
    B -- no --> C{hirer in a habitation<br/>of about 100+ people?}
    C -- no --> X[order fails]
    C -- yes --> D{class available here<br/>today?}
    D -- no --> X
    D -- yes --> E{rolled class level at least<br/>the minimum asked for?}
    E -- no --> X
    E -- yes --> F[create the new character]
    B -- yes --> G[talks: social interaction]
    F --> G
    G --> H{safe enough, or urgent?}
    H -- no --> Y[hirer calls it off]
    H -- yes --> I{main check}
    I -- fails --> Z[target may take offence]
    I -- succeeds --> J[target leaves old service<br/>and may join yours]
    J --> K[advance wage paid]
```

## Where you can hire by class

<!-- source: Hire_Generate_NPC; consts cl_MINIMUM_NUMBER_INHABITANTS_FOR_HIRING_NPCS = 100, cd_VARIATION_OF_HABITATION_SIZE = 0.2; mstd_habitation Population_Of_Habitation -->

Hiring by class only works inside a habitation.
The hirer's location is followed upward (out of a building or group, for example) until a habitation is found.
If there is none, the report says the hirer tried to recruit outside the city limits, and the order fails.

The habitation must also be big enough.
The game multiplies its population by a random factor between 0.8 and 1.2, and the result must be at least 100.
Otherwise the report says the town was too small, or that the peasants misunderstood the request.

### Choosing a class when you name none

<!-- source: Hire_Generate_NPC, "set character class if not set" block -->

If you name no class, the game picks one.
It walks through the habitation's population subgroups, weighted by their number of individuals, to choose a profession category, and then picks a character class of that category with equal chances.
The code meant to consider only categories whose people actually produce such characters, but its query compares a class number with a profession-category number, so in practice the list of subgroups it walks is an accident of numbering.
When the random walk runs past the end of that list, the last subgroup in it is used.

<!-- note: the SQL joins trel_people_x_character_class.fi_character_class = trel_urban_pop_subgroup.fi_profession_category; l_temp = inhabitants * Rnd, subtract dl_number_of_individuals per row until l_temp < 0; the class is then Random_Recordmove over tfix_character_class WHERE fi_profession_category = chosen category. -->

### Is the class available?

<!-- source: Hire_NPC_Available_In_Habitation, Hire_NPC_Probability; consts cl_RANDOM_HIGH_NUMBER = 1587, cl_RANDOM_HIGH_NUMBER2 = 237; mstd_math SinToRnd -->

A class is available only if the habitation has people of the class's profession category.
Every class belongs to one of ten profession categories, such as fighter, cleric, criminal or arcanist/scholar, and each urban population subgroup counts the individuals of one category.
If the first matching subgroup has no individuals, the class is not available.

The class must also occur among the habitation's peoples.
Each people has a frequency for each character class (the table `trel_people_x_character_class`).
The game picks one of the habitation's peoples with a frequency above 0 for the class, at random with equal chances, and the new character will belong to that people.
If no people there has the class, it is not available.

Finally, the class may simply not be found today.
The chance that it is found is

```text
P = 1 - (1 - f × S) ^ N
```

where:

- *f* is the class's frequency, summed over the peoples of all the habitation's urban population groups;
- *S* is the summed frequency of every class in the same profession category, over the same peoples;
- *N* is the number of individuals in the class's profession category, from the first matching subgroup.

The game does not roll a fresh random number against *P*.
It uses a fixed "quasi-random" number made from the class, the habitation, its population and the date:

```text
SinToRnd(class × habitation × 1587 + log10(population) + date / 237) < P
```

where `SinToRnd(x) = sin(x) / 2 + 0.5` and the date is the game's day number.
So asking again for the same class in the same town on the same day gives the same answer, and the answer only drifts slowly as the date and the population change.
This is deliberate: the design note says players should not be able to find a rare class just by repeating the order.

If the class is not available, the report says nobody suitable could be found, and the order fails.

{{< callout type="info" >}}
In a habitation with many fighters, a warrior is easy to find.
A class whose category has only a handful of individuals in town, such as most arcanists, is often not found at all.
{{< /callout >}}

### The new character's class level

<!-- source: Hire_NPC_Calculate_Class_Level; gcd_EPSILON = 0.01 (mstd_math). Probabilities below computed from the density with d1 = 0.95. -->

The new character's class level is a fractional number between 1 and 3.
It is drawn from a smooth distribution whose density is 0.95 at level 1 and *f* × *N* / population at level 3, a quadratic curve fitted so that the total probability is 1.
The level-3 end is tiny in practice, because it is the class's frequency times the share of the town in that profession.

| Level | Chance, typical town |
|---|---|
| 1 to 1.5 | about 42% |
| 1.5 to 2 | about 32% |
| 2 to 2.5 | about 19% |
| 2.5 to 3 | about 7% |

The average is about 1.7.
The game draws the level by halving the interval from 1 to 3 until it is narrower than 0.01, comparing the curve's integral with one uniform random number, and takes the lower end.

{{< details title="The density, for the port" closed="true" >}}
With *d1* = 0.95 and *d2* = *f* × (individuals of the category ÷ population of the habitation), the density on [1, 3] is
*a2·x² + a1·x + a0*, where

- *a2* = −3/4 + 3/4·*d1* + 3/4·*d2*,
- *a1* = 3 − 7/2·*d1* − 5/2·*d2*,
- *a0* = −9/4 + 15/4·*d1* + 7/4·*d2*.

These give *f(1)* = *d1*, *f(3)* = *d2*, and an integral of 1 from 1 to 3.
*d2* uses the first row of the query, like *N* above.
{{< /details >}}

If you asked for a minimum class level and the drawn level is lower, the report says nobody suitable could be found, and the order fails.
The minimum does not raise the level: it only filters.
Asking for level 2 therefore fails about three times in four, and level 3 always fails.

<!-- source: Hire_Generate_NPC: "If d_character_class_level >= n_desired_character_class_level Then ... Else cl_TEXT_HIRE_NPC_CLASS_NOT_AVAILABLE" (added by Channing 07.11.2004) -->

## How the new character is created

<!-- source: Hire_Generate_NPC calls Generate_Character(l_start_id_number, gob_habitation, l_people, i_character_class, d_character_class_level, , , , , , , , , , , gci_CREATION_ORIGIN_COURSE_OF_GAME); morg_generate_game_data Generate_Character (2008 copy) -->

Once a person is found, the game creates them with the same routine it used to fill the world with characters at the start of a scenario.
Only the class, class level, people and place are fixed by the hire.
Everything else comes from the people and race tables, with random variation.

The new character stands in the habitation (not in the hirer's building or group), has no superior, and is marked as created in the course of the game.
Both the hirer and the new character get a report from the hire, so the new character's report shows what was said to them.

{{< callout type="warning" >}}
The character is created before the talks begin.
If the hire then fails, or the order is rejected because no wage was offered, the new character stays in the habitation as a free character.
{{< /callout >}}

### Identification number

<!-- source: Hire_NPC_Get_Start_ID_Number; Create_GOB with b_random_id_select = False -> Get_Free_GOB_Id "choose first free id that comes up"; gcl_TEST_GOB_ID_MAX = 100 -->

The game picks a starting number at random between the lowest and the highest number of the characters the scenario placed in that habitation.
If the scenario placed none there, it looks at the scenario's characters in the surrounding area, then on the whole map (ignoring numbers up to 100).
The new character gets the first free number at or above the starting number, skipping numbers reserved for player positions.
This keeps a hired character's number from standing out among the locals.

### People, race, sex and faith

<!-- source: Generate_Character; Character_Random_Sex (cn_GENERATE_CHARACTER_TAKE_SUPPRESSED_GENDER_PROB = 0.1); Character_Random_Faith (cl_CHARACTER_FAITH_GOOD = 1, NEUTRAL = 2, EVIL = 3) -->

| Property | How it is set |
|---|---|
| People | One of the habitation's peoples who have the class, chosen as described above |
| Race | The people's dominant race |
| Sex | If the people has a dominant sex, that sex 90% of the time and the other 10%; a neuter people's members are always neuter. With no dominant sex, female or male with equal chances if the race has sexes, otherwise neuter |
| Faith | The people's dominant faith. If it has none, by the race's morality: below 2.25 the evil faith, above 4 the good faith, otherwise the neutral faith |
| First name | Drawn from the people's common names for that sex, weighted by their frequency |
| Origin | 70% rural: a random region of a realm whose dominant people this is. 30% urban: a random habitation with a population group of this people, and the name then shows the origin. If no such habitation exists, rural |
| Social class | The main social class of the class's profession category, or 20% of the time its exception social class |

<!-- source: Character_Random_Origin (cn_RURAL_CHARACTER_ORIGIN_PERCENTAGE = 0.7); Character_Social_Class (cd_GENERATE_CHARACTER_SOCIAL_CLASS_EXCEPTION_PROB = 0.2); tfix_profession_category fi_main_social_class / fi_exception_social_class -->

### Age

<!-- source: Generate_Character, Age_Phase_Boundaries (gci_AGE_PHASE_MIDDLE; cn_AGE_PHASE_YOUTH_DURATION = 1, MIDDLE = 2, OLD = 4); ci_GENERATE_CHARACTER_AGE_DECIMALS = 3 -->

Hired characters are middle-aged for their race.
The race's adult life, from its age of maturity to its life span, is split 1 : 2 : 4 into youth, middle age and old age.
The age is drawn evenly over the middle-age band and kept to three decimals, and the body age is set to the same value.
For a human (maturity 15, life span 100) that is between about 27 and 51 years.

### Attributes and loyalty

<!-- source: Character_Attribute_Randomization (Bell_Rnd(0.5, Rnd) = mean of two uniform numbers; cn_GENERATE_CHARACTER_ATTRIBUTE_VARIATION = 0.2; ci_GENERATE_CHARACTER_ATTRIBUTE_DECIMALS = 1; Random_Round); gcn_GENERATE_CHARACTER_SUPPRESSED_SEX_SIZE_FACTOR = 0.95; Basic_Loyalty_Level; Character_Random_Weight (cn_CHARACTER_RANDOM_WEIGHT_MALE_SEX_FACTOR = 1.1, cn_CHARACTER_RANDOM_WEIGHT_VARIATION = 1.33) -->

Each attribute starts from the race's value and is varied by up to 20% either way.
The factor is 1 + 0.4 × (the average of two uniform random numbers) − 0.2, so values near the race's value are the most likely.
The result is rounded to one decimal, up or down at random in proportion to the remainder.

| Attribute | Base value before the variation |
|---|---|
| Charisma, intelligence, supernaturalism, consistency, willpower, agility, beauty, constitution, quickness, strength, perception | The race's value |
| Size | The race's value, times 0.95 if the character is not of the people's dominant sex |
| Morality | The race's value times the class's morality tendency (`tfix_character_class`), so a priest is far more moral than an assassin of the same race |
| Life | The race's value times the square root of (the character's constitution ÷ 3) |
| Loyalty | Not varied: the average of the race's consistency and morality |
| Weight | The race's weight, times the square root of (strength ÷ the race's strength), times (size ÷ the race's size) squared, times 1.1 for males, times a random factor between 0.75 and 1.33 |

So a newly hired human has loyalty 3, the human average.

### Traits

<!-- source: Character_give_Traits_by_Race (cn_CHARACTER_GIVE_EXTREME_TRAIT_PROB = 0.1); trel_race_x_character_trait in myr_nm_2008.sqlite -->

Traits come from the race.
For each trait the race table lists, the character gets it if its frequency is above a random number, and it is extreme 10% of the time.
In the 2008 database only eight races have entries, such as dragonfolk (ruthless, sometimes irate) and arachnoids (often ambitious).
Humans, dwarves, elves and the other common races have none, so their hired characters have no traits at all.

<!-- note: the roll is made inside a Jet INSERT ... SELECT with Rnd() and no field argument; Access evaluates such a Rnd() once per query, not once per row, so all of a race's traits are probably decided by one number. The port should decide whether to reproduce this. -->

### Skills

<!-- source: Character_Basic_Skills_Generation; Reciprocal_Learning_Curve = level^2 * gci_EXP_PT_BASE (100); Skill_Learning_Curve = sqrt(exp / 100); gcn_BASIC_SKILL_CLASS_RELATION = 2; gci_CLASS_CLASSLESS = 34 -->

The new character gets skills that match the class level drawn earlier.
A class level *L* needs basic-skill experience of 2 × 100 × *L*² points in total, the same rule the game uses every day to work out class levels (see [character classes and class levels]({{< relref "/handbook/explanation/characters.md#character-classes-and-class-levels" >}})).

The game hands out that experience in random portions:

{{% steps %}}

### Pick skills in random order

The class's basic skills are taken in a shuffled order.
A classless character can take any skill.

### Give each one a random share

Each skill gets a random share of the total, `Int(r² × total) + 1` points for a uniform random *r* (about a quarter of the total on average), and at least 100 points for a new skill.
The last share is cut down so that the total is met exactly.
If the total is not reached after every basic skill has a share, the game goes round again, adding to the skills it already gave.

### Make sure one skill reaches the level

If no basic skill has reached level *L* by then, one of them is set to exactly *L*.

{{% /steps %}}

A skill's level is the square root of its experience divided by 100.
A level 1 warrior, for example, has 200 points spread over two or three warrior skills, with at least one of them at level 1.

### Languages

<!-- source: Character_Languages_Generation; cn_GENERATE_CHARACTER_MIN_INTELLIGENCE_FOR_LANGUAGES = gci_MEDIUM_ATTRIBUTE / 3 = 1 -->

A character with intelligence above 1 speaks their people's language fluently.
They can read and write it if they have the literacy skill or any skill that needs literacy.

### Equipment and money

<!-- source: Give_Standard_Items, Give_Standard_Clothes, Give_Spell_Ingredients, Give_Weapons_If_Missing, Wield_Weapons, Ride_Mount (morg_generate_game_data 2008); trel_standard_item_per_skill (87 rows), trel_standard_item_per_other (10 rows); cl_ITEM_PLAIN_LIGHT_CLOTHES = 1012, cl_ITEM_PLAIN_CLOTHES = 1052, cl_ITEM_FANCY_LIGHT_CLOTHES = 1032, cl_ITEM_FANCY_CLOTHES = 1072; cn_GIVE_RANDOM_MONEY_* -->

The new character is equipped for their trade:

- **Tools of their skills.**
  For each skill whose level falls in a band listed in `trel_standard_item_per_skill`, the character gets the listed items, sometimes multiplied by the skill level and rounded up or down at random.
  Armour and clothing are swapped for a variant that fits the character's size.
- **Clothes.**
  Bonded characters get plain clothes, or nothing in a warm climate.
  Privileged characters get fancy clothes.
  Everyone else gets plain clothes.
  In a warm (Mediterranean) climate the light variant is used.
- **Items for their race, people and class** from `trel_standard_item_per_other`, such as a hand axe for warriors of some peoples or a club for ogres.
- **A weapon if they lack one.**
  A character with personal, mounted or formation combat skill but no melee weapon gets a cheap, light, ordinary melee weapon, usually one of the cheapest.
- Spell ingredients for the spell symbols they know, which a newly hired character does not have.

Armour is put on, the best weapons are wielded, and a character with mounted combat skill rides any mount they own.
Monsters and artificial beings get no tools, clothes, ingredients or money, only their race items and a weapon.

Finally the character gets some pocket money: four days of their expected wage, or 1% of their wealth if that is more.
Privileged characters get at least 10 shillings, and bonded characters get half.
The amount is then varied randomly between 0.75 and 1.33 times and stored as a whole number of shillings.

<!-- note: d_amount is declared Long in Give_Standard_Items, so the money is rounded to a whole shilling (VBA rounds half to even). -->

## Winning the character over

<!-- source: Hire (2004), from "getting skill and test level" to the end -->

From here on, a named target and a newly created one are treated the same.
The hire is a contest between the hirer's skill and a test level that stands for how hard the target is to win.

### The test level

<!-- source: Hire: d_test_level = cd_STANDARD_MODIFIER_FOR_HIRE_ACTION (1.05) * Attribute_Anti_Effect_Factor(Character_Trait_Value(target, gci_TRAIT_ARROGANT)) * General_Diplomatic_Factor(...); General_Diplomatic_Factor consts: undead 4, monster 5, has no boss 0.75, has boss 1.05, cd_EXPONENT_FOR_APPLYING_DISLIKE_LEVEL = 1.3797 -->

The test level starts at 1.05 and is multiplied by:

| Factor | Effect |
|---|---|
| Target's pride | ×1.5 if arrogant, ×3 if extremely arrogant, ×0.75 if humble, ×0.6 if extremely humble |
| Undead or lycanthrope target | ×4 |
| Target of a monster race | ×5 |
| Target's superior | ×0.75 if they have none, ×1.05 if they have one |
| Target's dislike of the hirer | ×1.38 per dislike level, so ×5 at dislike 5 and ÷5 at dislike −5 |
| Small gifts | see below |
| The wage offered | see below |

**Gifts.**
The hirer also spends money on small gifts, up to the wage offered and no more than they carry.
The game works out how much the target expects, as it does for a [bribe]({{< relref "/handbook/reference/orders/bribe.md" >}}), and the gifts make the hire easier or harder depending on how the target takes them.
If they would make it harder, a clever hirer may notice in time and the gifts have no effect.
The gift money is spent whether or not the hire succeeds.

<!-- source: General_Diplomatic_Factor called from Hire with d_money_amount = d_offer_amount and the default b_actually_pay_money = True; Estimate_Bribery_Difficulty with gci_BRIBE_FOR_STANDARD_REASON; cd_MODIFIER_FOR_GENERAL_TENDENCY_OF_LIKING_MONEY = 0.8; intelligence check vs cd_DIFFICULTY_TO_REALIZE_THAT_GIFTS_ARE_NOT_WANTED = 2.5. The routine's own header says HIRE should pass FALSE ("money will be payed later on (like e.g. in HIRE)"), but Hire does not. -->

**The wage.**
The offer is compared with the wage the target would expect, which is their class's odd-job income per day (`tfix_character_class`) times their class level, or times the square root of their prestige if that is higher, times 30 days.
It is never below 15 shillings a month (half a shilling a day).
If the target already serves someone, the offer is also compared with what they are paid now.

For each comparison, the test level is multiplied by:

- 1 if the offer equals the reference wage;
- 0.75 ^ (log₂(offer ÷ reference) + 1) if the offer is higher, so 0.56 for twice the wage and 0.42 for four times;
- (offer ÷ reference)² if the offer is lower.

<!-- source: Apply_Money_Modifier_For_Hire; cd_MODIFIER_DIFFICULTY_FOR_EACH_DOUBLING_OF_FORMER_PAYMENTS = 0.75, cd_EXPONENT_OF_LOOSING_PROBABILITY = 2; Expected_Wages (mstd_character_actions 2004_12_18) * gcn_DAYS_PER_MONTH (30); gcn_SUBSISTENCE_INCOME = 0.5 -->

{{< callout type="warning" >}}
As written, a low offer makes the hire *easier*, not harder: half the expected wage multiplies the test level by 0.25.
The routine's comment says a low offer should make the hire much harder, so the exponent's sign looks like a bug.
There is also a jump at the expected wage: offering a shilling more than it gives 0.75 straight away.
{{< /callout >}}

### The talks

<!-- source: Social_Interaction; consts cd_MINIMUM_AMOUNT_OF_TIME_FOR_SOCIAL_ACTION = 6 hours, cd_TIME_NEEDED_TO_GREET_THE_OTHER = 10 minutes, cd_SOCIAL_SKILL_CHECKS_ALLOWED_PER_DAY = 1, cd_VARIATION_OF_TIME_IN_SOCIAL_INTERACTION = 0.25, cd_MINIMUM_TRIES_NEEDED_FOR_FULL_SUCCESS = 10, d_reach_level default 0.75, charisma 1.4, willpower 1.25, intelligence 1.1, fanatics 0.667, cd_DIFFICULTY_TO_STAY_CALM_PER_TRY = 0.1; Hire: cd_ADDITIONAL_AMOUNT_OF_TIME_USED_TO_FIND_NPC = 8 hours, cd_VARIATION_OF_TIME_AMOUNT_USED_TO_FIND_NPC = 0.5 -->

The hirer spends the preparation days talking to the target.
Finding a new character first uses up 4 to 12 hours of that time.
If less than 6 hours are left, there are no talks.

The two greet each other, and the report quotes their greetings if they have any.
The test level is then adjusted for both characters' minds:

- divided by 1.4 per point of the hirer's charisma above 3, 1.25 per point of willpower and 1.1 per point of intelligence (multiplied for points below 3);
- multiplied by the same factors for the target;
- multiplied by 1.5 if the hirer is a religious fanatic.

Then the hirer makes one attempt per day, each taking 0.75 to 1.25 days.
Each attempt adds a tenth of (the hirer's chance to beat the test level minus a luck roll) to a running score, which starts at 0.
The talks stop when the time is used up, when the score reaches 0.75 or −1, or when either character loses patience.
A character loses patience more easily with each attempt, and the less calm they are, the sooner: the game takes the lowest of their calm, maniacal, lazy and loose-tongued sides, and fanatics are less patient still.

The report says how many days the talks took and how well they went, and adds a line if someone lost patience.
The final score, between −1 and 1, then divides the test level by 2 ^ score: a perfect score halves it and the worst doubles it.

<!-- note: in Social_Interaction, when the TARGET is a fanatic the code reduces the HIRER's calm level (d_calm_level_character), not the target's. -->

### Calling it off

<!-- source: Hire: cd_MINIMUM_SUCCESS_PROBABILITY_BEING_WITHOUT_DANGER = 0.5, cd_DANGER_LEVEL_MODIFIER_PER_PRUDENT_TRAIT = 1.5; texts 2460, 2461 -->

Unless the order is urgent, the hirer now judges their chances.
If their chance of beating the test level, times 1.5 per point of prudence above 3 (divided for a reckless hirer), is below 50%, they give up so as not to make enemies, and the order fails.

<!-- note: the constant's comment says the 50% threshold should be scaled by the prudent trait, but the code scales the chance instead, so a prudent hirer gives up less often than a reckless one. -->

### The main check

<!-- source: Hire: d_result = Opposed_Skill_Test_Prob(skill, test) - Personal_Luck(hirer); cd_MINIMUM_LEVEL_OF_SUCCESS_OR_FAILURE_BEING_NOT_MARGINAL = 0.5; Opposed_Skill_Test_Prob = Sharp_Jump_Probability_Curve(skill - test, 0, 1, 0.9) -->

The result is the hirer's chance of beating the test level minus a luck roll between 0 and 1, so it lies between −1 and 1.
The chance is 50% when skill and test level are equal and 90% when the skill is one level higher.
The report says the target made it easy (result above 0.5), became angry (below −0.5), or was not interested enough (in between).

**If the result is above 0**, the target may change sides, in two steps:

{{% steps %}}

### Leaving their present service

A target with a superior makes a [loyalty check]({{< relref "/handbook/explanation/characters.md#loyalty-and-control" >}}) about leaving them, and leaves if the luck roll allows it.
A free target, which includes every newly created character, only needs a luck roll, and an easy one.

### Joining yours

A second luck roll decides whether they join the hirer.
The better the result, the likelier both steps are.

{{% /steps %}}

<!-- source: Change_Following(target, hirer, ..., d_result ^ 0.5, d_result ^ 0.5, morality = cd_MORALITY_OF_GIVING_UP_FOLLOWING (-0.333) or neutral if owed money, wealth gain = 12 * advance / money modifier); Give_Up_Following: leaves if Personal_Luck <= chance; ci_EXPONENT_TO_CHANCE_IF_NO_BOSS_CURRENTLY = 0.25 so a free character leaves with chance result^0.125 and no loyalty check; join if Personal_Luck < result^0.5 -->

A character who leaves a superior in another position is moved out of any group, estate, habitation or building they were in, and their old superior is told they quit.
A recruit's own followers then each decide in the same way whether to follow them into your service; those who do not become free.

If joining the hirer would put the recruit too deep in your chain of command (more than one character between them and your main character), the recruit is offered to the hirer's superior instead, with a fresh roll.

<!-- source: Change_Following: cl_MAX_LEVEL_OF_CONTROLLING_TREE = gci_MAX_CHARACTER_CONTROL_TREE_DEPTH (2) + 1 = 3; depth counts the new boss and every superior above. -->

The order counts as a full success if the target joined, half a success if they only left their old service, and a failure otherwise.

**On a full success**, the hirer pays the first wages in advance: the offer times 1.5 times a random factor between 0.5 and 1.5, so 0.75 to 2.25 months' wages, but no more than the hirer carries.
The new follower's monthly pay is set to the offer.
From then on they expect that wage every month; see [loyalty and control]({{< relref "/handbook/explanation/characters.md#loyalty-and-control" >}}) for what happens to followers who are not paid.

<!-- source: Hire: cn_WAGE_PER_MONTHS_PAYED_IN_ADVANCE = 1.5, cd_VARIATION_OF_FIRST_WAGE = 0.5 (Random_Variation 0.5 -> 0.5..1.5); dn_monthly_pay = offer, dn_payments_made = advance -->

**If the result is 0 or below**, the target may take offence.
The worse the result, the worse the possible reaction: a grudge (more dislike of the hirer), a rumour about the hirer, a call for the guards or an arrest, and in the worst case an attack.
Because the hire's failure level is at most 2 on a scale where a rumour becomes likely only from 2.5, the usual outcome is a grudge, a rumour now and then (under 20%), and an arrest or attack only rarely.
If nothing happens, both reports say so.

<!-- source: Failure_In_Social_Interaction with level = result * cd_MAXIMUM_SOCIAL_FAILURE_RESULT_HIRE (2) / -1; nothing below cd_MINIMUM_FAILURE_LEVEL = 0.5; dislike + 0.5 * level; rumour Sharp_Jump(level, 2.5, 3.5, 0.9) = 18% at level 2; arrest Sharp_Jump(level, 4, 5, 0.9) = 5% at level 2; attack Sharp_Jump(level, 5.3, 6.3, 0.9) = 3% at level 2 plus a calm check vs 4.3 -->

{{< callout type="info" >}}
For a newly created character the code passes the original target number, 0, to these reactions rather than the new character's number.
So a failed hire by class probably never provokes the new character.
{{< /callout >}}

## Dismissing a follower

<!-- source: Dismiss (msim_character_actions_diplomatic 2004); cd_TEST_LEVEL_TO_STAY_CALM = 1, cd_MODIFIER_TO_STAY_CALM_PER_DISLIKE_LEVEL = 1.1, cd_MAXIMUM_SOCIAL_FAILURE_RESULT_DISMISS = 1.5; texts 2505-2510 -->

Only a character's direct superior can dismiss them.
Anyone else gets the report line that they had no authority to dismiss that character, and the order fails.

A dismissal always succeeds.
The follower becomes free, keeps whatever they carry, and stays where they are.
Their own followers stay with them.
The dismisser's report says how easy or hard it was to tell them, depending on how much the follower dislikes the dismisser, and the follower's report says they were fired.

The follower then tries to stay calm, against a difficulty of 1.1 per point of dislike.
If they fail, they react as a target does after a failed hire, though with a failure level of at most 1.5, so a grudge is the usual result.

<!-- note: Dismiss does not reset dn_monthly_pay or dn_payments_made. -->

## The design note and the code

<!-- source: Hiring.doc (2000) text extracted with textutil; the embedded Equation.3 object holding the base probability could not be extracted. FAQ.txt (website) says hiring by class was not yet possible at the time of writing. -->

`Hiring.doc` was written on 22 November 2000, and the hiring-by-class code is dated 5 to 7 December 2000.
The code follows the note closely, with these differences:

| Topic | Design note | Code |
|---|---|---|
| Minimum habitation | About 100 inhabitants, with random variation | The same: 100, with ±20% |
| Base chance of finding the class | Given as an embedded formula, which is lost | 1 − (1 − *f* × *S*) ^ *N* |
| Quasi-random number | `SinToRnd(class × town × 1234 + log10(population) + date / 300)`; the note says any large number will do | The same with 1587 and 237 |
| Class level | Mostly 1, sometimes 2, rarely 3, never above 3.5; roughly 90%, 9% and 1% in a small town | A smooth curve from 1 to 3 with about 74% below 2 and 7% above 2.5, so much more generous |
| Class level and wage | The game would work out what level the offered wage could buy | Not done. The wage only affects the test level, and the player's minimum class level filters instead |
| Starting number | Random, near the numbers of other NPCs in the town or area, perhaps their average | A random number between the lowest and highest scenario-created character in the town, then the first free one |
| Wage | Paid 1 to 3 months in advance, based on the expected wage plus a small random and dislike factor; the player might give a maximum | The player's offer is the wage; 0.75 to 2.25 months are paid in advance |

The website FAQ from the early years answered that hiring by class was not yet possible and that only existing characters could be hired.
The order code of 2008 passes both the class and the minimum class level, and the level filter was added by Channing in November 2004, so the feature was live by then.

## Oddities in the code

<!-- source: as cited in each item -->

These quirks are what the engine did.
They matter to anyone replaying old turns, and the port has to decide whether to copy or fix each one.

- **Low wage offers help.**
  An offer below the expected wage makes the hire easier, as described [above](#the-test-level).
- **Hiring someone else's follower.**
  When the target already has a superior, `Hire` reads the field `dn_payments_made` from a query that only selects `dn_monthly_pay`.
  In Access this raises an error, which ends the order before the main check, so hiring away another position's follower probably never worked.
  The gift money has already been spent at that point.
- **Gifts are paid at once.**
  `General_Diplomatic_Factor` says hiring should only promise the gift money, but `Hire` lets it be paid.
- **Prudence.**
  A prudent hirer gives up less often than a reckless one, the opposite of what the constant's comment intends.
- **Fanatic targets.**
  A fanatic target makes the *hirer* lose patience sooner, not themselves.
- **Failed hire by class.**
  The angry reactions go to character 0 instead of the new character, and the new character stays in the world.
- **Random class.**
  With no class named, the query that picks a profession category compares class numbers with category numbers.
- **Clinch weapons.**
  When arming a new character, a clinch weapon is written into the melee-weapon slot instead of the clinch-weapon slot.
- **Hirer in a building.**
  `Check_Same_Physical_Location` compares `Physical_Location_Of(hirer, True)` with `Physical_Location_Of(target, True)`, which climbs out of a group to the habitation but stops at a building.
  So hiring by class works when the hirer is in a group in town, but fails with "target not found" when the hirer stands inside a building (leaving the newly created character behind in the town).

<!-- source: Hire lines "SELECT dn_monthly_pay FROM tkey_character WHERE fi_controlling_character>0 ..." then "rs!dn_payments_made"; Wield_Weapons "rs_equip!fi_melee_weapon = rs_item!id_item" under "find a clinch weapon"; Ensure_Correct_Action_Parameters -> Check_Same_Physical_Location (mstd_character_actions_check) and Physical_Location_Of (mstd_game_object). -->
