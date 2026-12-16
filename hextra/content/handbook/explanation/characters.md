---
title: "Characters"
weight: 30
---

The heroic subgame: how characters are described and how they develop.

## What characters are for

<!-- source: mysticora.de character.html (2006), opening paragraph; mysticora.com gamecomp.html, "Characters/Monsters" and "Position" -->

Characters are the people who do things in Mysticora.
Nearly every action except the most trivial has to be carried out by a character, who is the executor of the order.
Characters make items, lead troops, rule population, trade, spy and cast spells.
How well a task goes depends on the executor, and above all on their skills.

Your position is everything you control, and at its heart is your main character.
The game assumes that you are your main character, and that the other characters in your position are followers carrying out the main character's orders.
That is why the relationship between the main character and each follower matters: a follower who is disloyal, or who is told to do something against their conscience, may refuse the order or leave you altogether.
See [ownership and location]({{< relref "/handbook/explanation/ownership-and-location.md" >}}) for how control passes down from the main character to everything else.

Every character, monsters included, has an identification number.
The numbers are handed out at random, so a number tells you nothing about who the character is or who controls them.

## Four kinds of description

<!-- source: mysticora.com character.html (2001) and mysticora.de character.html (2006), "four groups of parameters" -->

A character is described in as much detail as in a pen-and-paper roleplaying game.
The rules sort that detail into four groups:

- **Basic descriptors** say who the character is: name, appearance, greeting text, sex, race, people, place of origin, social class, faith, character class and age.
  Apart from age and class level, these rarely change.
- **Attributes** let you compare all characters on a common scale: strength, intelligence, charisma and so on.
  They can move up or down, and items in use can affect them.
- **Skills** measure what the character has learned.
  They normally only go up.
- **Statuses** describe the character's current situation: wounds, ailments, imprisonment, travelling incognito, fame and divine grace.

Beyond these four groups, a character also has possessions, equipment, a combat tactic, duties and a location.
The 2001 rules said a report would show only values that differ from the normal, but the character report lists every attribute as a rounded number, average ones included.
<!-- source: morg_player_report_generate_all (VBA, Modules_2008_01_06_00) rounds and writes all thirteen attributes for every character; examrpts/character.pdf shows 3,00 values. Corrects the 2001 character.html claim. -->

## Attributes

<!-- source: mysticora.de character.html (2006), "Anmerkungen zu Attributen" and "Auswirkungen niedriger oder hoher Eigenschafts- oder Fertigkeitswerte"; tfix_skill attribute exponents -->

Attributes are a character's natural talents.
The mental ones are charisma, intelligence, willpower and supernaturalism.
The personal ones are morality, consistency and loyalty.
The physical ones are agility, beauty, constitution, life, quickness, strength, perception and weight.
[Attributes and levels]({{< relref "/handbook/reference/attributes-and-levels.md" >}}) lists what each one does and the words reports use for its levels.

For humans an attribute runs from 0 to 6, and 3 is the biological average.
The average in the game world is a little lower, because most of its people are underfed and overworked.
Almost nothing has an attribute of 0, since that would usually mean it could not survive.
Monsters and exceptional beings can go above 6.

What counts is the ratio between two values, not the difference.
The website's examples: a character with strength 5 does roughly 70% more damage than one with strength 3, and a character with intelligence 4 is twice as clever as one with intelligence 2.
CJ Games deliberately kept the exact formulas secret, so that players would play by feel rather than by number-crunching.

Attributes also decide how fast a character learns each skill.
Every skill has primary attributes that count most and secondary attributes that count less, as listed on the [skills]({{< relref "/handbook/reference/skills.md" >}}) page.
A clever character learns trading quickly, and an agile one learns lock picking quickly.

## Skills

<!-- source: mysticora.de character.html (2006), "Anmerkungen zu den Fertigkeiten"; tfix_skill_class_relation_factor -->

Skills are what a character can actually do.
Anyone can learn any skill, given someone to teach them.
What differs is how easily they learn it.

### Basic, related and unrelated skills

