---
title: "Weapons and Armor"
weight: 120
---

<!--
source: myr_nm_2008.sqlite tables tfix_weapon_type, tfix_physical_attack, tfix_armor_type, trel_armor_defense_vs_physical_attack, tfix_body_zone, tfix_weapon_type_pod_category, trel_weapon_type_pod_category_x_weapon_type, trel_weapon_type_pod_category_bonus.
How the values are used: msim_character_combat (VBA, Modules_2004_11_25_00) and mstd_character (VBA, Modules_2008_01_06_00).
"Character Armor Name Meanings.doc" (27 Feb 1999) for the armor name keywords.
-->

The weapon types, armor types and body zones that [character combat]({{< relref "/handbook/explanation/character-combat.md" >}}) uses.
The weapons and armor themselves, with their prices and weights, are in [Items]({{< relref "/handbook/reference/items.md" >}}).
Each weapon or armor item in the game belongs to one of these types.
The item itself adds its weight, length and condition, so two swords of the same type can differ.

## Physical attacks

Every weapon type does one kind of physical attack, or a mix of them.
When a weapon has a mix, each hit uses one of the kinds, chosen at random.

| Attack | German | Critical hit chance | Knock-over chance | Ensnare chance | Most damage factor from strength |
| --- | --- | --- | --- | --- | --- |
| bash | Schlag | 0.01 | 0.33 | 0.0 | 1.5 |
| chop | Hacken | 0.04 | 0.1 | 0.0 | 1.5 |
| cut | Schnitt | 0.04 | 0.0 | 0.0 | 1.2 |
| puncture | Stich | 0.06 | 0.0 | 0.0 | 1.3 |
| entrap | fesseln | 0.1 | 0.2 | 0.4 | 0.0 |
| offbalance | aus dem Gleichgewicht bringe | 0.2 | 0.5 | 0.1 | 0.0 |

The mixes are bash/cut, bash/puncture, chop/puncture, cut/puncture, all wounding attacks (bash, chop, cut and puncture) and all attacks.
Entrap and offbalance do no damage; they only ensnare or knock over.
A strong fighter does more damage, up to the factor in the last column.
A hit that is not critical can still knock over or ensnare, with the chances shown.

## Weapon types

The columns are:

- **Skill:** the weapon skill used, without the word "using".
- **Attack:** the physical attack.
- **Use:** melee, clinch (close grappling range, under 1 m), ranged, shield or artillery.
- **Mounted:** whether the weapon can be used from a mount.
- **Hands:** how many hands it needs.
- **Damage:** the base damage before strength and skill.
- **Speed:** attack speed; 3 is average, higher is faster.
- **Parry:** how well it defends; 3 is average.
- **Break:** the chance that it breaks on a fumble, when it is new.
- **Range:** effective and maximum range in meters.
- **Rate:** shots per minute.

<!-- source: Combatant_Calculate_Values uses Attribute_Anti_Effect_Factor(dn_attack_speed) for timing and Attribute_Effect_Factor(dn_parry) for defense, so 3 is the neutral value for both. -->

