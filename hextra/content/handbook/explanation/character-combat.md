---
title: "Character Combat"
weight: 40
---

<!--
source: msim_character_combat (VBA, Modules_2004_11_25_00, 7,886 lines; written by Alexis 1999-2000); msim_combat (VBA, Modules_2004_11_25_00): Combat_Main, Choose_Combat_Algorithm, Attack, Attack_Loyalty_Check, Tactical_Prelude, Tactical_Fight_Volition, Combat_Main_Character_Combat.
Helpers: mstd_character (VBA, Modules_2008_01_06_00): Calc_Combat_Ability, Suffer_Physical_Damage, Get_Skill_Experience_by_Doing, Attribute_Effect_Factor, Opposed_Skill_Test_Prob, Unopposed_Skill_Test_Prob, Personal_Luck, Random_Variation.
Order dispatch: morg_player_order_code (VBA, Modules_2008_02_04_00).
Background only: "Character Combat.doc" (24 Jun 1998), "Charakterkampf.doc" and "Character Armor Name Meanings.doc" in channing/mysproj/Program & Game Mechanics/Character Combat/.
Tables: tfix_character_tactic, trel_character_tactic_inside_group, tfix_weapon_type, tfix_armor_type, tfix_physical_attack, tfix_body_zone, trel_critical_hit_by_physical_attack in myr_nm_2008.sqlite.
-->

When a few characters fight each other, the game plays out the fight blow by blow, in rounds of three seconds.
This page explains how such a fight starts, how it runs and how it ends.
Large fights between armies are resolved differently; see [armies and war]({{< relref "/handbook/explanation/armies-and-war.md" >}}).
The weapon, armor and body zone tables are in [weapons and armor]({{< relref "/handbook/reference/weapons-and-armor.md" >}}).

The whole fight is simulated by the program.
The player's part is to choose the fighters, their equipment and their tactics beforehand.
The report then tells the fight as a story.