Each character class sorts every skill into one of three kinds.
A basic skill is part of the class's own trade and comes easily.
A related skill takes twice as long to learn, and an unrelated skill four times as long.
A warrior picks up any weapon skill quickly, but can learn spellcasting only with great difficulty.
The [character classes]({{< relref "/handbook/reference/character-classes.md" >}}) page lists each class's basic and related skills; everything else is unrelated.

Skills also differ in difficulty on their own.
Most weapon skills are easy, most mundane skills are average, and most magic skills are hard.
<!-- conflict: the website's list of skills that need literacy leaves out heraldry; tfix_skill.db_literacy_needed includes it. This page defers to the skills reference, which follows the table. -->
Some skills need literacy before they can be learned, and clairvoyance and sorcery need an inborn [special ability]({{< relref "/handbook/reference/special-abilities.md" >}}), second sight or a hypnotic voice.

### Skill levels

<!-- source: mstd_character Skill_Learning_Curve and gcn_NOVICE_SKILL_LEVEL (VBA, 2008); morg_player_report_generate_all (2008), skills rounded by Report_Round with cn_PLAYER_REPORT_ATTRIBUTE_EXACTNESS = 2.2; examrpts/character.pdf ("Effective Level" 1,00 and 3,00) -->
<!-- conflict: the 2001 English page names five skill levels (beginner, advanced, master, expert, genius), and the 2006 German page says "Anfänger = 1 und Genie = 6". No engine code turns skill values into these words; reports gave the number. -->

A skill level is a number with no upper limit.
Level 1 is a novice: someone who has properly learned the skill.
Reports give the level as a rounded number, such as 1.00 or 3.00, not as a word.
Each further level is harder to reach than the last.

### Amateur levels

<!-- source: mysticora.de character.html (2006), "Amateurstufen"; tfix_skill.db_allow_amateur_level (the two lists agree); mstd_character Amateur_Skill_Level and Skill_Level (VBA, Modules_2008_01_06_00): only skills with db_allow_amateur_level, 0 without a needed special ability, otherwise half of gcn_NOVICE_SKILL_LEVEL scaled by the skill's attribute factor; a learned level below 1 uses the higher of the two. -->

Some skills can be used at an amateur level by someone who has never learned them.
Anyone can try to haggle, sneak or swing a club.
An average character's amateur level is about half of level 1, and a talent for the skill's attributes raises it.
A character who has started learning such a skill but is still below level 1 uses whichever is higher.
Other skills, such as alchemy or white magic, have to be learned before they can be used at all; the skills page marks which is which.
A skill that needs a special ability has no amateur level without it.

### How skills grow

<!-- source: msim_character_actions_training (VBA, Modules_2008_02_04_00): cd_MODIFIER_FOR_TRAINING_ALONE = 1/2, pupils below gcn_NOVICE_SKILL_LEVEL removed when training alone, Check_Teachers_Reputation (teacher's skill > pupil's); mstd_character Skill_Learning_Curve (level = √(experience ÷ 100)) and Get_Skill_Experience_by_Doing; tfix_skill.db_acquire_by_doing; mysticora.com character.html, notes on combat ability -->

There are two ways to improve a skill: training and using it.

Training is the main way.
It is done with the [train]({{< relref "/handbook/reference/orders/train.md" >}}) order, and a teacher gives the [teach]({{< relref "/handbook/reference/orders/teach.md" >}}) order; [hire and train]({{< relref "/guide/how-to/hire-and-train.md" >}}) shows how.
A character can only train alone in a skill they already have at level 1 or more, and then learns at half the speed.
To learn a new skill, or one still below level 1, they need a teacher.
A teacher must be better at the skill than the pupil, and the bigger the gap, the faster the pupil learns.
Teaching many pupils at once slows each of them down.

Experience grows quadratically: level 1 takes 100 experience points, level 2 takes 400 and level 3 takes 900.
The website's example: a character with personal combat 2 and using axes 2 fights as well, with an axe, as one with personal combat 4 and no weapon skill.
The first needs about 800 experience points in all, the second about 1,600.
This is why it usually pays to spread learning over two related skills rather than push one very high.