| Weapon | Skill | Attack | Use | Mounted | Hands | Damage | Speed | Parry | Break | Range | Rate |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| alchemists's grenade | throwing arms | none | ranged | no | 1 | 0.0 | 3.0 | 1.0 | 0.0 | 10/30 | 12.0 |
| ballista | crossbows | puncture | artillery ranged | no | 2 | 6.0 | 1.0 | 1.0 | 0.02 | 50/200 | 1.0 |
| bardiche | pole arms | chop/puncture | melee | no | 2 | 4.0 | 2.0 | 4.0 | 0.2 |  |  |
| bastard sword | great blades | chop/puncture | melee | no | 2 | 3.0 | 3.0 | 2.0 | 0.05 |  |  |
| battle axe | axes | chop | melee | yes | 1 | 3.0 | 3.0 | 3.0 | 0.2 |  |  |
| bearded war axe | axes | chop | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| bill | pole arms | chop | melee | no | 2 | 3.0 | 3.0 | 3.0 | 0.15 |  |  |
| bipennis | great axes | chop | melee | no | 2 | 3.0 | 3.0 | 3.0 | 0.2 |  |  |
| blow pipe | blow pipes | puncture | ranged | no | 2 | 0.25 | 3.0 | 2.0 | 0.01 | 10/30 | 4.0 |
| boar spear | pole arms | puncture | melee | no | 2 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| bola | throwing arms | entrap | ranged | yes | 1 | 0.0 | 1.0 | 2.0 | 0.4 | 10/35 |  |
| boomerang | throwing arms | bash | ranged | yes | 1 | 1.0 | 4.0 | 2.0 | 0.35 | 10/30 |  |
| broad axe | axes | chop | melee | yes | 1 | 3.0 | 3.0 | 3.0 | 0.2 |  |  |
| broadsword | blades | chop/puncture | melee | yes | 1 | 3.0 | 3.0 | 4.0 | 0.05 |  |  |
| buckler | shields | puncture | shield melee | no | 1 | 1.0 | 2.0 | 4.0 | 0.2 |  |  |
| cannon | firearms | none | artillery ranged | no | 3 | 1.0 | 1.0 | 3.0 | 0.0 | 1000/2000 | 0.5 |
| cat o' nine tails | whips | bash | melee | yes | 1 | 1.0 | 4.0 | 2.0 | 0.35 |  |  |
| catch pole | pole arms | puncture | melee | no | 2 | 2.0 | 3.0 | 3.0 | 0.2 |  |  |
| chakram | throwing arms | cut | ranged | yes | 1 | 1.0 | 4.0 | 1.0 | 0.15 | 10/30 |  |
| claw hammer | spikes | bash | melee | yes | 1 | 2.0 | 4.0 | 2.0 | 0.3 |  |  |
| claymore | great blades | chop/puncture | melee | no | 2 | 4.0 | 3.0 | 4.0 | 0.05 |  |  |
| club | clubs | bash | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.0 |  |  |
| composite bow | bows | puncture | ranged | yes | 2 | 2.5 | 3.0 | 1.0 | 0.02 | 30/90 | 6.0 |
| crescent axe | axes | chop | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.0 |  |  |
| crossbow | crossbows | puncture | ranged | yes | 2 | 2.5 | 3.0 | 1.0 | 0.02 | 30/110 | 2.0 |
| crowbill | spikes | chop | melee | yes | 1 | 3.0 | 4.0 | 3.0 | 0.1 |  |  |
| cudgel | clubs | bash | melee | yes | 1 | 2.0 | 4.0 | 4.0 | 0.35 |  |  |
| cutlass | blades | cut/puncture | melee | yes | 1 | 2.0 | 3.0 | 3.0 | 0.05 |  |  |
| dagger | short blades | puncture | melee clinch | no | 1 | 1.0 | 2.0 | 2.0 | 0.1 |  |  |
| dart | throwing arms | puncture | melee clinch ranged | no | 1 | 1.0 | 4.0 | 1.0 | 0.3 | 5/15 |  |
| dirk | short blades | puncture | melee clinch | no | 1 | 1.0 | 4.0 | 2.0 | 0.2 |  |  |
| dragonpike | great spikes | puncture | melee | no | 2 | 4.8 | 3.0 | 2.0 | 0.01 |  |  |
| dwarven great axe | great axes | chop | melee | no | 2 | 4.3 | 3.0 | 3.0 | 0.1 |  |  |
| dwarven great hammer | great spikes | bash/puncture | melee | no | 2 | 4.1 | 2.0 | 3.0 | 0.1 |  |  |
| dwarven war axe | axes | chop | melee | yes | 1 | 3.3 | 3.0 | 3.0 | 0.1 |  |  |
| dwarven war hammer | spikes | bash | melee | yes | 1 | 3.15 | 3.0 | 3.0 | 0.1 |  |  |
| elven longbow | longbows | puncture | ranged | no | 2 | 3.5 | 3.0 | 1.0 | 0.01 | 40/150 | 6.0 |
| falchion | blades | chop/puncture | melee | yes | 1 | 3.0 | 3.0 | 4.0 | 0.1 |  |  |
| flagellum | whips | bash | melee | yes | 1 | 1.0 | 4.0 | 2.0 | 0.25 |  |  |
| flail | chain arms | bash | melee | no | 1 | 3.0 | 3.0 | 3.0 | 0.2 |  |  |
| flamberge | blades | chop/puncture | melee | no | 2 | 4.0 | 2.0 | 4.0 | 0.05 |  |  |
| fleuret | blades | puncture | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.1 |  |  |
| foil | thrusting blades | puncture | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.05 |  |  |
| fork | pole arms | puncture | melee | no | 2 | 3.0 | 3.0 | 4.0 | 0.2 |  |  |
| fry pan | clubs | bash | melee | yes | 1 | 2.0 | 2.0 | 2.0 | 0.15 |  |  |
| gladius | blades | chop/puncture | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.15 |  |  |
| halberd | pole arms | chop/puncture | melee | no | 2 | 4.0 | 3.0 | 4.0 | 0.15 |  |  |
| half moon | pole arms | cut | melee | no | 2 | 2.0 | 3.0 | 3.0 | 0.0 |  |  |
| hand axe | axes | chop | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| harpoon | pole arms | puncture | melee | no | 2 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| heinzchen-bow | bows | puncture | ranged | yes | 2 | 0.5 | 3.0 | 1.0 | 0.02 | 25/75 | 15.0 |
| hill giant's club | clubs | bash | melee | no | 1 | 4.5 | 5.0 | 3.0 | 0.3 |  |  |
| hooked bill | pole arms | chop | melee | no | 2 | 3.0 | 3.0 | 4.0 | 0.2 |  |  |
| javelin | throwing arms | puncture | melee ranged | no | 2 | 2.0 | 4.0 | 3.0 | 0.3 | 25/60 |  |
| knife | short blades | puncture | melee clinch | no | 1 | 1.0 | 4.0 | 2.0 | 0.2 |  |  |
| knuckle duster | clubs | bash | melee clinch | no | 1 | 1.0 | 4.0 | 1.0 | 0.1 |  |  |
| lance | pole arms | puncture | melee | yes | 2 | 3.0 | 2.0 | 4.0 | 0.25 |  |  |
| lasso | ropes | entrap | melee | yes | 2 | 0.0 | 2.0 | 3.0 | 0.3 |  |  |
| light crossbow | crossbows | puncture | ranged | yes | 2 | 2.0 | 3.0 | 1.0 | 0.02 | 40/225 | 2.0 |
| long knife | short blades | puncture | melee | yes | 1 | 2.0 | 4.0 | 2.0 | 0.15 |  |  |
| long rapier | thrusting blades | puncture | melee | no | 1 | 2.0 | 3.0 | 3.0 | 0.1 |  |  |
| longbow | longbows | puncture | ranged | no | 2 | 2.5 | 3.0 | 1.0 | 0.02 | 35/150 | 6.0 |
| longsword | blades | chop/puncture | melee | yes | 1 | 3.0 | 4.0 | 4.0 | 0.05 |  |  |
| mace | clubs | bash | melee | yes | 1 | 3.0 | 4.0 | 3.0 | 0.15 |  |  |
| main gauche | short blades | puncture | melee clinch | no | 1 | 1.0 | 3.0 | 3.0 | 0.0 |  |  |
| mattock | spikes | chop | melee | no | 2 | 3.0 | 2.0 | 3.0 | 0.25 |  |  |
| miner's axe | axes | chop/puncture | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.15 |  |  |
| morningstar | chain arms | bash | melee | yes | 1 | 3.0 | 3.0 | 3.0 | 0.15 |  |  |
| mountain giant's club | clubs | bash | melee | no | 1 | 6.0 | 5.0 | 3.0 | 0.3 |  |  |
| net | ropes | entrap | melee | yes | 2 | 0.0 | 3.0 | 3.0 | 0.3 |  |  |
| nunchaku | staves | bash | melee | no | 2 | 2.0 | 3.0 | 3.0 | 0.25 |  |  |
| ogre's club | clubs | bash | melee | yes | 1 | 2.5 | 4.0 | 3.0 | 0.3 |  |  |
| pea shooter | blow pipes | bash | melee ranged | no | 1 | 0.3 | 4.0 | 1.0 | 0.02 | 5/15 | 12.0 |
| pike | pole arms | puncture | melee | no | 2 | 2.0 | 1.0 | 3.0 | 0.2 |  |  |
| pilum | pole arms | puncture | melee | no | 2 | 2.0 | 3.0 | 4.0 | 0.2 |  |  |
| pogniard | short blades | puncture | melee clinch | no | 1 | 1.0 | 4.0 | 2.0 | 0.05 |  |  |
| primitive bow | bows | puncture | ranged | no | 2 | 1.0 | 3.0 | 1.0 | 0.1 | 20/75 | 6.0 |
| quarterstaff | staves | bash | melee | no | 2 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| rapier | thrusting blades | puncture | melee | no | 1 | 2.0 | 3.0 | 3.0 | 0.1 |  |  |
| reiterpallasch | blades | chop/puncture | melee | yes | 1 | 3.0 | 3.0 | 4.0 | 0.05 |  |  |
| sabre | blades | cut/puncture | melee | yes | 1 | 3.0 | 4.0 | 4.0 | 0.05 |  |  |
| sauschwerter | great blades | puncture | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.05 |  |  |
| scimitar | blades | cut | melee | yes | 1 | 3.0 | 3.0 | 4.0 | 0.1 |  |  |
| self bow | bows | puncture | ranged | yes | 2 | 2.0 | 3.0 | 1.0 | 0.03 | 30/120 | 6.0 |
| shield | shields | none | shield | yes | 1 | 0.0 | 3.0 | 5.0 | 0.1 |  |  |
| short staff | staves | bash | melee | no | 2 | 2.0 | 4.0 | 3.0 | 0.25 |  |  |
| short sword | short blades | puncture | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| shortbow | bows | puncture | ranged | yes | 2 | 2.0 | 3.0 | 1.0 | 0.03 | 25/120 | 6.0 |
| shuriken | throwing arms | puncture | ranged | yes | 1 | 1.0 | 4.0 | 1.0 | 0.1 | 8/20 | 12.0 |
| sickle axe | axes | chop | melee | yes | 1 | 1.0 | 3.0 | 3.0 | 0.25 |  |  |
| siege arbalest | crossbows | puncture | artillery ranged | no | 2 | 5.0 | 1.0 | 1.0 | 0.02 | 80/425 | 1.0 |
| sledge hammer | spikes | bash | melee | yes | 1 | 2.5 | 2.0 | 3.0 | 0.15 |  |  |
| sling | slings | bash | ranged | yes | 1 | 1.0 | 4.0 | 1.0 | 0.02 | 15/50 | 5.0 |
| small shield | shields | none | shield | yes | 1 | 0.0 | 3.0 | 5.0 | 0.1 |  |  |
| spade | pole arms | bash | melee | no | 2 | 2.0 | 3.0 | 3.0 | 0.2 |  |  |
| spear | pole arms | puncture | melee | no | 2 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| spetum | pole arms | puncture | melee | no | 2 | 3.0 | 3.0 | 4.0 | 0.2 |  |  |
| spiculum | pole arms | puncture | melee | no | 2 | 2.0 | 4.0 | 3.0 | 0.25 |  |  |
| split-tipped-sword | blades | chop | melee | yes | 1 | 3.0 | 3.0 | 4.0 | 0.15 |  |  |
| staff sling | slings | puncture | ranged | no | 2 | 2.0 | 3.0 | 1.0 | 0.02 | 30/80 | 6.0 |
| star mace | spikes | bash/puncture | melee | yes | 1 | 3.0 | 3.0 | 3.0 | 0.2 |  |  |
| thin axe | axes | chop | melee | yes | 1 | 1.0 | 4.0 | 3.0 | 0.2 |  |  |
| throwing knife | throwing arms | puncture | melee ranged | yes | 1 | 1.0 | 4.0 | 2.0 | 0.1 | 10/30 |  |
| thrusting axe | axes | chop/puncture | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| trident | pole arms | puncture | melee | no | 2 | 4.0 | 3.0 | 4.0 | 0.2 |  |  |
| truncheon | clubs | bash | melee | yes | 1 | 2.0 | 4.0 | 3.0 | 0.2 |  |  |
| two-hand sword | great blades | chop/puncture | melee | no | 2 | 4.0 | 2.0 | 4.0 | 0.05 |  |  |
| two-handed club | clubs | bash | melee | no | 2 | 3.0 | 2.0 | 3.0 | 0.3 |  |  |
| two-handed warhammer | great spikes | bash/puncture | melee | no | 2 | 2.0 | 2.0 | 3.0 | 0.2 |  |  |
| wall shield | shields | none | shield | no | 1 | 0.0 | 3.0 | 5.0 | 0.1 |  |  |
| war club | clubs | bash | melee | no | 2 | 3.8 | 2.0 | 3.0 | 0.2 |  |  |
| warhammer | spikes | bash | melee | yes | 1 | 3.0 | 3.0 | 3.0 | 0.2 |  |  |
| whip | whips | bash/cut | melee | yes | 1 | 2.0 | 2.0 | 3.0 | 0.3 |  |  |
| woodman's axe | great axes | chop | melee | no | 2 | 3.0 | 3.0 | 3.0 | 0.2 |  |  |