{{< callout type="info" >}}
This page follows Channing's 2004 code closely, because the new simulation is to be built from it.
Formulas are given where the code has them.
Places where the code looks wrong are listed under [quirks in the code](#quirks-in-the-code).
{{< /callout >}}

## How a fight starts

### Orders and events that lead to a fight

<!-- source: callers of Combat_Main in msim_combat, msim_character_actions_criminal, msim_character_actions_diplomatic, msim_character_actions_information, msim_dungeon_adventure (all Modules_2004_11_25_00) and msim_enter_habitation (Modules_2008_01_12_00) -->

A fight can start in these ways:

| Cause | When it comes to blows |
| --- | --- |
| [attack]({{< relref "/handbook/reference/orders/attack.md" >}}) | Always, unless the attackers lose heart or the defenders escape first. |
| [assassinate]({{< relref "/handbook/reference/orders/assassinate.md" >}}) | The attempt fails, the order is urgent and the assassin is already inside; the fight starts at 4 m. |
| [kidnap]({{< relref "/handbook/reference/orders/kidnap.md" >}}) | The kidnap fails and the victim is not frightened enough to give in, so the victim attacks. |
| [capture]({{< relref "/handbook/reference/orders/capture.md" >}}) | The capture fails and the victim cannot run away; the fight starts at 0 m and the captors take prisoners if they win. |
| [rescue]({{< relref "/handbook/reference/orders/rescue.md" >}}) | Handled like kidnap and capture. |
| [arrest]({{< relref "/handbook/reference/orders/arrest.md" >}}) | The target is maniacal or fearless, or fails both to run away and to bribe the arresters. |
| Guards catching a criminal | Guards who spot a villain fight them. |
| [threaten]({{< relref "/handbook/reference/orders/threaten.md" >}}) | The threat fails and the target is irate; the fight starts at 1 m. |
| Other social actions | A failed social action can enrage the target, who attacks unless calm enough. |
| [visit taverns]({{< relref "/handbook/reference/orders/visit-taverns.md" >}}) | The character meets a blood enemy in the tavern. |
| [explore dungeon]({{< relref "/handbook/reference/orders/explore-dungeon.md" >}}) | The party meets monsters, or a blood enemy, in the dungeon. |
| [enter habitation]({{< relref "/handbook/reference/orders/enter-habitation.md" >}}) and leaving one | The guards stop the group. |

Whatever the cause, every fight goes through the same steps.

```mermaid
flowchart TD
    A[Order or event] --> B{How many fighters?}
    B -- many --> W[Battle: see armies and war]
    B -- few --> C[Will the attackers fight?]
    C -- no one attacks --> X[No fight]
    C -- yes --> D[Approach: spotting, morale, escape]
    D --> E{Do both sides want to fight?}
    E -- no --> X
    E -- heralds agree --> X
    E -- yes --> F[Prepare: equipment, weapons, positions]
    F --> G[3-second rounds]
    G --> H{Has a side given up?}
    H -- no --> G
    H -- yes --> I[Prisoners, loot, experience, report]
```

### Character fight or battle

<!-- source: msim_combat Choose_Combat_Algorithm -->

The game first counts the fighters on each side.
It holds a battle when one side has at least 20 to 30 fighters and the other at least 5 to 10.
The exact limits are chosen at random each time.
Otherwise the fight is a character fight, as described on this page.

A small group cannot attack a whole habitation; the order fails.
It can attack a building.
Then the building's guards defend it, together with visitors of the same position or a friendly military alliance.
The defenders get a bonus for the building's fortifications, which is smaller against attackers who can fly.

### The attack order

<!-- source: msim_combat Attack (2004); morg_player_order_code myr_ATtacK (2008) -->

The executor of [attack]({{< relref "/handbook/reference/orders/attack.md" >}}) is a character or a group.
The target can be a character, a group, a building or a habitation.

If the executor is a group, its group strategy for that number of enemies applies; see [standing orders]({{< relref "/handbook/explanation/armies-and-war.md#standing-orders-strategy-tactic-and-feint" >}}).
The number of enemies the group judges by is the true number, varied at random by up to about 20% twice.
With the flee strategy there is no fight.
With the ambush strategy the attackers must first catch the defenders, or there is no fight.

The attackers get up to an hour to prepare, at most a quarter of the time left in the day.
The defenders get ten minutes.
The fight starts at a distance of 100 m, and the defenders are taken by surprise.
Each side gets its own report.

### Will the attackers fight?

<!-- source: msim_combat Attack_Loyalty_Check -->

An attack is an illegal act, so the attackers' [loyalty]({{< relref "/handbook/explanation/characters.md#loyalty-and-control" >}}) is tested first.
The more dangerous the defenders look compared with the attackers, the harder the test.
The more the attackers dislike their victim, the easier.

The leader is tested first.
If the leader refuses, nobody attacks.
Then the group's morale is tested against the danger; if it fails, nobody attacks.
Then each other attacker is tested.
Those who refuse drop out, and the rest think again until nobody else drops out.

### The approach

<!-- source: msim_combat Tactical_Prelude, Speed_Decides_Escape, Describe_Situation -->

The two sides close in from the starting distance.
A side that has been surprised looks for the other at each step: from 500 m to 30 m, then 5 m, 2 m and 1 m.
Its searching skill is tested against how well the other side is hidden.
The test gets easier as the distance shrinks compared with how far the searchers can see.
An ambush prepared for more than ten hours is better hidden.

At each step either side may lose heart and break off.
The test uses the side's morale, against how much stronger the enemy looks than itself.

A side that does not want to fight can also try to outrun the other.
It escapes if its slowest member is at least as fast as the other side's fastest.
TODO: in the 2004 code the defenders can never escape this way; see [quirks in the code](#quirks-in-the-code).

### Talking instead of fighting

<!-- source: msim_combat Tactical_Fight_Volition, Get_Herald -->

There is no fight if both sides break off, or one breaks off while the other is still unaware of it.

If both sides have a herald, the heralds may settle the matter without a fight.
A herald is a character of the herald class; the one best at negotiation speaks for the side.
Each herald works out what a fair settlement would be.
A side wins the settlement if it is clearly stronger: more than about twice as strong, with a random variation.
Otherwise it is a draw.

Each herald's skill is negotiation, helped a little by persuasion.
It is tested against how urgently the other side wants to fight.
Urgency rises with an urgent order, with dislike of the enemy and with high morale, and falls for a side that would lose the settlement.
If both heralds pass, there is no fight, and the settlement decides whether the order succeeds.

## Before the first blow

### Equipment

<!-- source: msim_character_combat Combatant_List_Init_Main, Init_Equipment, Combatant_Get_Weapon_Ready -->

Every character has two sets of equipment: travel equipment and combat equipment, set with [equip]({{< relref "/handbook/reference/orders/equip.md" >}}).
A side that has more than about 30 minutes to prepare puts on its combat equipment, its "battle dress".
Otherwise it fights in its travel equipment.

The equipment slots are a ranged weapon, a clinch weapon, a melee weapon, a secondary melee weapon and a mount.
A fighter readies a weapon to suit the distance to the enemy:

- the ranged weapon, if the fighter only makes ranged attacks or the enemy is more than 75 m away;
- the clinch weapon, if the enemy is closer than 1 m;
- otherwise the melee weapon, then the secondary melee weapon, then the clinch weapon, up to two weapons;
- bare hands if nothing else is usable, or claws for monsters.

Readying a weapon takes 3 seconds.
A weapon must suit the character's size, and a character cannot hold more weapons than they have hands.
A mounted fighter with no weapon that can be used from a mount gets off the mount.
A fighter who has lost a weapon can pick up a suitable one lying nearby on the field.

### Positions

<!-- source: msim_character_combat Init_Positions -->

Each side lines up in rows across the open space.
The best melee fighters stand in front.
Fighters who only shoot stand behind them, and fighters who do not fight at all stand at the back.
Rows are about 1.8 m apart, plus the depth of the row.

### Archers loose first

<!-- source: msim_character_combat Init_Equipment -->

A fighter who only makes ranged attacks uses the time before the fight to take aim.
Each minute of preparation is worth one shot's preparation, at the weapon's rate of fire.

## Rounds

<!-- source: msim_character_combat Character_Combat_Kernel, gcn_SECONDS_PER_COMBAT_ROUND = 3 -->

A fight runs in rounds of 3 seconds.
In each round the game:

{{% steps %}}

### Prepares every fighter

Bleeding and poison take their toll.
Fighters who are out of the fight, or still busy with something that takes longer than a round, are skipped.
Each fighter picks an enemy and decides whether to attack this round.
A fighter who is knocked over, ensnared or stunned cannot attack.

### Lets everyone act

Fighters who have picked an enemy act first, then the rest.
Fighters attack, shoot, move, flee or tend the wounded, according to their tactic.

### Lets fighters recover

A fighter who did nothing this round rests and gets back some freshness.
Stun wears off.
A fighter who did nothing last round gets free of one handicap: first being ensnared, then being knocked over, then being disarmed.

### Checks who can still fight

The game checks each fighter, then each side's morale.
The fight ends when a side gives up.

{{% /steps %}}

The report says the fight was short if it lasted 5 rounds or fewer, long if it lasted 20 or more, and otherwise that it took some time.
The time spent fighting is taken from the day.

### Deciding to attack

<!-- source: msim_character_combat Combatant_Determine_Attack, Combatant_Prepare_Round -->

Each round a fighter decides whether to attack.
The game weighs the fighter's skill and health against the enemy's, like a small two-player game, and picks the best mix of attacking and holding back.
The chance of attacking then rises when:

- the enemy is at the weapon's best distance;
- the fighter attacked last round, or broke off an attack;
- the fighter's tactic is charge into melee;
- the fighter is brave.

It falls when the fighter is prudent.
A rational fighter is more predictable.

### Initiative and timing

<!-- source: msim_character_combat Combatant_Calculate_Values, Combatant_Simulate_Attack, Combatant_Defending_Capability -->

Within a round, things happen in order of time.
Each attack has two parts: the time to get ready, and the time to swing.
Both are shorter for a quick, intelligent and skilled fighter with a fast weapon.
A swing also takes longer when the fighter is weighed down, hindered by armor, or using a weapon heavy for their strength.

When two fighters face each other, initiative decides who goes first.

```text
initiative = 0.5 × quickness × ableness × hindrance × encumbrance + combat skill
```

Ableness falls as the fighter tires and is hurt.
Initiative is rolled against the enemy's, so the higher value usually, but not always, wins.

A fighter cannot defend well while swinging.
Their defense falls to nothing over the course of their own swing, and recovers over the next swing time.
So an attack that lands while the enemy is mid-swing is more likely to hit.

## Skill in combat

### Combat ability

<!-- source: mstd_character Calc_Combat_Ability (2008); msim_character_combat Combatant_Combine_Combat_Skills -->

A fighter's combat ability is personal combat combined with the skill for the weapon used.

- With a weapon it is half personal combat and half the weapon skill.
- Without a weapon it is personal combat alone.

Some races fight better than their skill, and use their race's minimum instead of personal combat when it is higher.
A fighter with two weapons uses 80% of the main weapon's ability and 20% of the second's.

<!-- checked: characters.md, from the website, says personal combat 2 with axes 2 fights with an axe as well as personal combat 4 with no weapon skill. Calc_Combat_Ability agrees: 0.5 × 2 + 0.5 × 2 = 2 and 0.5 × 4 + 0.5 × 0 = 2. -->

Then the ability is reduced for:

| Condition | Effect |
| --- | --- |
| darkness: the fighter cannot see as far as the weapon reaches | halved |
| tiredness and wounds | times freshness to the power 0.75 and health to the power 0.5 |
| stunned | reduced, the more the longer the stun |
| knocked over | times 0.2 |
| ensnared | times 0.2 |
| weighed down or hindered by armor | times encumbrance and hindrance |
| a weapon too heavy for the fighter's strength | reduced |
| a worn weapon | times the square root of its condition |

### Attack and defense values

<!-- source: msim_character_combat Combatant_Calculate_Values, Combat_Modify_Skill_By_POD_Bonus -->

From the combat ability the game works out an attack value and a defense value.

- The attack value falls off when the enemy is beyond the weapon's best distance, and is 0 beyond its reach.
- A weapon reaches half a step plus its own length; its best distance is 90% of that.
- A mounted fighter attacks at 1.5 times, more with good mounted combat skill, but only with a weapon usable from a mount.
- A flyer fighting someone on the ground attacks at 1.5 times.
- The defense value is multiplied by the weapons' parry, and by 1.5 for a mounted fighter.
- Some pairs of fighting styles give one side a bonus; see [weapon pairs]({{< relref "/handbook/reference/weapons-and-armor.md#weapon-pairs-pod-categories" >}}).

## Hitting

<!-- source: msim_character_combat Combatant_Try_To_Hit, Combatant_Do_The_Attack; mstd_character Opposed_Skill_Test_Prob, Multiple_Successes -->

When a fighter attacks, the attack value is tested against the enemy's defense value.
The defense is reduced if the enemy is in the middle of a swing, and raised by fortifications for defenders of a building.
The test is an [opposed test]({{< relref "/handbook/explanation/characters.md#skills" >}}): even values give a 50% chance, and a lead of one level gives about 90%.

The test is then repeated up to three times, and luck helps.
The result is counted in successes or failures in a row:

| Result | What happens |
| --- | --- |
| three successes | a real hit: damage to a body zone |
| one or two successes | a glancing blow: the enemy only loses some freshness |
| one or two failures | a miss; against a rider, the mount may be hit instead |
| three failures | a fumble |

A fumble can do one of these, tried in order:

1. A weapon that can break loses condition, and may break.
   A broken weapon is lost and the fighter is disarmed.
2. Otherwise a clumsy fighter may drop the weapon; long weapons are dropped more easily.
3. Otherwise the fighter may leave their defense open.
4. Otherwise nothing happens, though the report may make fun of it.

Each attack is made with the main weapon, then the second weapon, then any natural attacks such as claws or bites.
Attacking tires both fighters a little: more for the weak-bodied and the unskilled.

A rider's mount may attack instead of the rider when the enemy is within 1.3 m and is knocked over or being charged.

## Damage, armor and wounds

### Damage

<!-- source: mstd_character Suffer_Physical_Damage, Strength_Factor_to_Damage; msim_character_combat Combatant_Suffer_Damage -->

A weapon does its base damage, taken from its [weapon type]({{< relref "/handbook/reference/weapons-and-armor.md#weapon-types" >}}).
A strong fighter does more, up to a limit set by the kind of attack.
Each level of the attacker's skill above 3 adds 20%, and each level below takes 20% away.
Without a weapon, a fighter does their race's natural damage.

The blow lands on a body zone chosen at random, the larger zones more often.
A mounted attacker cannot reach the legs and feet of someone on foot.

### Armor

<!-- source: mstd_character Suffer_Physical_Damage, Armor_Value_Resist; trel_armor_defense_vs_physical_attack -->

Armor on the zone stops damage.
Each piece stops its [defense value]({{< relref "/handbook/reference/weapons-and-armor.md#armor-types" >}}) against that kind of attack, reduced if the piece is worn.
Natural armor, such as scales or thick skin, adds to it.
Damage up to the armor's total is stopped; only the rest gets through.
A hard blow wears the armor down, by up to half its condition.

### Health loss

The damage that gets through costs health:

```text
health loss = damage ÷ (life × √(constitution ÷ 3))
```

Some creatures take more damage from certain attacks or weapon materials.
A loss of half a percent or less is ignored.

### Critical hits

<!-- source: mstd_character Suffer_Physical_Damage; trel_critical_hit_by_physical_attack (101 rows) -->

A hit is critical by luck, with the [chance for its kind of attack]({{< relref "/handbook/reference/weapons-and-armor.md#physical-attacks" >}}).
It is always critical if it costs at least 80% of the zone's health loss mark.
A critical hit picks one effect from a table for that kind of attack and zone.
Effects include extra damage, loss of freshness, bleeding, poison, stunning, an ailment, being ensnared, being knocked over and being disarmed.

Even an ordinary hit can knock the victim over or ensnare them, depending on the kind of attack.
A fighter who is knocked over may also drop their weapon, more likely if clumsy.

### What the report says about a hit

<!-- source: msim_character_combat Combatant_Suffer_Damage -->

The report describes a hit by its force, from gentle through light, heavy, severe and extremely violent to incredibly forceful.
It says when a fighter collapses, and when they are obviously dead.

### Mounts and falls

<!-- source: msim_character_combat Combatant_Mount_Suffer_Damage, Combatant_Fall -->

A mount that is hit takes a third of the damage, with a lot of random variation.
A mount that is almost dead breaks down, and the rider falls 1.5 m.
A flyer who can no longer fight falls: 5 m if flying low, 20 m if high.
Falling damage grows faster than the height, and lands mostly on the legs and lower body.

## Ranged attacks

<!-- source: msim_character_combat Combatant_Simulate_Ranged_Attacks, Combat_Ranged_Attack_Prob -->

A shooter prepares each shot over several rounds, at the weapon's rate of fire.
Some weapons fire faster in skilled hands.
When the shot is ready:

- a target out of range makes the shooter move closer;
- a shooter who has waited long may lose concentration, unless strong-willed.

The chance of hitting is higher:

- for a bigger target, and one with less cover;
- at short range: for thrown weapons the chance falls very fast with distance, unless the thrower is good at throwing;
- the longer the shooter has aimed;
- for a slow target;
- for a skilled shooter and a weapon and missiles in good condition.

A prudent shooter with a poor chance holds the shot and moves instead.
A fighter who cowers gets cover from the terrain.
Spent missiles fall on the field.

## Tactics

<!-- source: tfix_character_tactic; msim_character_combat Combatant_Get_Tactic and the tactic branches of Character_Combat_Kernel -->

Each fighter follows a tactic, set with [set tactic]({{< relref "/handbook/reference/orders/set-tactic.md" >}}).
These are the tactics and what the 2004 code does with them:

| Tactic | Constant | What the fighter does |
| --- | --- | --- |
| no tactic | `$NO_TACTIC` | Nothing is set; the fighter uses the next tactic in line. |
| attack own side | `$ATTACK_OWN_SIDE` | Fights in melee. TODO: the code never turns the fighter against their own side. |
| carefully engage | `$CAREFULLY_ENGAGE` | Fights in melee; the default. |
| charge into melee | `$CHARGE_INTO_MELEE` | Fights in melee and is much more likely to attack each round. |
| concentrate on duty | `$CONCENTRATE_ON_DUTY` | Guards the character or thing given by their [duty]({{< relref "/handbook/reference/orders/assign-duty.md" >}}); charges if it is attacked and engages carefully if attacked themselves. |
| coordinate combat | `$COORDINATE_COMBAT` | Directs others to charge, engage carefully or flee, by the balance of power. TODO: no other fighter is ever put under the coordinator's command. |
| cower | `$COWER` | Hides and keeps away; leaves the fight once no enemy is near. |
| do ranged attacks only | `$ONLY_RANGED_ATTACKS` | Shoots or throws and keeps out of melee. |
| flee | `$FLEE` | Runs away and keeps running; leaves the fight once no enemy is near. |
| outflank opponents | `$OUTFLANK_OPPONENTS` | TODO: not implemented; the fighter does nothing. |
| profession support | `$PROFESSION_SUPPORT` | TODO: not implemented; the fighter does nothing. |
| treat wounded | `$TREAT_WOUNDED` | Gives [first aid]({{< relref "/handbook/reference/orders/treat-wounds.md" >}}) to allies at half health or less who are not needed in the fight. |

A fighter who is attacked fights back whatever their tactic, except a fleeing fighter.

### Which tactic applies

<!-- source: msim_character_combat Combatant_Get_Tactic (fi_character_tactic_ordered, fi_true_character_tactic, fi_desperation_tactic, db_late_desperation in trel_character_tactic_inside_group); mstd_group Set_Combat_Tactic (via morg_player_order_code myr_SeT_TaCtiC) -->

A character can have a tactic of their own, and a separate tactic for each group they are in.
In a fight, the game looks for:

1. the character's tactic for the group they are fighting in, if they are fighting as a group;
2. otherwise the character's own tactic;
3. otherwise carefully engage.

A group tactic has three parts, set together:

- the **true tactic**, which the character really follows;
- the **ordered tactic** (default carefully engage), which the character follows if no true tactic is set;
- the **desperation tactic**, which the character switches to when badly hurt (default flee).

The desperation tactic takes over below 90% health, or below 50% if the "late desperation" flag is set.
A character fighting alone, or whose group has no tactic for them, has no desperation tactic.
The ordered tactic (which the order help calls the "pretended" tactic) is what the group leader sees in the **Character Tactic Ordered** column of the [Groups report]({{< relref "/handbook/reference/reports/groups.md#group-members" >}}); the true tactic is not shown there.
<!-- source: myr_set_TACTic (morg_player_order_code) passes l_pretended_tactic to Set_Combat_Tactic (msim_combat), which stores it in trel_character_tactic_inside_group.fi_character_tactic_ordered; Fill_All_Report_Tables (morg_player_report_generate_all) copies fi_character_tactic_ordered into ttmp_rpt_group_member_character for the group report's "Character Tactic Ordered" column (Mys-Game010-Turn012-rpt_player_groupa.htm). -->

Setting a tactic takes 5 minutes.

## How a fight ends

### Out of the fight

<!-- source: msim_character_combat Combatant_Unable_To_Fight -->

At the end of each round, a fighter is out of the fight if they are:

| State | When |
| --- | --- |
| dead | health 0 or less |
| exhausted | freshness below 10% |
| badly wounded | health 5% or less |
| too weak to fight | combat ability 0.1 or less |
| fled | fleeing or cowering, with no enemy nearby |

Two fighters locked in combat with each other leave it together.
One of them only drops out from exhaustion, wounds or weakness when the other does too, or when the other is far fresher.

<!-- source: Combatant_Unable_To_Fight (msim_character_combat) and Health_Description (mstd_character) treat health <= 0 as dead, and msim_day_begin skips ailment healing, freshness regain and health regain unless health > 0 (and dying of old age in msim_day_end sets health = 0). Suffer_Physical_Damage (mstd_character) treats health < 0 as already dead and exactly 0 as collapsed (except for illusions and undead, which are destroyed at <= 0), and first aid can still revive a character at 0%. -->

### Morale

<!-- source: msim_character_combat Combatant_List_Unable_To_Fight, Combatant_List_Power -->

Each side's morale is tested when something bad happens to it for the first time:

- its leader can no longer fight, if the side has more than one fighter;
- one of its fighters dies;
- its strength falls below three quarters, a half, a third or a fifth, while the enemy's does not.

The test is made at the side's current morale.
Morale drops by an eighth for each such event already suffered.
Several events in one round make the test harder.
Each fighter who can still fight then rolls their own luck, helped by bravery, and flees if the roll fails.

A side's strength is the sum of its fighters' combat ability times their weapon damage, weighted by how dangerous each one is.

The combat module also defines a morale event for the enemy using magic for the first time, which would lower morale by an eighth and test bravery like the other events, but it was left unfinished (`[how to implement?]`) in every snapshot and is never triggered.
<!-- source: cl_MORALE_EVENT_FIRST_TIME_THAT_MAGIC_IS_BEING_USED = 4 in msim_character_combat.bas (present since Modules_2001_07_31_00, never referenced in any snapshot). -->

### Who wins

A side gives up when none of its fighters is still able and willing to fight.
Fighters who are cowering, fleeing, treating the wounded or doing nothing do not count.
The other side wins.
If both give up in the same round, nobody wins.

The order succeeds if the attackers win, half succeeds if nobody wins, and fails if the defenders win.

### Prisoners and loot

<!-- source: msim_character_combat Combatant_List_Take_Others_As_Prisoners, Remove_Items_From_Battlefield; msim_combat Combat_Main, Plunder_GOL; mstd_character Captured_Character -->

If the attackers win and want prisoners, every character on the defending side is taken—including the dead and fighters who fled, because fleeing fighters stay in the defenders' list and `Combatant_List_Take_Others_As_Prisoners` captures every entry without filtering them out.
<!-- source: Character_Combat_Kernel (msim_character_combat, line 7386) calls Combatant_List_Take_Others_As_Prisoners on cmb_side(2) only when attackers win; Combatant_List_Take_Others_As_Prisoners loops 1 to UBound(cmb_list_prisoners.cmb) and calls Captured_Character on every entry without checking unable_to_fight, tactic or health. -->
Prisoners are moved into the captors' group, or a new group if the captor was alone, and marked as imprisoned.
Wanting prisoners is set by the [attack]({{< relref "/handbook/reference/orders/attack.md" >}}) and [capture]({{< relref "/handbook/reference/orders/capture.md" >}}) orders.

The winners pick up weapons and missiles left on the field, as far as they can carry them.
Things in poor condition are more likely to be lost.

After a won attack, the attackers take over a building that was the target.
Otherwise they plunder the losers' possessions; see [plunder]({{< relref "/handbook/reference/orders/plunder.md" >}}).

### Death

A fighter whose health falls to 0 or below is counted as dead in the fight.
What happens to a dead character afterwards is covered under [condition]({{< relref "/handbook/explanation/characters.md#condition-health-freshness-ailments-and-age" >}}).

## Experience

<!-- source: msim_character_combat Combatant_Try_To_Hit, Combatant_Simulate_Ranged_Attacks, Character_Combat_Kernel (end of fight); mstd_character Get_Skill_Experience_by_Doing -->

Fighters learn from each exchange.
The harder the blow was to land, the more the attacker learns from it; the easier it was to land, the more the defender learns from it.
In melee, half of it goes to personal combat and half to the weapon skill, split 80/20 between two weapons.
A shooter learns from each shot, more from hard shots.

At the end of the fight, each skill used gets a little more for each round fought.
The experience is then given [by doing]({{< relref "/handbook/explanation/characters.md#how-skills-grow" >}}), counting as a test against an opponent.
An amount below one point is given only by chance, in proportion to its size.
Fighting does not make combat skills grow faster than other use does, except in a dungeon, where all skills grow faster.

<!-- source: msim_character_combat Combatant_Save_Experience (cd_AMOUNT_OF_EXPERIENCE_GIVEN_PER_COMBAT_ROUND); mstd_character Get_Skill_Experience_by_Doing: cd_EXPERIENCE_GAIN_FACTOR_ADRENAL_SITUATION applies when inside a dungeon, or for a combat action with a skill that is not a weapon skill, formation combat, mounted combat or personal combat. -->
A skill the character does not have yet can be started this way only if it can be learned by doing.

## The report

<!-- source: msim_character_combat Add_Text_To_Plot, Report_Plot, Character_Description_For_Incognito; text ids 1400-1632 and 1500-1566 in the text table -->

Each side gets its own account of the fight, in English or German.
The account tells:

- how the sides came upon each other, and whether anyone was taken by surprise;
- whether the attackers had time to put on battle dress;
- the most important blows, wounds, fumbles and falls;
- who fled, who collapsed and who died;
- how long the fight took and who won;
- prisoners taken and things picked up from the field.

The game keeps the account to about 30 sentences, dropping the least important events.
A character traveling incognito is not named in the other side's account.
They are described instead, for example by race and a striking feature, weapon or piece of armor.

## Quirks in the code

These are places where the 2004 code seems not to do what was meant.
The new simulation needs a decision on each.

<!-- source: as cited in each item; line numbers refer to the text extract of Modules_2004_11_25_00 -->

- **Defenders cannot outrun attackers.**
  `Tactical_Prelude` passes the defenders' maximum speed where their minimum speed belongs, so the minimum stays 0.
- **Time units.**
  `Combat_Main` callers pass preparation times in days, but the kernel reads them as seconds.
  So the 30-minute battle-dress rule and the archers' aiming time almost never apply as intended.
- **Taking prisoners from the attack order.**
  The 2008 order dispatcher passes the maximum number of enemies and the take-prisoners flag to the 2004 `Attack` in the wrong places.
  TODO: the 2008 `msim_combat` is missing, so this may have been fixed there.
- **Ambush.**
  The ambush order calls `Ambush`, which only returns an error.
- **Dungeon fights.**
  `Sub_Simulation_Fight` passes the surprise and take-prisoners flags one place out of line.
- **Assassination.**
  When a failed assassination turns into a fight, the assassin is marked as the surprised side.
- **Debug stop.**
  `Combat_Main` contains a bare `Stop` statement.
- **Shield as second weapon.**
  `Combatant_Combine_Combat_Skills` has an empty branch for a shield in the second hand ("some lines are missing here").
  Its test for a matching weapon pair also looks inverted.
- **Ranged damage beyond effective range.**
  A damage reduction for shots between effective and maximum range is worked out but never used.
- **Tactics that do nothing.**
  Outflank opponents, profession support and attack own side have no behavior of their own, and coordinate combat commands nobody.
- **Hiding flag.**
  `set_tactic` stores a hide flag that combat never reads.
- **Late desperation.**
  The code takes a yes/no value, while the order help asks for a tactic constant.
- **Default group.**
  The order help says set tactic uses the character's current group when none is given; the dispatcher sets the character's own tactic instead.