Characters also gain experience by using a skill they have at level 1 or more.
Some skills, such as foraging, scouting, stealing, persuasion and personal combat, can even be picked up from nothing this way; the skills page marks each one.
Using a skill in a dungeon teaches twice as much, and so does using a skill in combat, unless it is a weapon or combat skill.
A spell cast in either place teaches four times as much.
<!-- source: mstd_character Get_Skill_Experience_by_Doing (VBA, Modules_2008_01_06_00): cd_EXPERIENCE_GAIN_FACTOR_ADRENAL_SITUATION = 2 inside a dungeon or for a combat action with a skill that is not a weapon skill, formation, mounted or personal combat, times cd_EXPERIENCE_GAIN_FACTOR_ADRENAL_SITUATION_SPELLCASTING = 2 for spellcasting. -->

## Character classes and class levels

<!-- source: mysticora.com character.html (2001); tfix_character_class_level; mysticora.com setup.html (2001), "Class Level" -->
<!-- conflict: the website names six class levels (untrained, novice, adept, master, expert, genius). tfix_character_class_level has five, novice to genius. This page follows the table. -->

A character's class is their profession.
It records their background, their usual place in society and, most importantly, which skills come easily to them.
Two warriors usually have similar skills, but the class is only a label for what a character has learned, not a limit on what they may learn.

The class level says how far the character has advanced in that profession, from novice through adept, master and expert to genius.
It can be fractional.
The [class levels]({{< relref "/handbook/reference/character-classes.md#class-levels" >}}) table gives the names.
At setup, buying a class level also gives the character two basic skills at that level; see [setup points]({{< relref "/handbook/reference/setup-points.md" >}}).

After setup, the class level follows the character's skills.
At the end of each day the game recalculates it from the character's basic skills for the class, taking the lower of two values:

- the level of their best basic skill;
- the level they would have if half of all their experience in basic skills were in one skill.

So a character becomes a master of their class by being a master of one basic skill and also well practised in the others.
<!-- source: msim_day_end (VBA, 2008) calls Calc_Class_Level; mstd_character Calc_Class_Level = Minimum(Skill_Learning_Curve(max), Class_Level_by_Experience(sum)), where Class_Level_by_Experience divides the sum by gcn_BASIC_SKILL_CLASS_RELATION = 2. -->

The class level matters elsewhere too: it sets what a character earns doing [odd jobs]({{< relref "/handbook/reference/orders/odd-jobs.md" >}}), you name it when you [hire]({{< relref "/handbook/reference/orders/hire.md" >}}) by class, and a high class level adds to fame.

## Personality: traits, morality and faith

<!-- source: tfix_character_trait; tfix_alignment; mysticora.de character.html (2006), notes on fanaticism -->
<!-- conflict: the website lists seven trait pairs (including "courageous - fainthearted"). tfix_character_trait has ten pairs, adds tight-lipped/loose-tongued, humble/arrogant and calm/irate, and names "brave" rather than "courageous". This page follows the table. -->

Characters have personalities, and the game uses them when deciding what a character will do.
Traits come in opposed pairs, such as brave and fainthearted, ambitious and lazy, or generous and greedy.
[Character Traits]({{< relref "/handbook/reference/character-traits.md" >}}) lists them all.
A character can have one side of a pair, mildly or extremely, or neither.
A fainthearted character will not enter dungeons or accept duels.
A lazy one takes longer over tasks.
A greedy one is easily bribed and will not give up possessions.

Morality places a character between good and evil.
Every order has a morality rating, which the order reference lists in each order's table.
Ordering a good character to do something malicious, such as an [assassination]({{< relref "/handbook/reference/orders/assassinate.md" >}}), risks a refusal.
<!-- source: mysproj "Spielerbefehle Aktionsfunktionen.doc", section on order morality -->

Every character has a faith, and atheism counts as one.
A fanatic gains more divine grace than a tolerant believer, but finds it hard to deal with people of other faiths.
A fanatic main character in particular will struggle to persuade or hire new followers, so fanaticism is a poor choice for a diplomat.

## Loyalty and control

<!-- source: mysticora.de character.html (2006), "Regeln zur Charakterkontrolle"; tfix_character_trait effect texts; mysproj "Transfer Item.doc" (main character needs no loyalty check) -->

The only character you control completely is your main character.
Everyone else obeys as far as their loyalty goes, and the game checks loyalty whenever an order might be unwelcome.

