---
title: "Movement and Travel"
weight: 70
---

How characters and groups cross the map: speed, terrain, roads and rivers, guides and loads, the weather, what travelers notice on the way, and what happens at a town gate.

This page explains the rules the engine applied.
For the practical steps, see [travel]({{< relref "/guide/how-to/travel.md" >}}).
For the orders themselves, see [move]({{< relref "/handbook/reference/orders/move.md" >}}) and [move_to]({{< relref "/handbook/reference/orders/move-to.md" >}}).

<!--
source: msim_movement and mstd_terrain_and_area (Channing's VBA, newest copies Modules_2004_11_25_00; no later copy exists in the archive, so these are taken as the live version);
myr_MOVe and myr_MOVe_To in morg_player_order_code (Modules_2008_02_04_00);
Knows_How_To_Move_To_Target in msim_character_actions and Draw_Line_Algorithm in mstd_math (Modules_2004_11_25_00);
msim_enter_habitation (Modules_2008_01_12_00) and msim_enter_building (Modules_2004_11_25_00);
tfix_terrain_type, tfix_travel_mode, tfix_temperature, tfix_duty_type, trel_race_travel_speed, trel_race_terrain_speed_bonus, tkey_item and tkey_text (ids 9050-9088) in myr_nm_2008.sqlite;
design notes "Movement.doc" (29 Mar 2003) and "Movement Texts.doc" in mysproj/Program & Game Mechanics;
move.html (English website, 2005).
-->

## One step at a time

A traveler is a character or a group standing in the open of an area.
It cannot be inside a habitation, a building, a dungeon or another group, so it has to leave those first.
The [move]({{< relref "/handbook/reference/orders/move.md" >}}) order gives it a route as a string of digits, one per area, and each digit is a compass direction:

| Digit | Direction | Digit | Direction |
|---|---|---|---|
| 1 | north | 5 | south |
| 2 | northeast | 6 | southwest |
| 3 | east | 7 | west |
| 4 | southeast | 8 | northwest |

Any other character in the route is an error: the travelers are "bewildered" and stop.
The design notes planned `0` and `9` for going down and up through special connections between maps, but the engine never built them.

[move_to]({{< relref "/handbook/reference/orders/move-to.md" >}}) works out the digits for you.
On the first day it draws a straight line from the traveler's area to the target's area and turns it into steps, and it never changes the route afterwards, even if the target moves.
There is no path finding: the line runs straight through mountains, lakes and enemy land alike.

<!-- source: myr_MOVe_To (Cvt_Draw_Line_Array_To_Steps(Draw_Line_Algorithm(...)), a Bresenham line by Tom Ootjers); Movement_Main rejects any step that is not "1" to "8" with text 9079. -->

### Where a traveler is inside an area

An area is a square 20 km across, and the engine tracks where in the square a traveler stands.
It divides the square into eight **half-axes**, the lines from the center to the middle of each side and to each corner.
A traveler's position is a half-axis and a point along it, from the center to the edge.

A step therefore crosses two half-axes: from the center of one area out to its edge, and from the edge of the next area in to its center.
A step north, east, south or west covers 10 km in each area, 20 km in all.
A diagonal step runs out to a corner and covers about 14 km in each area, so it is longer by the square root of 2, about 1.41.
At the end of the route the travelers walk to the center of the last area.

Each half-axis is charged at the speed for the terrain it lies in, so an area of forest costs forest speed for the half spent in it, whatever the neighboring area is.
A group that runs out of time stops partway along a half-axis and carries on from that exact point the next day.

<!-- source: Movement_Step_Intermediate, Move_to_Subarea, Move_to_Subarea_Execute, Switch_Area; Subarea_Half_Axis_Length (cd_SUBAREA_NONDIAGONAL_HALF_AXIS_LENGTH = 0.5 of a side, diagonal × Sqr(2)); myr_MOVe passes Subarea_Center() as the final point. -->

### A day of travel

Travel is a continuous order: it runs a little every day until it finishes or fails.

```mermaid
flowchart TD
    A[Order runs today] --> B[Convert the executor's time left into travel time]
    B --> C[Change into travel equipment if needed]
    C --> D{Next step?}
    D -- a digit --> E[Walk out to the edge of this area]
    E --> F{Speed in the next area acceptable?}
    F -- no --> X[Stop: order fails]
    F -- yes --> G[Cross into the next area]
    G --> D
    D -- none left --> H[Walk to the center of the last area]
    H --> Y[Order finished]
    E -. time runs out .-> Z[Stop on the spot, continue tomorrow]
```

A working day has 10 hours, but only 8 of them are spent on the road.
When the order runs, the executor's remaining time is converted into travel hours and capped at one full travel day.
Whatever is left over is converted back and given to the executor's later orders.
An executor that starts the day with its full time travels the whole 8 hours and keeps a fifth of the day for other orders.
An executor that has already used up half its day travels only with what is left.

<!-- source: myr_MOVe / myr_MOVe_To: d_days × gcn_WORKING_HOURS (10) / gcn_TRAVEL_HOURS (8), capped at 1, remainder converted back with × 8 / 10. -->

The journey is remembered between days, including the steps still to go and the options you gave.
If the travelers reach the end of the route with time to spare, the spare time goes back to the executor.

| Outcome | When |
|---|---|
| Still traveling | Time ran out; the order runs again tomorrow without using up a retry |
| Finished | The travelers reached the end of the route |
| Half successful | Some steps were done, then the travelers had to stop |
| Unsuccessful | Not even the first step could be completed |
| Error, retried | A bad direction digit, the edge of the map, or an area the travelers refused to enter |

<!-- source: Movement_Main result codes; tdta_movement stores the leftover steps and options; myr_MOVe deletes the record when the order is no longer gci_EXE_BEGUN_BUT_NOT_FINISHED. -->

## Speed categories

The engine does not store speeds in kilometers.
It uses **speed categories**, whole steps on a scale where each step up multiplies the speed by the square root of 2.
Category 0 is one area, 20 km, per travel day, and every two categories double or halve that:

| Category | km per travel day | Travel days per area |
|---|---|---|
| −4 | 5 | 4 |
| −2 | 10 | 2 |
| −1 | 14 | 1.41 |
| 0 | 20 | 1 |
| 1 | 28 | 0.71 |
| 2 | 40 | 0.5 |
| 3 | 57 | 0.35 |
| 4 | 80 | 0.25 |
| 6 | 160 | 0.125 |

Because the scale works by multiplying, every modifier below is simply added to the category.
A modifier of −2 halves the speed wherever it applies, on a road or off it.
Below category −14, about 160 m a day, the travelers are standing still.

<!-- source: Cvt_Real_Speed = gcd_SPEED_CATEGORY_BASE (Sqr 2) ^ category, in units of gcd_STANDARD_AREA_DISTANCE (20 km) per travel day; ci_ABSOLUTE_MINIMUM_SPEED_NECESSARY_FOR_DISPLACEMENT = -14; Movement.doc gives the same table. -->

### Each traveler's own speed

Every member of a traveling party is a traveler in its own right: each character, each soldier unit, and each item that can move, such as a horse, a cart or a ship.
Each one picks the fastest **travel mode** it has for the terrain ahead: walk, fly, sail, swim or teleport.
Its speed is the standard speed of its race in that mode, plus the terrain, the weather and its own condition.

Some standard speeds from the 2008 data:

| Traveler | Mode | Category |
|---|---|---|
| human, goblin, ogre | walk | 2 |
| dwarf | walk | 1 |
| halfling | walk | 0 |
| orc, minotaur, half-elf | walk | 3 |
| elf, centaur, dark elf | walk | 4 |
| horse, pet dog | walk | 3 |
| donkey, warhorse, horse & wagon | walk | 2 |
| cart | walk | 1 |
| caravel, carrack, nordic longboat | sail | 8 |
| fishing boat | sail | 4 |
| river barge | sail | 3 |
| raft | sail | 2 |

A human walking on open grassland thus covers about 40 km in a travel day, and a horse about 57 km, before any other modifier.
A race's mutations can add travel modes or raise a standard speed; the higher value counts.
Soldier types can add a foot speed bonus, and a mounted speed bonus for their mounts.

<!-- source: trel_race_travel_speed, tkey_item.di_travel_speed (items with fi_travel_mode > 0), Set_Available_Travel_Modes_for_Race / _for_Character_Mutations / _for_Soldier_Mutation; tkey_soldier_type.di_foot_speed_bonus and di_mounted_speed_bonus. -->

To that each traveler adds, in categories:

- **Terrain:** the terrain's movement cost, unless the mode ignores terrain (flying and teleporting do).
  Some races also have a bonus in particular terrain, such as centaurs on grassland.
- **Currents:** at sea, sailing or swimming with a current gains its strength, against it loses it, and half that at 45 degrees.
- **Bad weather:** if the area's weather is below the mode's threshold, the mode's penalty applies.
- **Cold:** the temperature of the area, from its climate zone and the season.
- **Night:** −2 for a traveler moving at night who is neither nocturnal nor has night vision.
- **Condition:** a wounded or tired traveler loses speed in proportion: at half fitness it loses 2 categories.
- **Constitution:** a character whose constitution is above or below its race's average gains or loses in proportion.
- **Armor:** the hindrance of the armor in a character's or soldier's travel equipment.
- **Stealth:** a traveler who is moving stealthily loses up to 2 categories, in proportion to how much stealth it applies.
- **Duties:** some duties slow the character doing them: scouting, guarding, rear guard and vanguard −1, collecting taxes −4, constructing −8.
  Guiding costs nothing.
- **Load:** see [Loads and mounts](#loads-and-mounts).

<!--
source: Select_Travel_Modes (Set_Travel_Mode_Data: speed = standard_speed + terrain_speed_bonus), Set_Terrain_Speed_Bonus, Set_Terrain_Speed_Bonus_for_Race, Speed_Calculation.
Condition: + log√2(ableness); constitution: + log√2(dn_constitution / race average), characters only; armor: + log√2(hindrance factor), characters and soldier units; stealth: − 2 × applying_stealth (0 to 1); duties: tfix_duty_type.di_speed_bonus via Speed_Modifier_from_Current_Duties.
Quirk: Set_Terrain_Speed_Bonus adds the movement cost of the area's own terrain even when the half-axis runs along a river or coast edge, so a boat on a river through mountains pays the mountain cost.
Quirk: Speed_Modifier_from_Current_Duties reads only the first duty of a character, and its group query is hard-coded to group #1 (WHERE fi_group=1), so group duties count only for group 1.
-->

### The party moves at the speed of its slowest member

The party's speed is the speed of its slowest member that is not being carried.
Members who cannot travel at all are carried as **passengers**:

- anyone whose condition has dropped below 1% of normal, and any item in less than 1% condition;
- nocturnal members when the party travels by day;
- members with no travel mode for the terrain, such as walkers on water;
- characters who ride (see below).

A party in which every member is a passenger cannot move.

Two modifiers then apply to the party as a whole.

**Size and leadership.**
A party of more than one person is slowed by its size:

> size modifier = −log₁₀(persons) ÷ (0.5 + leadership factor + tactics factor)

The leadership and tactics factors come from the group leader's effective skill in leadership and oratory and in tactics.
Without a leader present and able, both factors are 0.
So ten people with no leader lose 2 categories, and a hundred lose 4.
Persons are characters, soldiers and enslaved beings, counted by head.
The design notes also planned a bonus or penalty for a well or badly organized army; the engine never built it.

<!-- source: Speed_Modifier_for_Leadership_and_Size (cd_SPEED_MODIFIER_FACTOR_BASE_FOR_SIZE = 0.5, Attribute_Effect_Factor(Eff_Skill_Level(...))); Traveling_Persons_Count. -->

**Guides and scouts.**
Somebody has to find the way, and how well they do it is added straight to the party's speed:

- A lone traveler is its own guide.
- A group uses the characters and soldier units it has given the duty to guide or to scout.
  With none of those, it falls back on its leader; with no leader, the modifier is 0.
- Each candidate offers its effective scouting skill.
  A candidate who comes from the region being crossed adds 2, and one who comes from a habitation in that region adds 1.
  A soldier unit recruited from an estate in the region also adds 2.
- A candidate who is not on scouting duty loses 1.5 in wilderness and 0.5 in civilized land.
  That includes a lone traveler, a leader standing in, and anyone on guiding duty.
- The best candidate is used; a tie is broken at random.

A soldier unit on guiding duty rather than scouting duty gets no bonus for its home region.
Without a skilled guide, a party in the wilderness therefore loses 1.5 categories, which means it takes about 1.7 times as long.
That is the "50% more time without a scout or guide" of the 2005 rules.

<!-- source: Speed_Modifier_from_Guides (cd_SPEED_MODIFIER_FOR_NON_SCOUTING_GUIDE_WILDERNESS = -1.5, _CIVILIZED = -0.5, cd_SPEED_MODIFIER_FROM_GUIDE_IN_HOME_REGION = 2, _FROM_HABITATION_IN_REGION = 1); wilderness = tkey_region.db_wilderness. Scouting duty itself costs the scout -1 (tfix_duty_type). move.html (2005) gives a factor of 1.5. -->

### Day or night

Unless you say otherwise, the engine works out the party's speed both by day and by night and takes the faster; a tie goes to day.
By day, nocturnal members must be carried.
By night, everyone else without night vision loses 2 categories.
The design notes said a single nocturnal member makes the whole group travel by night; the engine compares the two instead.

{{< callout type="warning" >}}
As written, the engine mishandles the night-travel option set to `$NO`.
It gives up before working out the day speed and uses a stale value instead, usually category 0.
The party then moves at a flat 20 km a day whatever the terrain, its members and its load.
`$YES` works as intended: the party travels by night.
Leave the option empty unless you mean to accept this.
{{< /callout >}}

<!-- source: Speed_Calculation loops i_night_travel = -1 (night) To 0 (day), sets standstill = True, then does Exit For on the first period that does not match prefer_night_travel. With $NO it exits at the night pass, so the day copy ttc_temp(0) is never computed and keeps the caller's standstill = False and total_speed (0 from Movement_Main), and is chosen. With $YES the day pass is marked standstill before exiting, so the night result is used. Candidate issue. -->

### Roads

A half-axis with a road gives +1 category, about 1.4 times the speed, to every traveler whose mode pays terrain costs, that is to walkers, sailors and swimmers but not to flyers.
Roads run along half-axes, so the bonus applies only to the part of an area the road actually crosses.
The report says so when the travelers follow a road.
Setting **use roads** to `$NO` gives up the bonus.

The order also has a **pay tolls** option, meant for road tolls.
The 2004 engine stores it but never uses it: there are no road tolls on the open map.

<!-- source: Lowest_Speed (cd_MOVEMENT_COST_MODIFIER_FOR_USING_ROAD = 1, Is_Mode_for_Road = not db_ignore_terrain_costs), Subarea_Location_is_on_Road (tkey_area.dy_roads, one bit per half-axis); paying_tolls is stored in Movement_Main and tdta_movement and read nowhere. move.html (2005) says roads give 1.5. -->

## Terrain

The terrain's movement cost is added to the speed of every traveler that pays terrain costs.
These are the land terrains and their costs, with the factor that cost puts on speed:

| Terrain | Cost | Speed factor |
|---|---|---|
| grassland, wasteland, ice waste, glass waste | 0 | 1 |
| desert, lavaland, gloomy wasteland, crystal forest | −1 | 0.71 |
| forest, hills, mushroom forest | −2 | 0.5 |
| dense forest, forest hills, magic forest, poisonous marsh | −3 | 0.35 |
| jungle, haunted forest, quicksand flats | −4 | 0.25 |
| jungle hills | −5 | 0.18 |
| mountains, marsh, foglands | −6 | 0.125 |
| volcano | −7 | 0.09 |
| alpine heights | −10 | 0.03 |

At sea and on lakes the cost is 0, except reefs (−1) and the misty lake (−10).
The seas with a current have a current of strength 2 in their direction.
The 2005 rules give the same factors for the ten terrains they list, and call them an approximation.

<!-- source: tfix_terrain_type.di_movement_cost, db_current, dy_current_direction, di_current_movement_cost (all currents -2, i.e. +2 with the current); move.html (2005) terrain factors. -->

### Water and land

A traveler on water needs a mode that works there: sailing, swimming or flying.
Anyone without one becomes a passenger, so a party can cross water only if it has ships or other carriers.
On land, sailing and swimming are no use.

Before the travelers cross into a new area, the engine works out their speed there.
If it would be below your minimum speed less 2, or they would stand still, they refuse to go on.
Only if the travelers can make the speed along a coast or river at the point where they would enter is the switch allowed.
This is what stops walkers at the shore.
The report says it would be too hard or foolish to travel further, and the journey ends.

<!-- source: Switch_Area, Switch_Area_Test_Speed (ci_MODIFIER_TO_MIN_SPEED_FOR_AREA_SWITCH = -2; tested only if the new area's terrain differs or its entry point has water); texts 9080/9081 and 9073. -->

Ships are travelers with the sail mode and a **ship type** that limits where they can go: the open sea, along coasts, up navigable rivers and up other rivers.
A ship that cannot go where the route leads becomes a passenger, and the report names the limit, such as "cannot go out into the open sea".
Only sailing has a random element: its speed varies from day to day with the wind.
In an area where landing is impossible, the travelers cannot change between the water's edge and the land unless they can all fly.

<!-- source: Get_Ship_Limitation_Data (tfix_ship_type db_go_open_water, db_go_coast, db_go_navigable_river, db_go_other_river), Ship_Can_Go_Here; Speed_Randomization uses tfix_travel_mode.dn_random_speed_variation, which is 2 for sail and 1 (no variation) for the others; tkey_area.db_landing_possible, texts 9069/9070. -->

### Rivers and coasts

Rivers and coasts run along the edges of an area.
Travelers in boats follow them along the area's edge rather than through its center, and a river counts as lake terrain for speed.
Where a river splits, the **prefer downstream** and **prefer left stream** options choose the arm; with neither set, the choice is random.

For travelers on foot, a river is no obstacle in the 2004 engine.
The design notes planned fords, ferries and bridges, and extra days to cross a river without a ford, but none of this was built: the crossing is marked "to do" and the fords stored in the map are never read.

<!-- source: Movement_Step_Intermediate (river passage choice; random if both prefer options are empty), Move_to_Subarea (edge terrain: gci_TERRAIN_TYPE_FOR_TRAVELING_ON_RIVER = lake), Switch_Area ("river/coastal crossing ### TO DO ###"), Enter_River (empty); tkey_area.dy_fords is loaded but not used for movement. The move reference says both prefer options default to $NO; the code treats an empty option as "no preference". -->

## Weather and the seasons

Each area has a temperature, which depends on its climate zone and the season.
Cold slows everyone, whatever the mode:

| Temperature | Cost |
|---|---|
| cool or warmer | 0 |
| cold | −1 |
| extreme cold | −2 |
| intolerable cold | −4 |

When it is cold or colder, lakes, marshes and rivers freeze over and become ice waste, which can be walked on.

<!-- source: Current_Temperature (trel_climate_zone_x_season, one of 12 seasons in tfix_season), tfix_temperature.di_movement_cost; Get_Area_Data freezes terrain when temperature <= gci_TEMPERATURE_LEVEL_TO_FREEZE_TERRAIN (2 = cold), via tfix_terrain_type.fi_frozen_terrain_type; frozen rivers use gci_TERRAIN_TYPE_FOR_FROZEN_RIVER (ice waste). The design notes used the month; the code uses the season. -->

Each area also has a weather value from 0 (worst) to 1 (best).
Ordinary weather has no effect.
Extreme weather, such as a storm, does: below each mode's threshold, the mode loses speed.

| Mode | Threshold | Penalty |
|---|---|---|
| walk | 0.02 | −4 |
| swim | 0.05 | −4 |
| sail | 0.1 | −6 |
| fly | 0.3 | −8 |

Weather also limits how far travelers can see.

In practice, an area's weather never changed during a game: `New_Current_Weather` was never called, and every area kept its starting weather value.

<!-- source: New_Current_Weather (mstd_terrain_and_area.bas) is never called; comparing all 88,446 tkey_area rows between myr_nm1_2004.sqlite (game 10, simulated through day 360) and myr_nm_2008.sqlite shows 0 differences in dn_current_weather. -->

<!-- source: tfix_travel_mode.dn_bad_weather_threshold and dn_bad_weather_speed_bonus, Set_Terrain_Speed_Bonus; tkey_area.dn_current_weather (0.0 to 0.9 in the 2008 data). The design notes planned a storm penalty of -4 and a storm probability per area (dn_storm_frequency). -->

## Loads and mounts

Everything a party owns has to be carried.

Each person can carry 7 kg for each point of strength without slowing down.
A pack animal or vehicle carries its own capacity: a horse 150 kg, a donkey 100 kg, a cart 300 kg, a horse and wagon 600 kg.
In a group, each group and subgroup pools its load and its carriers.
The load is the party's possessions that cannot move themselves, the passengers and their belongings, and what each walker carries for itself.
Armor in a character's travel equipment counts at half its weight, because it is worn.

If a pool's load is more than its capacity, every carrier in it is overloaded by the same proportion and slows down.
For each full 100% of overload, a walker loses half a category, a swimmer half, a sailor three quarters and a flyer a quarter.
A subgroup that has a load but no carriers stops the whole party.

<!--
source: Transportation_Effect, Overload_Speed_Bonus (-(overload - 1) × tfix_travel_mode.dn_overload_per_speed_penalty: walk 0.5, fly 0.25, sail 0.75, swim 0.5), Carry_Capacity_per_Strength (mstd_character, cn_CARRY_CAPACITY_PER_STRENGTH = 7), tkey_item.dn_carrying_capacity, Character_Self_Carry_Weight_Reduction (gcn_WORN_ARMOR_WEIGHT_FACTOR = 0.5).
Quirk: Group_transport_weight and Character_transport_weight sum tkey_item.dn_weight without multiplying by the amount held, so a hundred rations weigh as much as one. Candidate issue.
The design notes' "control pool" (who can lead animals and slaves) decides only whether controlled items travel by day or by night (Set_Item_Nocturnalness); the passenger pool and leaving members behind were not built.
-->

A character rides if the mount is in the character's own possessions and is set as the mount of their travel equipment.
Before the travelers set out, any character not wearing their travel equipment changes into it, which takes time.
The engine then works out the party's speed twice, once with everyone who can ride riding and once with nobody riding, and takes the faster.
So if the horses would be too heavily loaded to keep up, nobody rides.

<!-- source: Switch_to_Travel_Equipment_TTC (text 9067 if this uses up the day), Load_Character_Mounts (tdta_equipment.fi_mount must be an item the character holds), Transportation_Effect (mounted and unmounted cases; mounted taken if its slowest speed is at least the unmounted one). move.html (2005) says the same. -->

### Minimum speed and forced marches

The **minimum speed** option is a speed category.
Left out, it is −10, about 0.6 km a day.
The engine uses it only to decide whether to enter the next area: the travelers refuse if their speed there would fall more than 2 below it.

The design notes describe much more: forced marches to keep up the minimum, leaving slow members behind up to the group's limit, and carrying the slowest members to speed up the rest.
The 2004 engine marks all of this "to do".
In practice nobody force-marches and nobody is left behind on the road.

<!-- source: gci_ABSOLUTE_MINIMUM_SPEED_TO_TRY_TO_ACHEIVE = -10; Speed_Calculation ("use force march et al to acheive this ### TO DO ###"), Move_to_Subarea_Execute ("leave behind travelers ### TO DO ###"). The move reference's example "humans usually have 2" is the human walking speed. -->

## What travelers notice on the way

### The country

Each new area the travelers enter is described in their report: its coordinates, its terrain and the terrain's appearance text.
When they cross into a new region, the report names it.
The area is also added to the position's map, as the travelers saw it.
How accurate that map is depends on the best charting skill in the party: an unskilled party may miss roads, rivers or coasts, or record ones that aren't there.

<!-- source: Area_Report, Travel_Area_Description, Record_Area_Traversed, Record_Area_Data_Modify (Unopposed_Skill_Test_Prob with charting at levels 1 for roads, 2 for rivers, 3 for coasts; one failure blanks the feature, two or more randomize it). -->

### Towns, estates and dungeons

In each area, the travelers may sight the habitations, estates and dungeons there.
The chance grows with the terrain's sight range, the weather, the party's scouting skill and its size, and shrinks sharply with how well the place is hidden.
Open country such as grassland or desert is easy to search; forest and jungle hide almost everything.
Flyers see much farther.
Sightings are listed in the report and remembered for the position.
Buildings standing in the open are not sighted this way.

<!--
source: Area_Sightings, Area_Sighting_Success.
R = tfix_terrain_type.dn_sight_range × max(dn_current_weather, 0.00001); for total flyers R = 40 on flat terrain, else R × 3.
p = R × h + π R² / side × (1 + 0.5 × scouting) × persons ^ 0.125, where h is the half-axes travelled.
As written h is always 0 (Move_to_Subarea never passes it to Move_to_Subarea_Execute), so only the second term counts.
A place is sighted if Random_Roll < factor × p / (1 + hiddenness)², factor 1.25 habitation, 1 estate (hiddenness = 1 - size), 0.4 dungeon; 0.6 for buildings is defined but buildings are never queried.
-->

### Encounters

The 2005 rules promise that groups meeting on the road act on their standing orders: attack, flee, or try to sneak past.
The design notes go further, with sight ranges, attitudes towards other groups, races and realms, and chases.
None of this is in the 2004 movement code: the places where encounters, terrain hazards and road tolls would go are comments.
Travelers on the road do not meet each other by moving.

<!-- source: Move_to_Subarea ("determine encounters of travelers ... call if encounters(...)" commented out; "determine any effects of terrain on travelers" commented out), Enter_Terrain (empty). Movement.doc "Encounters", "Attitudes", "Chase"; move.html (2005). -->

Terrain still matters at the end of the day.
A party that goes hungry in dry terrain, such as desert, hills or wasteland, suffers worse than one that goes hungry elsewhere, because it also lacks water.

<!-- source: msim_day_end Effects_Of_Supply_Starving (Modules_2008_01_06_00), tfix_terrain_type.db_water_shortage_in_dry_zone. -->

### Getting lost

There is no rule for getting lost.
A party without a good guide is simply slower, as above.

## Knowing the way: move_to

A traveler can only use `move_to` on a target whose location it knows, on the same map.
For a group, the leader and anyone guiding it are asked.
One of them knows the way if:

- the target belongs to the same position, or to a position in the same alliance with information exchange;
- the target is hardly hidden (hiddenness 1 or less) and lies in the region the character comes from;
- the character has knowledge of the hidden place, for a building, dungeon or habitation;
- or the target is not hidden at all and is close enough: 200 km over land, or 500 km for a fleet or a party that can all fly, doubled for a habitation, with 10% random variation.

A target that is an area on the same map is always known, and coordinates given as `"x/y"` always work.
If the travelers are already in the target's area, the order succeeds at once and uses no time.

<!--
source: Knows_How_To_Move_To_Target (cn_KNOWS_MOVE_TARGET_MAX_DISTANCE_LAND = 200, _FLEET = 500, _FLYERS = 500, _HABITATION_FACTOR = 2, _RND_VAR = 0.1, _MAX_HIDDENESS_ORIGIN_KNOWLEDGE = 1); myr_MOVe_To, text 914.
Conflict: the move_to reference (tfix_order help) and a code comment say about 400 km on land and 1000 km at sea; the constants give 200 and 500, or 400 and 1000 for habitations.
Quirk: the "does not know" message (913) uses the group name for a character and the plain name for a group, the wrong way round.
-->

## Into towns and buildings

Travel never takes anyone inside a habitation or building.
`move_to` stops in the open of the target's area.
Entering and leaving are separate orders, each with its own rules and its own cost in time.

### At the town gate

[enter_habitation]({{< relref "/handbook/reference/orders/enter-habitation.md" >}}) takes about half an hour, varying at random, and works through these gates in turn:

{{% steps %}}

### Be in the right place

The character or group must be in the open of the habitation's area: not in another town, a building or a group.

### Reach the town

A town under siege cannot be entered.
A town on an island, or entered by a fleet, must have an open harbor, and every ship pays the harbor fee; some towns pay ships to come instead.
Underwater and underground towns admit only those who can breathe or go there; the rest are left outside.

### The guards

A town in anarchy, or one without guardians, lets anyone in.
Otherwise, if the town has walls and the guards fear the newcomers, they close the gates, and only those exempt from the town's laws may enter.

### Exemptions

Characters and groups can be exempt from the town's laws, its tolls, or both; soldier units never are on their own.

### The town's laws

The guards check, in this order, for known criminals, the diseased, monsters, criminal-looking persons, the heavily armed, foreigners, an unwanted race, heathens, and weapons where weapons are banned.
Each town sets which checks it makes and how watchful its guards are.
Each suspect gets a stealth test against the guards' watchfulness.
Those who fail are turned away, and known criminals may be arrested.
If more of a group is turned away than the group's leave-behind limit allows, the whole group stays outside.

### Tolls

If the town checks imports, the guards charge a toll on the goods brought in, a percentage of the market price set for each kind of goods: arms, food, manufactured goods, raw materials and luxuries.
Travelers hide some goods automatically if they can.
If you offered a bribe smaller than the toll, the best briber tries it; a bad failure gets the party arrested or sent away.

### If entry is refused

Depending on the options, the travelers offer a bribe, try to sneak in, or fight their way in, which is possible only through open gates.
Winning the fight gets them in, with a one in four chance of being wanted for resisting the guards.
A drawn fight keeps them out and makes them wanted.
Losing means running for it or being arrested.

{{% /steps %}}

Members who don't get in form a new group outside.

<!--
source: msim_enter_habitation (Modules_2008_01_12_00): Simulation_Preparation_For_Entering, Proceed_To_Habitation, Is_Easy_Entry, Close_Town_Gates (wall height > 0 and Fear_Felt), Get_Exemption, Create_Law_List, Guards_Watch_For, Create_Toll_List(l_habitation, False) (imports), Must_Pay_For, Can_Pay_Tolls, Hide_Item; cd_ENTER_HABITATION_TIME = 30 minutes of a working day × Random_Variation(2); cd_ENTER_HAB_PROBABILITY_FOR_WARRANT_AFTER_SUCCESSFUL_FIGHT = 0.25.
The order's "pay tolls?", "hide undesirable items?", "hide items to avoid toll payment?" and "fight if arrested?" parameters are passed to Enter_Habitation but never read in its body.
Quirk: in the unwanted-race check the luck comparison is the reverse of every other check (Personal_Luck > probability), so it turns away those who pass. Candidate issue.
Quirk: Must_Pay_For reads rs!dn_raw_luxury_supply_value, a field that does not exist, for luxury goods. Candidate issue.
"Habitation Entry Tests.doc" (2000) is only a worksheet of sample characters for testing how often guards spot criminals; it has no rules.
-->

[exit_habitation]({{< relref "/handbook/reference/orders/exit-habitation.md" >}}) takes about half an hour too, and on the way out the guards charge tolls on exports instead.

### Buildings

[enter_building]({{< relref "/handbook/reference/orders/enter-building.md" >}}) takes about five minutes.
The building must be in the same habitation, or in the same area for a building in the open.
If the travelers are not already standing at it, they first have to find it.
They may enter a building of their own position or of a military ally, and an inn; any other public building is visited instead, and a private building of someone else stays shut.
[exit_building]({{< relref "/handbook/reference/orders/exit-building.md" >}}) takes about ten minutes.

<!-- source: msim_enter_building (Modules_2004_11_25_00): Enter_Building (cd_ENTER_BUILDING_TIME_TO_ENTER = 5 minutes ± 20%, Find_Main when not at the building's location, Visit_Building for public non-lodging buildings), Exit_Building (10 minutes ± 20%). -->

## What the report says

Travel reports are written as a story, with the wording picked at random from several versions:

- On the first day, an opening line such as "It was a fresh, clear morning on the 3rd of Frost moon when the Rat Pack began their travels."
- For each area, a line with the date when it changes, the coordinates and the terrain, such as "On the 3rd of Frost moon they walked through an expanse (12/40) of forest:", followed by the terrain's appearance text.
  At sea it is a captain's log.
- On entering a region: "They had entered a new region, namely …".
- On a road: "They followed a road going east."
- Sightings: "Following habitations were sighted in this area:", with a description of each.

When travel stops, the report says why:

| Text | Reason |
|---|---|
| "… barely enough to get ready for the journey, there was none for traveling left." | Changing into travel equipment used up the day |
| "… could venture no further … lest we enter uncharted territory." | The edge of the map, followed by the map's own boundary text |
| "… it was not possible to land on the rough shore." | Landing is impossible here |
| "… could simply not advance from the spot." / "… is practically standing still." | Speed below the minimum for any movement |
| "… traveling further …wards … would prove to be too difficult …" | The next area would be too slow |
| "… did not manage it into the nearby area …" | The switch into the next area failed |
| "… could not follow your orders to travel etherally …" | Teleporting enforced outside spirit space |
| "… was forced to stop. With strict orders to travel only by foot …" | The enforced mode doesn't work on this terrain |
| "The preferred travel mode … could not be used." | The preferred mode doesn't work; another was used |
| "The … could not go further because such ships …" | A ship's type can't go there |
| "… was bewildered by the order to go in direction …" | A bad digit in the route |

Travel along a coast or river has no text of its own: the 2004 engine prints the placeholder "No coastal travel text yet!" or "No river travel text yet!".

<!-- source: tkey_text ids 9050-9056 (openings), 9057-9066 and 9082 (areas), 9067-9081 (stops), 9083-9084 (roads), 9085 (sightings), 9087-9088 (regions); "Movement Texts.doc" lists 9067-9078 with the same meanings; Travel_Area_Description has the coast and river placeholders. -->

## Where the notes and the code differ

The 2003 design notes describe a fuller system than the engine built.
The port follows the code.

| Design notes | 2004 engine |
|---|---|
| Directions 0 and 9, and illegal edge directions, use special connections between maps | Not built; any digit other than 1-8 is an error, and the map edge stops travel |
| Forced marches and leaving members behind to keep up a minimum speed | Not built; the minimum speed only governs entering the next area |
| Crossing a river without a ford takes extra days; fords, ferries and bridges | Not built; rivers don't hinder walkers |
| Storms cost −4 | Each mode has its own bad-weather threshold and penalty |
| Temperature from the month | Temperature from the season |
| Some modes ignore weather costs | Every mode pays the cold; each has its own storm threshold |
| One nocturnal member makes the group travel by night | Day and night are compared; nocturnals ride by day |
| Organization, operational feints and racial modifiers to speed | Feints and organization not built; racial terrain bonuses built |
| Diagonal movement costs −1 | A diagonal step is longer by √2, which has the same effect |
| Beginning or ending a move costs +2 | Not built |
| Encounters, attitudes and chases at the end of each movement cycle | Not built; only sightings of places |
| Road tolls | Not built |
| A random factor of 10% on the whole journey | Only sailing varies at random |
| Passenger and control pools | Only the transport pool; control decides day or night for controlled items |

<!-- source: Movement.doc (29 Mar 2003) against msim_movement (Modules_2004_11_25_00). -->
