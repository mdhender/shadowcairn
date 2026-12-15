---
title: "Magic"
weight: 90
---

<!-- source: mysticora.com magic.html (2006 English, 2006 German, 2002 English); gamecomp.html ("Spell"); tfix_magic_school, tfix_magic_skill, tfix_skill, tfix_special_ability, tfix_spell_symbol_memorization_level in myr_nm_2008.sqlite -->
<!-- The new server's magic code (../game/sim/magic.go) is a short rewrite that leaves most of the rules out (https://github.com/mdhender/shadowcairn/issues/2, https://github.com/mdhender/shadowcairn/issues/5), so the engine facts here come from Channing's VBA (msim_magic_*, Modules_2004_11_25_00) and the 2008 tables. -->

This page explains how magic works in Mysticora: what the game assumes about magic, the law of balance behind every spell, and how the three schools of magic differ.
For the steps of casting, see [Cast a Spell]({{< relref "/guide/how-to/cast-a-spell.md" >}}).
For the facts about each magic skill and class, see [Skills]({{< relref "/handbook/reference/skills.md#magic" >}}) and [Character Classes]({{< relref "/handbook/reference/character-classes.md" >}}).

## Magic in the world and magic in the game

How magic really works in the game world is left to speculation, and the rules say it may differ from one scenario to the next.
The rules offer one theory from inside the world, the magon theory of Artemon of Methone.
It holds that magic is the work of a tiny particle, the magon, which is everywhere but in very different amounts from place to place and time to time.
Now and then matter and magons fall into a chain reaction that seems to break the laws of nature.
Some reactions undo themselves once they peak, and some leave permanent changes behind.
Most reactions thin out the local magons, which come back only slowly, and the strength of a reaction depends on how many magons are about.
Treat this as something a scholar in the world believes, not as a rule of the game.

The game itself uses a simpler model, called **universal magic**.
It is a black box: it only describes what goes into a spell and what comes out of it.
Each magic skill is a narrower slice of universal magic, with its own symbols, its own way of learning and its own limits.
When a character casts, the game translates the skill's symbols into universal magic terms and works out the result.

One echo of the magon theory does show in the game: places have an aura factor, higher in a magic forest and lower in a haunted forest or a gloomy wasteland.
It makes spells cast there stronger or weaker, and for some spells the aura where the target is counts too.
Buildings and dungeons have their own factor on top of the land's, and inside a town the land's effect is weaker.
The aura factor does not change how fast a caster's own aura comes back; that follows the phases of the moon.
<!-- source: tfix_terrain_type.dn_aura_factor (magic forest 1.5, alpine heights 1.1, poisonous marsh 0.8, gloomy wasteland and haunted forest 0.667, all others 1.0); mstd_game_object Local_Aligned_Aura_Of (building or dungeon factor times the location's; square root of the location's inside a habitation); msim_magic_generator_energy (spell energy uses the aura at the caster, and at the target for target-aligned spells; Aura_Regeneration follows the lunar cycle). -->

## The law of balance

Every spell is weighed on two sides.
The **effect parameters** describe what the spell is meant to do: how strong, how far, how long, and on how many targets.
The **support parameters** describe the effort the caster puts in: the caster's skill, the time spent casting, the ingredients used up, a focus item, and the aura spent.
The game turns both sides into numbers and applies one law:

> The effect of a magic spell equals the effort put into it.

So the more a spell does, the harder it is to cast.
If the effort falls short, the spell either does less than intended or works only by chance.
If the effort is more than needed, the spell either grows stronger or the extra effort is wasted.

This is why the [cast_spell]({{< relref "/handbook/reference/orders/cast-spell.md" >}}) order has so many optional parameters.
Each one is a lever on the effort side: a longer casting time, better ingredients, a focus item, or more aura.