The check weighs how unwelcome the order is against the follower's loyalty.
An order weighs more the more dangerous it is, the more it goes against the follower's morality, the less legal it is, and the more wealth or prestige it costs them.
An order a follower likes, such as an evil deed for an evil character, can even raise their loyalty.

The follower's side of the scale depends on:

- their loyalty to their controlling character;
- whether the order is urgent: an urgent order is harder to refuse, especially for a weak-willed follower or one whose master is powerful;
- their consistency (called integrity in the early drafts): a character with low consistency decides more at random;
- their traits: a prudent character shies from danger, a brave one less so, a generous one cares less about money and a humble one less about prestige;
- the morale of their group.

This keeps out actions no real follower would agree to, such as suicide missions or a good character committing murder.
The less welcome the order, the likelier the follower is to refuse it, and an order that outweighs their loyalty is always refused.
Unwelcome orders wear a follower's loyalty down, and welcome ones build it up.
A follower pushed into an order they hate by making it urgent may quit your service, and one whose loyalty falls to 0 leaves.
Followers you don't pay what you promised face the same check at the end of the day, and may stop working for you.
<!-- source: mstd_character Loyalty_Check (VBA, 1997–2008); msim_day_end (2008), loyalty checks for unpaid followers. The draft "Loyalty Check Calculation.doc" (1998) could not be extracted, but the code is the later authority. -->

Loyalty can be won and lost by other people's actions as well.
Another position can try to [befriend]({{< relref "/handbook/reference/orders/befriend.md" >}}), [bribe]({{< relref "/handbook/reference/orders/bribe.md" >}}), [convince]({{< relref "/handbook/reference/orders/convince.md" >}}), [seduce]({{< relref "/handbook/reference/orders/seduce.md" >}}) or [threaten]({{< relref "/handbook/reference/orders/threaten.md" >}}) your followers away, and you can do the same to theirs.
[Hiring and New Characters]({{< relref "/handbook/explanation/hiring.md" >}}) explains how `hire` wins a character over.

Control can pass through at most one intermediate character.
If you win over a character who already has followers, each of those followers decides for themselves whether to come along.
One who comes along stays under the character you won over if the chain has room, and otherwise answers to the character above.
One who does not come along leaves both positions and serves no one.
<!-- source: msim_character_actions_diplomatic Change_Following (VBA, Modules_2004_11_25_00): cl_MAX_LEVEL_OF_CONTROLLING_TREE = gci_MAX_CHARACTER_CONTROL_TREE_DEPTH (2, mstd_global_constants) + 1; a recruit whose new boss is already at the bottom level goes to that boss's superior; each follower of the recruit runs Change_Following itself, and one who does not change is set to fi_controlling_character = 0. Corrects the 2001 character.html wording "though less reliably". -->

## Condition: health, freshness, ailments and age

<!-- source: mysticora.com character.html (2001), statuses; mysproj Rules/Hero.doc (1996–2000), "Bodily Effects"; mstd_character (VBA, 2008): Suffer_Physical_Damage treats < 0 as already dead and 0 as collapsed (except illusions and undead, destroyed at <= 0), Health_Description treats <= 0 as dead, health <= 0 gives ableness 0; msim_day_begin skips healing, freshness and ailment recovery unless health > 0; msim_day_end sets health = 0 on death from old age; msim_character_combat counts <= 0 as dead; morg_player_report_generate_all (2008) and examrpts/character.pdf ("Current Health 100,00%"); has_ableness in tfix_order; mstd_character Apply_Ailment (attribute factors from tfix_ailment, e.g. a missing hand: agility 0.8, strength 0.8) -->

Health is the share of a character's life points left, and reports give it as a percentage.
At 0% a character collapses and can do nothing; combat, the group report and the daily healing update already treat 0% as dead, so a character left at exactly 0% never heals on their own unless someone revives them with first aid.
Below 0% they are dying or dead.
Wounds come mostly from fights, which [Character Combat]({{< relref "/handbook/explanation/character-combat.md" >}}) describes blow by blow.
The rules say a dead body decays until nothing is left, but the engine never did this.
<!-- source: msim_day_end Character_Checks_Passage_Of_Time (VBA, Modules_2008_01_06_00): "do body decay" is an empty comment. -->