<!-- conflict: the data spells "alchemists's grenade" and "pogniard"; the names are kept as the data has them. -->

Only the cannon names an ammunition item (`fi_shot_item`) in the 2008 data.
In combat, a ranged weapon checks for and uses up ammunition only when `fi_shot_item` is greater than 0, so bows, crossbows and slings fire without needing or consuming arrows, bolts or stones.
<!-- source: Combatant_Simulate_Ranged_Attacks (msim_character_combat, lines 6043–6057): only checks trel_character_x_item when fi_shot_item > 0; otherwise opens an empty recordset and fires freely. -->

## Weapon pairs (POD categories)

Some weapons, or pairs of weapons, belong to a fighting style taken from George Silver's *Paradoxes of Defence* (1599).
The game calls these POD categories.
A fighter whose style has an advantage over the enemy's gets a bonus to their combat skill.

| Category | Weapons (second-hand weapon marked 2nd) | Used in battles | Good against mounted | Needs a second weapon |
| --- | --- | --- | --- | --- |
| battle axe | battle axe, bearded war axe, broad axe, crescent axe, dwarven war axe, hand axe, miner's axe, thin axe | yes | no | no |
| glaive | bardiche | no | no | no |
| halberd | bill, halberd | yes | no | no |
| half pike | none | no | no | no |
| javelin | boar spear, harpoon, javelin, pilum, spear, spetum | no | yes | no |
| long staff | quarterstaff | no | yes | no |
| morris pike | lance, pike, spiculum | no | yes | no |
| rapier and poniard | fleuret, long rapier, main gauche (2nd), pogniard (2nd), rapier, foil | no | no | yes |
| rapier and poniard with gauntlets | fleuret, long rapier, main gauche (2nd), pogniard (2nd), rapier, foil | no | no | yes |
| short staff | short staff | no | no | no |
| single rapier | long rapier, rapier | no | no | no |
| single sword | broadsword, falchion, gladius, longsword, reiterpallasch, sabre, scimitar, short sword, split-tipped-sword, cutlass | no | no | no |
| sword and buckler | broadsword, buckler (2nd), falchion, gladius, longsword, reiterpallasch, sabre, scimitar, short sword, split-tipped-sword, cutlass | no | no | yes |
| sword and dagger | broadsword, dagger (2nd), falchion, gladius, knife (2nd), long knife (2nd), longsword, reiterpallasch, sabre, scimitar, short sword, split-tipped-sword, cutlass, dirk (2nd) | no | no | yes |
| sword and target | broadsword, falchion, gladius, longsword, reiterpallasch, sabre, scimitar, shield (2nd), short sword, small shield (2nd), split-tipped-sword, cutlass | yes | no | yes |
| two-handed sword | bastard sword, claymore, flamberge, sauschwerter, two-hand sword | yes | no | no |
| welsh hook | half moon, hooked bill | no | no | no |