The **effect factor** works the other way: it is the effect you want, as a multiplier on what the spell changes.
Raising intelligence by 80% is an effect factor of 1.8.
With an effect factor, the spell does exactly that much or nothing at all.
If the effort is more than enough, the spell uses less aura; if it falls short, the chance that the spell works shrinks with the shortfall.
Without an effect factor, the spell does as much as the effort allows.
<!-- source: German FAQ.txt (+80% = effect factor 1.8; "either the full factor takes effect or nothing happens"). msim_magic_generator_target Spell_into_Effect: with d_effect_relation_desired > 0 the relation is set to the desired one; a lower relation gives d_success_probability = relation / desired, a higher one scales the energy used down; without it the relation follows the energy. Cast_Spell_Kernel passes Cvt_Factor_to_Relation(d_effect_factor_to_get). -->

A target resists every spell with its full strength, whether it wants the spell or not.
Its resistance comes from its attributes, its celestial rank and its essence.
<!-- source: German FAQ.txt ("man resistiert mit voller Stärke bei jedem Spruch"). msim_magic_generator_energy Spell_Target_Resist_Calculation: Resistance_by_Attributes_Factor × celestial rank × Essence_Factor_of_GOB, with no term for the target's will. The FAQ also says friendly targets who let themselves be touched raise the effect tenfold; no such factor was found in msim_magic_generator_energy, _spell_symbol or _target. -->

Each symbol also has a **catalytic factor**, which makes a spell worth more than its complexity alone.
A formula uses the geometric mean of its symbols' catalytic factors.
<!-- source: German FAQ.txt (a level 1 spell with catalytic factor 2 is as good as a level 2 spell with factor 1); Symbol_List_Catalytic_Factor (geometric mean of tkey_spell_symbol.dn_catalytic_factor), multiplied into the energy in Spellcast_Energy_Calculation. -->

**Aura** is the caster's spiritual strength, and casting uses it up.
A caster can choose to spend more than they have and go below 0% aura, down to -100%.
The design notes call aura the health of the soul and say that doing this seriously harms the caster's health, but the engine does no such harm.
What does hurt a caster is a badly failed casting, which costs health as well as freshness.
<!-- source: msim_magic_generator_energy Spellcast_Energy_Calculation (VBA, Modules_2004_11_25_00): b_cast_below_aura_zero adds 1 to the aura available ("can use an additional 100% if going below 0% (up to -100%)"); msim_magic_generator_spell_symbol Subtract_Aura_and_Freshness writes the new aura with no health effect; health loss comes only from Cast_Skill_Check (bad, very bad and critical failures), divided by life and magic resistance. -->
<!-- conflict: Magic_Magic_Generator_Functions (design note, 2001): "Casting aura below 0% causes serious damage to one's health". Not implemented; the handbook follows the engine. -->

The design notes also describe the casting time as a spell's **maturity**, and mark this as something to tell players.
A spell cast for less time than its effect lasts is immature and weaker.
One cast for exactly as long as its effect lasts is mature.
One cast for longer than its effect lasts is overripe, which strengthens it.
That is why a lasting effect costs far more than a short one: the notes give as a rule of thumb that a permanent effect costs a month's worth of aura, where the same spell lasting one day costs three days' worth.
<!-- source: Magic_Magic_Generator_Functions (design note, 2001), section "Maturity", marked "IMPORTANT (publish as part of rules on magic!)". Confirmed by msim_magic_generator_energy (VBA, Modules_2004_11_25_00): Spellcast_Energy_Calculation multiplies the energy by Spell_Duration_Factor(casting time) ÷ Spell_Duration_Factor(effect duration); Spell_Duration_Factor is 0.1 for one work day and 1 for a permanent effect, so a permanent effect costs ten times a one-day effect, the same ratio as "a month's aura against three days'". -->

## Spell symbols and formulas

A spell is built from **spell symbols**, much as a word is built from syllables.
Each magic skill has its own set of symbols, unrelated to any other skill's.
A **formula** is a sequence of symbols from one skill, and it is what the caster writes in the order.
Every symbol also works on its own; in the 2008 game data most symbols carry a whole effect, such as finding food or curing light wounds.
<!-- source: tkey_spell_symbol descriptions in myr_nm_2008.sqlite (e.g. musicmaking symbols "Find Food", "Cure Light Wounds"). Symbol magic names deliberately not listed. -->