Freshness is how rested the character is, also given as a percentage.
Hard work, fighting and spellcasting use it up, and rest restores it, usually overnight.
The more of the day a character left unused, and the higher their constitution, the more comes back.
Freshness that falls below 0% is taken from health instead, at a tenth of the amount.
The 2001 rules say freshness can never be higher than health, but the engine does not enforce this.
A character who has nothing else to do rests automatically, and the [rest]({{< relref "/handbook/reference/orders/rest.md" >}}) order adds rest on purpose.
<!-- source: msim_day_begin Regain_Freshness (VBA, Modules_2004_11_25_00; called from msim_main Beginning_of_Simulation_Day_Resets, Modules_2008_02_04_00): half from the unused time, half from constitution, capped at 1 and not at health; cd_MODIFIER_FRESHNESS_TO_HEALTH_CARRYOVER = 0.1; mstd_character cn_FRESHNESS_INTO_HEALTH_CARRYOVER_RATE = 0.1; Freshness_after_Resting. In myr_nm_2008.sqlite 16 of the 20 wounded characters are fresher than they are healthy. -->

Ailments are lasting conditions: diseases such as influenza or the plague, poisoning, madness, blindness, lost or crippled limbs, scars and pregnancy.
[Ailments]({{< relref "/handbook/reference/ailments.md" >}}) lists them all, with their effects.
Each one lowers particular attributes.
A lost hand, for example, hurts agility and strength.

Wounds, tiredness, ailments and heavy loads together set a character's ableness, a value from 0 to 1 that multiplies the success of almost everything they attempt.
A badly wounded, exhausted character can barely do anything demanding.
You can test it in a move with [has_ableness]({{< relref "/handbook/reference/orders/has-ableness.md" >}}).

Wounds heal slowly.
At the start of each day a wounded character regains up to a fortieth of their health.
That full rate needs a hospital, a whole unused day and full freshness; less free time or less freshness slows healing.
Out of hospital, healing is half as fast, and it halves again for a prisoner or slave, and again while travelling or living poorly.
So a character near death heals in about 40 days in a hospital, and in about 80 at home, as the draft rules said.
A high constitution speeds recovery, and so does the special ability of fast regeneration.
A character at 0% health or below does not heal at all.
<!-- source: msim_day_begin Regain_Health (VBA, Modules_2004_11_25_00; called every day from msim_main Beginning_of_Simulation_Day_Resets, Modules_2008_02_04_00): cd_HEALTH_REGAIN_DEFAULT = 1/40 × constitution factor × max(time left, 0.25) × max(freshness, 0.1); ×0.5 not hospitalized, ×0.5 prisoner (enslaved or imprisoned), ×0.5 moving or poor living (cd_HEALTH_REGAIN_MODIFIER_POOR_LIVING_OR_MOVING); ×5 fast regeneration, full regeneration heals at once; also scaled by temperature and hostile terrain; only if health > 0. Confirms Hero.doc's "six weeks in hospital, twice at home, twice again travelling". -->
<!-- conflict: no order keeps a character in hospital. db_hospitalized is set for a whole day only for newborns (msim_birth_and_marriage); visit_building to a building with db_hospitalization sets it just while it heals there (msim_character_actions_information Building_Apply_Healing). So in practice characters heal at the "at home" rate or slower. -->
A building that offers care, visited with [visit_building]({{< relref "/handbook/reference/orders/visit-building.md" >}}), heals a little at once.
[treat_wounds]({{< relref "/handbook/reference/orders/treat-wounds.md" >}}) uses healing skills to help; the healer needs at least level 1 in healing and medicine, where adventuring counts for a little.
<!-- source: msim_character_actions_healing Treat_Wounds (VBA, Modules_2008_01_06_00): Multiple_Eff_Skill_Level(healing-medicine, adventuring × 0.6), cn_MINIMUM_SKILL_LEVEL_NEEDED_TO_HEAL = 1; First_Aid_Kernel. -->