"Rapier and poniard with gauntlets" also needs armor of at least 0.5 on the hands and arms.

Only three pairings give a bonus, each of 1.2 times the combat skill:

| Fighter's category | Enemy's category |
| --- | --- |
| single sword | single rapier |
| sword and dagger | single rapier |
| sword and dagger | rapier and poniard |

## Armor types

Each armor item covers some body zones and is made of one armor type.
The defense values say how much damage the armor stops against each kind of attack.
Entrap and offbalance attacks are not in the table, so armor gives no defense against them.
Hindrance slows the wearer: 1 means no hindrance, and lower values hinder more.

| Armor | German | Weight (kg) | Hindrance | Bash | Chop | Cut | Puncture |
| --- | --- | --- | --- | --- | --- | --- | --- |
| augmented mail | Verstärkte Ketten | 22.0 | 0.6 | 0.25 | 1.75 | 2.25 | 1.25 |
| bar mail | Ketten mit Metallstangen | 20.0 | 0.6 | 0.25 | 1.5 | 2.0 | 0.75 |
| combined mail | Ketten mit Platten kombiniert | 22.0 | 0.6 | 0.25 | 1.75 | 2.0 | 1.25 |
| cuir-boilli | gekochtes Leder | 5.0 | 0.8 | 0.25 | 0.75 | 1.25 | 1.25 |
| cuir-boilli jazeraint | Schuppen aus gekochtem Leder | 10.0 | 0.6 | 0.25 | 1.75 | 2.0 | 1.5 |
| cuir-boilli lamellar | Laminiert aus gekochtem Leder | 10.0 | 0.4 | 0.25 | 1.75 | 2.0 | 1.75 |
| cuir-bouilli bezainted | Metallscheiben auf gekochtem Leder | 10.0 | 0.6 | 0.25 | 1.75 | 2.0 | 1.75 |
| double mail | Dopplte Ketten | 22.0 | 0.8 | 0.25 | 1.75 | 2.25 | 1.0 |
| dragon scale | Drachenpanzerung | 0.0 | 1.0 | 4.0 | 6.0 | 7.0 | 3.0 |
| extremely heavy scale | außergewöhnlich schwere Panzerung | 0.0 | 1.0 | 2.0 | 5.0 | 6.0 | 3.5 |
| hard leather | hartes Leder | 5.0 | 0.8 | 0.25 | 0.5 | 0.75 | 0.75 |
| hard leather bezainted | Metallscheiben auf hartem Leder | 10.0 | 0.6 | 0.25 | 1.5 | 1.75 | 1.25 |
| hard leather jazeraint | Lederschuppen | 10.0 | 0.7 | 0.25 | 1.5 | 1.75 | 1.0 |
| hard leather ringmail | Ringe auf hartem Leder | 10.0 | 0.6 | 0.25 | 1.0 | 1.25 | 1.25 |
| hard wood jazeraint | Hartholzschuppen | 10.0 | 0.6 | 0.25 | 1.25 | 1.5 | 1.0 |
| hard wood lamellar | Laminiert aus Hartholz | 10.0 | 0.4 | 0.25 | 1.5 | 1.5 | 1.25 |
| hardwood brigandine | schwere Schuppe aus Hartholz | 13.0 | 0.4 | 0.5 | 1.5 | 1.5 | 1.25 |
| heavy cloth | schwerer Stoff | 3.7 | 0.9 | 0.25 | 0.25 | 0.75 | 0.25 |
| heavy cloth ringmail | Ringe auf schwerem Stoff | 7.5 | 0.8 | 0.25 | 0.75 | 1.25 | 0.75 |
| heavy lizard scale | schwere Echsenpanzerung | 0.0 | 1.0 | 0.5 | 2.0 | 2.25 | 1.5 |
| horn/bone brigandine | schwere Schuppe aus Horn | 15.0 | 0.4 | 0.5 | 2.0 | 2.0 | 1.75 |
| horn/bone jazeraint | Hornschuppen | 15.0 | 0.6 | 0.25 | 1.75 | 2.0 | 1.5 |
| horn/bone lamellar | Laminiert aus Horn | 13.0 | 0.4 | 0.25 | 1.75 | 2.0 | 1.75 |
| laminated | Laminiert | 20.0 | 0.6 | 0.25 | 2.25 | 2.25 | 2.25 |
| light lizard scale | leichte Echsenpanzerung | 0.0 | 1.0 | 0.5 | 1.0 | 1.25 | 0.75 |
| mail | Ketten | 20.0 | 0.8 | 0.25 | 1.5 | 1.75 | 0.5 |
| medium cloth | mittelstarker Stoff | 2.5 | 0.95 | 0.0 | 0.0 | 0.5 | 0.0 |
| medium lizard scale | mittlere Echsenpanzerung | 0.0 | 1.0 | 0.5 | 1.5 | 1.75 | 1.0 |
| metal brigandine | schwere Metallschuppen | 22.0 | 0.4 | 0.5 | 2.25 | 2.25 | 2.0 |
| metal jazeraint | Metallschuppen | 20.0 | 0.6 | 0.25 | 2.0 | 2.25 | 2.0 |
| metal lamellar | Laminiert aus Metall | 18.0 | 0.4 | 0.25 | 2.25 | 2.25 | 2.0 |
| padded | Polsterung | 5.0 | 0.9 | 0.75 | 0.25 | 1.0 | 0.5 |
| plate | Platten | 25.0 | 0.6 | 0.25 | 2.75 | 2.75 | 2.75 |
| quilt | gestickter Stoff | 5.0 | 0.9 | 0.5 | 0.25 | 0.75 | 0.5 |
| quilt bezainted | Metallscheiben auf gesticktem Stoff | 10.0 | 0.7 | 0.5 | 1.25 | 1.5 | 1.0 |
| quilt ringmail | Ringe auf gesticktem Stoff | 10.0 | 0.75 | 0.5 | 0.75 | 1.25 | 1.0 |
| ribbed plate | gerippte Platten | 25.0 | 0.6 | 0.25 | 3.0 | 3.0 | 3.0 |
| skin with fur | Haut mit Fell | 0.0 | 1.0 | 0.25 | 0.5 | 0.5 | 0.25 |
| soft leather | weiches Leder | 3.7 | 0.9 | 0.25 | 0.25 | 0.5 | 0.25 |
| soft leather bezainted | Metallscheiben auf weichem Leder | 7.5 | 0.7 | 0.25 | 1.25 | 1.5 | 0.75 |
| soft leather ringmail | Ringe auf weichem Leder | 7.5 | 0.8 | 0.25 | 0.75 | 1.0 | 0.75 |
| studded hard leather | hartes Leder mit Nieten | 7.5 | 0.8 | 0.25 | 0.5 | 1.0 | 0.75 |
| studded heavy cloth | schwerer Stoff mit Nieten | 6.0 | 0.8 | 0.25 | 0.25 | 0.75 | 0.25 |
| studded soft leather | weiches Leder mit Nieten | 6.0 | 0.8 | 0.25 | 0.25 | 0.75 | 0.25 |
| thick skin | dicke Haut | 0.0 | 1.0 | 0.25 | 0.5 | 0.5 | 0.25 |
| thick skin with fur | dicke Haut mit Fell | 0.0 | 1.0 | 0.25 | 0.5 | 0.75 | 0.25 |
| thin cloth | dünner Stoff | 1.3 | 0.98 | 0.0 | 0.0 | 0.25 | 0.0 |
| woven cord | gewebte Kordel | 5.0 | 0.6 | 0.5 | 0.5 | 1.0 | 0.75 |