Using a symbol can mean speaking a word, making a gesture or using up an ingredient.
Only the ingredients matter to the player, because the caster must carry them.

Each symbol names its ingredient, if it has one: a particular item, or any item of a given essence, such as light, earth or metal.
A symbol either needs its ingredient, and the spell fails without it, or takes it optionally to strengthen the spell.
A named item counts three times as much as an item of the right essence.
How much an ingredient or a focus item helps also depends on how its essence matches the spell's own: the same essence counts in full, a related one about half, and an opposed one counts against the spell.
<!-- source: German FAQ.txt (components are a given item or any item of a 'spell flavor'; opposed components make casting harder). msim_magic_generator_energy Spell_Ingredients_Factor (required items and flavors first, failing with cl_TEXT_CAST_SPELL_NO_INGREDIENT; optional ones only if offered; cd_SPELL_ENERGY_NAMED_INGREDIENT_FACTOR = 3), Item_Flavor_Compatibility_Factor and Flavor_Comparison_Factor (identical 1, related 0.56, second-degree related 0.32, same category 0.18, unrelated 0.1, opposite -0.1, "creates negative energy"), Item_Focus_Factor. Essences: tfix_spell_flavor. -->

Within a formula, each symbol sets one or more parts of the spell, such as its range, casting time, effect duration or kind of effect.
How symbols that set the same part are combined differs from school to school:

- In scholasticism each part has a fixed place in the formula, and the symbol in that place sets it, so the order of the symbols matters.
- In intuitionism the symbols share each part, by average or by majority, weighted in a way that differs from caster to caster.
- In divination the rules say a dominant symbol decides each part, and otherwise the leftmost one.
  The engine always takes the first symbol of the formula.