Age moves through five phases: very young, young, middle aged, old and very old.
A character who outlives their race's life span, unless undead, drops to 0% health, and the report says they died of old age.
<!-- source: tfix_age_phase; msim_day_end Character_Checks_Passage_Of_Time (VBA, Modules_2008_01_06_00): dd_age > tkey_race.dn_life_span sets dd_current_health = 0 and reports cl_TEXT_DIED_OF_OLD_AGE; mysproj "Simulation Day Checks End.doc", "die of old age" -->
In the restarted game, when a main character dies, their named heir becomes the new main character.
Some followers may leave over the change, and a position is out of the game only when all its characters are dead.
The legacy engine never implemented death, as its day-end slot was an empty comment, so this rule follows the 1990s draft and the German website's FAQ.
<!-- source: msim_day_end (VBA, 2008) has only an empty comment "do effects of bodily and soul death", and no code makes fi_heir take over; Hero.doc draft (heir must be a child, spouse or blood brother in the same position) and mysticora.de FAQ.txt ("Leben und Sterben in Mysticora") specify the heir rule, adopted for the restarted game (#95). -->

## Food

<!-- source: mysticora.com gamecomp.html, "Characters/Monsters"; tkey_race.dn_food_consumption_factor; tkey_mutation.db_need_no_food; mysproj "Character Functions.doc" (poor living), confirmed by msim_day_begin Regain_Health (VBA, Modules_2004_11_25_00): poor living = travelling, bonded social class, or no more edible items than a day's ration and, in a habitation, no more food and money together than that. -->

Each character eats about one food a day.
Some races eat more or less, and some undead and other mutated beings eat nothing.
A character who cannot be sure of food for the next day counts as living poorly and heals more slowly.
Travellers and bonded characters always count as living poorly.
In a habitation, money can stand in for food.
In the wild, a character can [forage]({{< relref "/handbook/reference/orders/forage.md" >}}), but a beginner can only find enough for themselves.

A character with no food at all goes hungry and loses about a thirtieth of their health and freshness each day, so they starve in about a month.
Without water in a dry land, the loss is a fifth a day.
A character with some food but not enough loses a share of that.
<!-- source: msim_day_end (VBA, 2008), character supply: health and freshness loss 1/30 a day ±20%, 1/5 in dry zones with a water shortage, scaled by the share of food missing. -->

## Standing: fame, power and divine grace

<!-- source: mysticora.com character.html (2001), "standings"; mysticora.com gamecomp.html, "Deed"; tkey_deed columns -->

Three running totals measure a character's standing in the world.
Prestige, or fame, grows with a high class level and with heroic or unusual deeds.
Power is political influence.
Together they make up authority.
Divine grace rises with deeds that please the character's god and falls with offences, and it is spent when the character prays for divine help.
Reports show divine grace, prestige and authority as numbers.

Each order's table in the order reference shows how much fame or infamy it tends to bring.
Notable deeds are recorded against the character, with a date and the prestige gained.
Some deeds are waiting in the game world as quests, and you claim the reward with [claim_reward]({{< relref "/handbook/reference/orders/claim-reward.md" >}}).
Deeds can also be the condition for a title, membership of an alliance or a mutation's next stage, and a character may earn an appellation such as "the Terrible".

## Mutations

<!-- source: mysticora.com gamecomp.html, "Mutation"; tkey_mutation; mysproj "Mutations & Races Eigenschaften.doc" -->

A mutation is any unnatural form of being: the undead, angels and demons, werebeasts, possessed and enchanted beings.
A mutation can change attributes, add special attacks, natural armour and special abilities, and remove the need for food or breath.
Every mutated being still has a natural race underneath.
Many mutations come in stages, such as lesser vampire to vampire to ancient vampire, and the next stage is reached only through the character's own deeds.

## Monsters

<!-- source: mysticora.com gamecomp.html; mysticora.com monster.html (2001) and mysticora.de monster.html (2006) -->

In game terms a monster is simply a character of a monster race, with a more passive role.
Monsters have attributes, skills and statuses like anyone else, and they also need food.
The website rated common monsters on a level from 1 to 5, from goblins at 1 to dragons and demons at 5, and warned players to study the ratings before sending characters into dungeons and lairs.
Fighting is covered in [armies and war]({{< relref "/handbook/explanation/armies-and-war.md" >}}), and spells in [magic]({{< relref "/handbook/explanation/magic.md" >}}).