The last eight types, from light lizard scale to dragon scale, are natural armor for races and monsters; they weigh nothing and do not hinder.

### Armor names and body zones

The name of an armor item tells which body zones it covers.

| Word in the name | German | Covers |
| --- | --- | --- |
| vest, cuirass | Weste | torso |
| shirt | Hemd | both arms and torso |
| jerkin | Weste | torso and waist |
| coat | langes Hemd | both arms, torso and waist |
| hauberk, long coat | Mantel | both arms and legs, torso and waist |
| full suit, suit | Voll- | all body zones |

<!-- source: Character Armor Name Meanings.doc (1999); zone ids 4, 28, 8196, 8220, 9576 and 131071 decoded against tfix_body_zone. -->

## Body zones

A hit lands on one body zone, chosen at random in proportion to its area.
Monsters use the beast areas instead.
A fighter on a mount can only reach the zones down to the ring fingers, not the legs or feet.
A weapon hit that costs at least 80% of the zone's "health loss mark" is always a critical hit.
The mark also decides which critical effects are possible.
The zones with an area of 0 are never hit by weapons.

<!-- source: mstd_character Suffer_Physical_Damage, cn_CRITICAL_HEALTH_LOSS = 0.8 times tfix_body_zone.dn_max_health_loss; trel_critical_hit_by_physical_attack.dd_min_perc_of_max_health_loss. Only special attacks cap health loss by the zone value. -->

| Zone | Area | Beast area | Health loss mark |
| --- | --- | --- | --- |
| head | 0.08 | 0.05 | 2.0 |
| face | 0.08 | 0.05 | 1.5 |
| neck | 0.04 | 0.08 | 2.0 |
| torso | 0.25 | 0.37 | 2.0 |
| left arm | 0.07 | 0.09 | 0.3 |
| right arm | 0.07 | 0.09 | 0.3 |
| waist | 0.15 | 0.05 | 2.0 |
| left wrist | 0.0 | 0.0 | 0.15 |
| right wrist | 0.0 | 0.0 | 0.15 |
| left hand | 0.02 | 0.01 | 0.1 |
| right hand | 0.02 | 0.01 | 0.1 |
| left ring finger | 0.0 | 0.0 | 0.05 |
| right ring finger | 0.0 | 0.0 | 0.05 |
| left leg | 0.09 | 0.09 | 0.33 |
| right leg | 0.09 | 0.09 | 0.33 |
| left foot | 0.02 | 0.01 | 0.1 |
| right foot | 0.02 | 0.01 | 0.1 |