So the same formula, in the same order, always sets the same parts, though its strength varies a little from cast to cast.
All symbols of a formula must belong to one skill: a symbol of another skill is reported as unknown, and the spell is not cast.
The paths that some descriptions mention, such as a "path of death", are background only and have no effect in the game.
<!-- source: German FAQ.txt (order matters; per-school combination; symbols of different skills can't be mixed; paths are only background text). Parse_Spell_String rejects a symbol whose fi_skill differs from the first symbol's like an unknown symbol; tkey_spell_symbol has no path column. -->

<!-- source: Magic_Magic_Spell_Symbol_Mechanics (design note, 2002): in scholasticism each part of the spell is a fixed "slot" and the order of symbols matters; in divination one dominant symbol usually decides each part; in intuitionism symbols cooperate and their order only shifts a random strength factor that differs for each caster. tfix_spell_symbol_priority (weak, cooperative, dominant) supports this. The VBA implements it: msim_magic_generator_spell_symbol (Modules_2004_11_25_00) Symbol_Slot_Scholasticism takes the symbol at the slot's position (the last symbol if the formula is shorter), Symbol_Slot_Intuitionism with Majority_Symbol_Data and Average_Symbol_Data uses Intuitionism_Symbol_Priority per caster. Symbol_Slot_Divination never updates i_priority_used, so it always returns the first symbol of the formula for every slot. The German FAQ described it to players. -->

A character does not need to know a formula, only its symbols.
If a player hears of a new combination and the character knows every symbol in it, the character can try it.
The rules promised some standard formulas, the ones most people in the world have heard of, but they are no use to a character without the skill.

There are **no illegal combinations**.
Any mix of a skill's symbols, cast on a suitable target, does something, though the effect may be too small to notice.
This is what magical research means for a player: finding the combinations that work best.
It is the player's knowledge that grows here, and the character only needs the symbols.

{{< callout type="info" >}}
The website rules write formulas with dashes, such as `zal-gog-nixfor`.
The game only accepts plus signs between symbols, as shown in [Cast a Spell]({{< relref "/guide/how-to/cast-a-spell.md" >}}).
{{< /callout >}}
<!-- conflict: magic.html (2002-2006) says symbols are separated by dashes. The engine accepted -, ., ,, / and \ as well as + until 2002, but from 2003 on only + (msim_magic_generator_spell_symbol, cs_SPELL_SYMBOL_DIVIDER1 = "+", the others commented out as "not used anymore"). The handbook follows the engine. -->

## How many symbols a character can hold

The rules describe a limit on how many symbols a character can memorize, but the engine never enforced it.
What follows is the design.

A character can memorize only a limited number of symbols for each magic skill, and the limit grows with the square of the skill level.
The website gives twice the skill level squared, doubled for the intuitive school.
The 2008 game data has a factor for each school instead: 4 for intuitive magic, 2 for scholasticism and 3 for divination.
At skill level 3 that is 36, 18 and 27 symbols.
A character with several magic skills keeps a separate set of symbols, with a separate limit, for each skill.
<!-- source: magic.html 4.1 "2 * (skill level^2); double this amount for skills of the intuitionistic school"; tfix_magic_school.dn_memorization_factor 4.0 / 2.0 / 3.0. -->
<!-- conflict: the website does not give a limit for divination; the 2008 factor of 3 does. Assumed the factor replaces the 2 in the website's formula, which matches the website for the other two schools. -->

Memorization is not all or nothing.
The game knows five levels: unknown, vague feeling, slight insight, nearly memorized and perfectly memorized.
Some schools let a caster use a symbol they know only vaguely, which takes less room in memory but makes a miscast more likely.
<!-- source: tfix_spell_symbol_memorization_level (0, 0.25, 0.5, 0.75, 1.0); tfix_magic_school.dn_minimum_cast_memorization; miscast risk from mysproj/Rules/Magic.doc (draft, 2000), "Levels of Memorization". The website does not mention these levels. -->
In the engine a character simply knows a symbol or doesn't, and can cast with every symbol they know.
<!-- source: no VBA snapshot computes trel_character_x_spell_symbol.dn_memory_cost (all 0 in the data) or reads tfix_magic_school.dn_memorization_factor; msim_magic_generator_spell_symbol only checks that a symbol is known and not db_momentarily_forgotten; the setup system sold symbols without a limit (class.myrCharacter.php). -->

## The three schools

A school of magic is a group of magical classes that share a talent, a way of learning, and a way of using symbols.

| School | Classes on the website | Magic skills in the 2008 data |
|---|---|---|
| intuitionism | bard, seer, sorceror | musicmaking, clairvoyance, sorcery |
| scholasticism | alchemist, astrologer, conjurer, illusionist, magesmith, scholastic mage | alchemy, astrology, conjuring, illusionism, runecraft, chronomancy |
| divination | druid, necromancer, white mage, witch | animism, necromancy, white magic, witchcraft |

<!-- source: magic.html section 3; tfix_magic_skill.fi_magic_school joined to tfix_skill; basic skills per class from the generated character-classes and skills pages. -->
<!-- conflict: the website table and tfix_magic_skill agree for every class it lists (runecraft is the basic skill of magesmith and scholastic mage). The data adds chronomancy (basic skill of the mystic class, which the website does not list) to scholasticism. It also puts legerdemain in scholasticism, while the website says legerdemain is not magic; see the legerdemain section. Ritualism is a magic skill in tfix_skill but has no school in tfix_magic_skill. -->
<!-- conflict: mysproj/Rules/Magic.doc (2000 draft) has six schools (divination for gods only, intuitionism, legerdemain, scholasticism, spiritualism, black magic), and Magic_Magic_Skill_Relations puts some skills in other schools. Both are older than the website and the 2008 data, which agree on three schools. -->

"Divination" here means divine magic, magic drawn from faith, and not fortune-telling; the German rules call it *göttliche Magie*.
Seeing the future is clairvoyance, which belongs to the intuitive school.

Which attribute measures talent differs from skill to skill even within a school, so check the [Skills]({{< relref "/handbook/reference/skills.md#magic" >}}) page for the skill you want.
<!-- conflict: the website says intuitionism's talent attribute is "often supernaturalism" and scholasticism's is intelligence. In tfix_skill, clairvoyance is supernaturalism-led but musicmaking is agility-led and sorcery willpower-led; alchemy and astrology are intelligence-led but conjuring is charisma-led, illusionism consistency-led and runecraft supernaturalism-led. Pointed readers to the skills page instead of repeating either. -->

### Intuitionism

Intuitive casters work from inspiration rather than study.
Three of their skills need a **gift**, a natural talent that a character is born with and can never acquire later:

| Gift | Allows | How common |
|---|---|---|
| second sight | clairvoyance (seer) | rare |
| golden tune | magic through musicmaking (bard) | uncommon |
| hypnotic voice | sorcery (sorceror) | very rare |

A character who takes one of these skills at setup gets the gift with it.
Anyone can learn musicmaking, but only a character with the golden tune can work magic with it.
<!-- source: magic.html 3.1; tfix_skill.fi_special_ability_needed (clairvoyance 1, musicmaking 2, sorcery 3) and db_special_ability_only_for_spellcasting (musicmaking only); tfix_special_ability names. The 2000 draft gives 1%, 10% and 0.1%; the website gives only words, so the page does too. -->

An intuitive caster gains a symbol easily, after a night's sleep say, but only if the player already knows which symbol they want.
That stands for inspiration from a dream or a tale: the caster needs an idea to work from.
Learning from another caster is more reliable.
Nothing in this school is written down, so these casters can neither learn nor cast from a book, and they cannot do research.
They have the most room in memory, because they do not need to remember every detail, and they may cast a symbol they know only as a vague feeling.
The design also lets them forget a symbol they no longer want, but the engine never does this.
<!-- source: magic.html 3.1; tfix_magic_school row 1: db_idea_inspiration 1, db_spell_writing_system 0, db_research 0, db_forget_spells 1, dn_minimum_cast_memorization 0.25. -->

### Scholasticism

Scholastic magic is close to a science, built on reasoning and system, and its knowledge is passed on in writing.
A scholastic caster needs the literacy skill, which setup adds automatically.
<!-- conflict: tfix_skill marks literacy as needed for alchemy, astrology, conjuring, illusionism and runecraft, but not for chronomancy, which the website does not mention. -->

These casters learn from books and scrolls as well as from a teacher.
The rules let them cast a symbol they have not mastered by reading it from a book or scroll they carry, where written symbols take no room in memory.
The engine never did this: a caster can use only symbols they know, with or without a book.
<!-- source: msim_magic_generator_spell_symbol Know_Spell_Symbols (VBA, Modules_2004_11_25_00) accepts a symbol only from trel_character_x_spell_symbol; no VBA snapshot reads tfix_magic_school.db_cast_written_spells or trel_item_x_spell_symbol. -->
Without the book, the rules say, they cast only what they have memorized perfectly, and perfect memorization is hard work.
Because every detail must be right, their casting takes more effort.
They are the only school that can research new formulas, which is slow and difficult.
They can write down any symbol they have memorized perfectly, at no cost to themselves.
Of the three schools, only scholasticism lets casters of different skills join in a ritual.
<!-- source: magic.html 3.2; tfix_magic_school row 2: db_cast_written_spells 1, dn_minimum_cast_memorization 1.0, db_research 1, db_spell_writing_system 1, db_interskill_rituals 1. -->
<!-- conflict: the website says a scholastic caster may forget any formula to make room; tfix_magic_school.db_forget_spells is 0 for scholasticism (1 only for intuitive magic). Left forgetting out of this section. -->

### Divination

Divine casters draw their power from faith or ideology, and the school is no place for the cynical.
On one side stand the black arts of necromancy and witchcraft, where the most vile practitioners do best.
On the other stand white magic and the druids' animism, which only the pure of heart or those who feel for nature can master.
The game data matches this: white magic is led by morality, while necromancy and witchcraft work against it.
<!-- source: magic.html 3.3; tfix_skill.dn_morality_factor_exponent (white magic +1.0, necromancy -1.0, witchcraft -1.0). -->

Divine casters learn mostly through inspiration, by meditating and reaching out to the great spirits and masters of their art.
Their teaching keeps to tradition and frowns on experiment.
They may cast a symbol they know only as a vague feeling.
Their art has a written form, but they cannot cast from writing.
<!-- source: magic.html 3.3; tfix_magic_school row 3: db_divine_inspiration 1, dn_minimum_cast_memorization 0.25, db_spell_writing_system 1, db_cast_written_spells 0, db_research 0, db_forget_spells 0. The website says nothing about writing or forgetting for this school. -->

Across all three schools, none of these ways of learning was built.
No order or daily process lets a character learn, research, write down or forget a symbol, so the symbols a character starts with are all they ever have: those bought at setup, at 1 to 3 setup points each.
<!-- source: the 2008 order list has no order to learn, memorize, forget, write down or research spell symbols, and no ritual order; teach takes only skills and languages. No VBA snapshot reads the tfix_magic_school learning flags (db_research, db_divine_inspiration, db_idea_inspiration, dn_spell_learn_days, db_spell_writing_system); Cast_Ritual exists but has no caller. Setup: tkey_stp_conf_spell_symbol, 33 symbols at 1 to 3 points. -->

**Rituals**, in which several casters join their strength and sacrifice items, need the ritualism skill.
They were never playable: no order starts one, and the engine never counts ritual items or sacrifices.

The game data also lists situations in which a character would cast a chosen spell without being told, such as healing light wounds, unlocking a door or facing a powerful enemy.
No order sets these spells, and the engine never casts them.
<!-- source: German FAQ.txt (rituals add casters' energies and allow unlimited sacrifices; "Zauberereignisse"). Cast_Ritual has no caller; Spellcast_Energy_Calculation: "## TO DO: ritual items/sacrifices". tfix_magic_use_event (17 situations), trel_character_x_magic_use_event (0 rows); only msim_dungeon_adventure Do_Some_Magic reads them, and its casting is a placeholder. -->

## Legerdemain is not magic

Tricksters use legerdemain, which only looks like magic.
It does not touch the magical forces at all: it is sleight of hand and trickery that fool the audience.
<!-- source: magic.html section 3; tfix_skill legerdemain (agility and quickness, no supernaturalism); tfix_character_class trickster ("lay mages, not able to perform true magic"). -->
<!-- conflict: tfix_magic_skill lists legerdemain under scholasticism, with almost all of its power from "trickery" (0.9), and tfix_spell_effect_type has a "deception by legerdemain" type. So the engine may run legerdemain through the spell machinery. The page follows the website, which is what players were told. -->

## Spells and miracles

Spells exist because the people of the world have studied magic until it gives predictable results.
That is also why new spells can still be found during the game: the known spells use only a small part of what is possible.
Asking a god for a favor, called invoking a miracle, is far less predictable and has no such system.
Miracles belong to the praying skill, not to the schools of magic.
<!-- source: gamecomp.html, "Spell"; tfix_skill praying ("how to pray properly so as to invoke divine miracles"). -->
Miracles were never built: no order invokes one, and the engine's miracle routine is empty.
<!-- source: mstd_faith Apply_Miracle (VBA, 2004) has an empty body that returns success; the 2008 order list has no order for miracles. -->

## Magic items

Some items hold magic of their own.
A character can release it with the [cast_item_spell]({{< relref "/handbook/reference/orders/cast-item-spell.md" >}}) order, usually only with the right skill.
Alchemists and magesmiths can make such items.
<!-- source: gamecomp.html "Item/Good" ("a unique magic artifact"); cast_item_spell in tfix_order; tfix_skill alchemy description; tfix_character_class magesmith description. -->
