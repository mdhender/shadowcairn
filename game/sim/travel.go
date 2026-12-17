package sim

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"app/game/calendar"
	"app/game/objects"
	"app/game/orders"
)

// Constants of msim_movement, mstd_terrain_and_area and mstd_global_constants.
const (
	speedCategoryBase       = math.Sqrt2 // gcd_SPEED_CATEGORY_BASE
	standardAreaDistance    = 20.0       // gcd_STANDARD_AREA_DISTANCE, km a day at speed category 0
	defaultMinimumSpeed     = -10        // gci_ABSOLUTE_MINIMUM_SPEED_TO_TRY_TO_ACHEIVE
	standstillSpeed         = -14.0      // ci_ABSOLUTE_MINIMUM_SPEED_NECESSARY_FOR_DISPLACEMENT
	areaSwitchSpeedModifier = -2.0       // ci_MODIFIER_TO_MIN_SPEED_FOR_AREA_SWITCH
	minimumAblenessForMove  = 0.01       // cn_MINIMUM_ABLENESS_FOR_MOVE
	roadSpeedBonus          = 1.0        // cd_MOVEMENT_COST_MODIFIER_FOR_USING_ROAD
	fullStealthSpeedPenalty = -2.0       // cd_SPEED_MODIFIER_FOR_FULL_APPLICATION_OF_STEALTH
	sizeModifierBase        = 0.5        // cd_SPEED_MODIFIER_FACTOR_BASE_FOR_SIZE
	guideHomeRegionBonus    = 2.0        // cd_SPEED_MODIFIER_FROM_GUIDE_IN_HOME_REGION
	guideHabitationBonus    = 1.0        // cd_SPEED_MODIFIER_FROM_GUIDE_FROM_HABITATION_IN_REGION
	nonScoutWildernessGuide = -1.5       // cd_SPEED_MODIFIER_FOR_NON_SCOUTING_GUIDE_WILDERNESS
	nonScoutCivilizedGuide  = -0.5       // cd_SPEED_MODIFIER_FOR_NON_SCOUTING_GUIDE_CIVILIZED
	halfAxisLength          = 0.5        // cd_SUBAREA_NONDIAGONAL_HALF_AXIS_LENGTH
	negligibleTraverse      = 0.001      // gcd_NEGLIGIBLE_TRAVERSE_POINT_DISTANCE
	freezingTemperature     = 2          // gci_TEMPERATURE_LEVEL_TO_FREEZE_TERRAIN
	workingHours            = 10.0       // gcn_WORKING_HOURS
	travelHours             = 8.0        // gcn_TRAVEL_HOURS

	SkillLeadership = 18
	dutyTypeScout   = 2
	dutyTypeGuide   = 3
)

// zeroForLog stands in for 0 under a logarithm (cd_ZERO_VALUE_FOR_LOG).
var zeroForLog = math.Pow(speedCategoryBase, 100*standstillSpeed)

func logSpeedBase(x float64) float64 {
	return math.Log(math.Max(x, zeroForLog)) / math.Log(speedCategoryBase)
}

// travelMode is a row of tfix_travel_mode.
type travelMode struct {
	aerial, aquatic, ignoreTerrainCosts  bool
	badWeatherThreshold, badWeatherBonus float64
}

// raceMode is one travel mode of a traveler with its standard speed category.
type raceMode struct {
	mode     int
	standard float64
}

// traveler is one member of a Total_Travel_Combination.
type traveler struct {
	obj          objects.Object
	amount       float64
	race         int64
	modes        []raceMode
	ableness     float64
	constitution float64 // relation to the race's constitution
	hindrance    float64
	stealth      float64
	dutyBonus    float64
}

// travelArea is msim_movement's Area_Data for an area the party crosses.
type travelArea struct {
	AreaInfo
	weather         float64
	temperatureCost float64
	wilderness      bool
	sideKM          float64
}

// party is the travelers that one MOV or MOVT moves (Make_Travel_Character
// and Make_Travel_Group) and the rules they move by.
type party struct {
	mover      objects.Object
	members    []traveler
	leader     int64
	persons    float64
	modes      map[int]travelMode
	terrainFor map[[2]int64]map[int]float64 // race, terrain → mode → bonus
}

// loadParty loads the travelers of a character or group.
//
// SIMPLIFIED: items, mounts and loads do not travel (Transportation_Effect),
// mutations add no travel modes, and soldier units wear no armor
// (Soldier_Unit_Hindrance).
func loadParty(ctx context.Context, db DB, gameID int64, mover objects.Object) (*party, error) {
	p := &party{mover: mover, terrainFor: map[[2]int64]map[int]float64{}}
	var err error
	if p.modes, err = loadTravelModes(ctx, db); err != nil {
		return nil, err
	}

	var persons objects.List
	var groupStealth float64
	switch mover.Type {
	case objects.Character:
		p.leader = mover.ID
		persons = objects.List{mover}
	case objects.Group:
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(leading_character_id, 0), COALESCE(applying_stealth, 0) FROM groups WHERE game_id = ? AND id = ?`,
			gameID, mover.ID).Scan(&p.leader, &groupStealth); err != nil {
			return nil, err
		}
		if persons, err = groupPersons(ctx, db, gameID, mover.ID); err != nil {
			return nil, err
		}
	}
	for _, person := range persons {
		t, err := loadTraveler(ctx, db, gameID, person, groupStealth)
		if err != nil {
			return nil, err
		}
		p.members = append(p.members, t)
		p.persons += t.amount
	}
	return p, nil
}

func loadTravelModes(ctx context.Context, db DB) (map[int]travelMode, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, COALESCE(aerial, 0), COALESCE(aquatic, 0), COALESCE(ignore_terrain_costs, 0),
		COALESCE(bad_weather_threshold, 0), COALESCE(bad_weather_speed_bonus, 0) FROM travel_modes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	modes := map[int]travelMode{}
	for rows.Next() {
		var id int
		var m travelMode
		if err := rows.Scan(&id, &m.aerial, &m.aquatic, &m.ignoreTerrainCosts, &m.badWeatherThreshold, &m.badWeatherBonus); err != nil {
			return nil, err
		}
		modes[id] = m
	}
	return modes, rows.Err()
}

func loadTraveler(ctx context.Context, db DB, gameID int64, person objects.Object, groupStealth float64) (traveler, error) {
	t := traveler{obj: person, amount: 1, constitution: 1, hindrance: 1}
	var footBonus float64
	var err error
	switch person.Type {
	case objects.Character:
		var constitution, raceConstitution, stealth, subgroupStealth float64
		err = db.QueryRowContext(ctx, `
			SELECT COALESCE(c.race_id, 0), COALESCE(c.constitution, 0), COALESCE(r.constitution, ?),
			       COALESCE(c.applying_stealth, 0), COALESCE(g.applying_stealth, 0)
			FROM characters c
			LEFT JOIN races r ON r.game_id = c.game_id AND r.id = c.race_id
			LEFT JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
			WHERE c.game_id = ? AND c.id = ?`, mediumAttribute, gameID, person.ID).
			Scan(&t.race, &constitution, &raceConstitution, &stealth, &subgroupStealth)
		if err != nil {
			return t, err
		}
		t.constitution = constitution / raceConstitution
		t.stealth = max(stealth, subgroupStealth, groupStealth)
		c, err := LoadCharacterState(ctx, db, gameID, person.ID)
		if err != nil {
			return t, err
		}
		t.ableness = ComputeAbleness(c)
		if t.hindrance, err = hindranceFactor(ctx, db, gameID, person.ID); err != nil {
			return t, err
		}
	case objects.SoldierUnit:
		var subgroupStealth float64
		err = db.QueryRowContext(ctx, `
			SELECT COALESCE(su.amount, 0), COALESCE(st.race_id, 0), COALESCE(st.foot_speed_bonus, 0), COALESCE(g.applying_stealth, 0)
			FROM soldier_units su
			LEFT JOIN soldier_types st ON st.game_id = su.game_id AND st.id = su.soldier_type_id
			LEFT JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
			WHERE su.game_id = ? AND su.id = ?`, gameID, person.ID).Scan(&t.amount, &t.race, &footBonus, &subgroupStealth)
		if err != nil {
			return t, err
		}
		t.stealth = max(subgroupStealth, groupStealth)
		if t.ableness, err = soldierUnitAbleness(ctx, db, gameID, person.ID); err != nil {
			return t, err
		}
	}
	if t.dutyBonus, err = dutySpeedBonus(ctx, db, gameID, person); err != nil {
		return t, err
	}
	rows, err := db.QueryContext(ctx, `SELECT travel_mode_id, COALESCE(standard_speed, 0) FROM race_travel_speeds WHERE game_id = ? AND race_id = ? ORDER BY travel_mode_id`, gameID, t.race)
	if err != nil {
		return t, err
	}
	defer rows.Close()
	for rows.Next() {
		var m raceMode
		if err := rows.Scan(&m.mode, &m.standard); err != nil {
			return t, err
		}
		m.standard += footBonus
		t.modes = append(t.modes, m)
	}
	return t, rows.Err()
}

// dutySpeedBonus implements msim_movement.Speed_Modifier_from_Current_Duties:
// the speed bonus of the person's or group's duty plus that of the group it
// is in.
//
// INTENT: legacy reads the duty of group 1 for every group, a hard-coded
// test value; this reads the group's own duty.
func dutySpeedBonus(ctx context.Context, db DB, gameID int64, obj objects.Object) (float64, error) {
	var bonus float64
	var group int64
	var err error
	switch obj.Type {
	case objects.Character:
		err = db.QueryRowContext(ctx, `
			SELECT COALESCE((SELECT COALESCE(t.speed_bonus, 0) FROM character_duties d JOIN duty_types t ON t.id = d.duty_type_id
			                 WHERE d.game_id = c.game_id AND d.character_id = c.id LIMIT 1), 0), COALESCE(c.group_id, 0)
			FROM characters c WHERE c.game_id = ? AND c.id = ?`, gameID, obj.ID).Scan(&bonus, &group)
	case objects.SoldierUnit:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(group_id, 0) FROM soldier_units WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&group)
	case objects.Group:
		err = db.QueryRowContext(ctx, `
			SELECT COALESCE((SELECT COALESCE(t.speed_bonus, 0) FROM group_duties d JOIN duty_types t ON t.id = d.duty_type_id
			                 WHERE d.game_id = g.game_id AND d.group_id = g.id LIMIT 1), 0), COALESCE(g.parent_group_id, 0)
			FROM groups g WHERE g.game_id = ? AND g.id = ?`, gameID, obj.ID).Scan(&bonus, &group)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil || group <= 0 || group == obj.ID && obj.Type == objects.Group {
		return bonus, err
	}
	outer, err := dutySpeedBonus(ctx, db, gameID, objects.New(objects.Group, group))
	return bonus + outer, err
}

// loadTravelArea implements msim_movement.Get_Area_Data: the area's terrain,
// frozen when the season's temperature is cold enough, its weather, and its
// temperature's movement cost.
func loadTravelArea(ctx context.Context, db DB, gameID int64, season int, mapID, x, y int64) (travelArea, error) {
	info, err := LoadArea(ctx, db, gameID, mapID, x, y)
	if err != nil {
		return travelArea{}, err
	}
	a := travelArea{AreaInfo: info}
	temperature := -1
	var frozenType int
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(a.current_weather, 0), COALESCE(r.wilderness, 0), COALESCE(m.area_size, ?),
		       COALESCE(cs.temperature_id, -1), COALESCE(t.movement_cost, 0), COALESCE(tt.frozen_terrain_type_id, 0)
		FROM areas a
		LEFT JOIN regions r ON r.game_id = a.game_id AND r.id = a.region_id
		LEFT JOIN maps m ON m.game_id = a.game_id AND m.id = a.map_id
		LEFT JOIN climate_zone_x_seasons cs ON cs.game_id = a.game_id AND cs.climate_zone_id = a.climate_zone_id AND cs.season_id = ?
		LEFT JOIN temperatures t ON t.id = cs.temperature_id
		LEFT JOIN terrain_types tt ON tt.id = a.terrain_type_id
		WHERE a.game_id = ? AND a.map_id = ? AND a.x_coord_id = ? AND a.y_coord_id = ?`,
		standardAreaDistance, season, gameID, mapID, x, y).
		Scan(&a.weather, &a.wilderness, &a.sideKM, &temperature, &a.temperatureCost, &frozenType)
	if err != nil {
		return travelArea{}, err
	}
	if temperature >= 0 && temperature <= freezingTemperature && frozenType > 0 {
		err = db.QueryRowContext(ctx, `SELECT id, COALESCE(terrain_type_category_id, 1), COALESCE(movement_cost, 0) FROM terrain_types WHERE id = ?`, frozenType).
			Scan(&a.TerrainTypeID, &a.TerrainCategoryID, &a.MovementCost)
	}
	return a, err
}

// terrainBonus returns a race's terrain speed bonuses by travel mode
// (Set_Terrain_Speed_Bonus_for_Race).
func (p *party) terrainBonus(ctx context.Context, db DB, gameID, race int64, terrain int) (map[int]float64, error) {
	key := [2]int64{race, int64(terrain)}
	if b, ok := p.terrainFor[key]; ok {
		return b, nil
	}
	rows, err := db.QueryContext(ctx, `SELECT travel_mode_id, COALESCE(speed_bonus, 0) FROM race_terrain_speed_bonuses WHERE game_id = ? AND race_id = ? AND terrain_type_id = ?`, gameID, race, terrain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	b := map[int]float64{}
	for rows.Next() {
		var mode int
		var bonus float64
		if err := rows.Scan(&mode, &bonus); err != nil {
			return nil, err
		}
		b[mode] = bonus
	}
	p.terrainFor[key] = b
	return b, rows.Err()
}

// speed implements msim_movement.Speed_Calculation for crossing area a along
// halfAxis (0 for the center): the speed category of the slowest traveler
// who is not a passenger, with roads, the group's size and its guide. It
// reports standstill when no one can move or the party is slower than
// standstillSpeed.
//
// SIMPLIFIED: the party always travels by day, since no traveler is
// nocturnal or sees at night yet, and items never set the pace.
func (p *party) speed(ctx context.Context, db DB, gameID int64, a travelArea, halfAxis int, useRoads bool) (float64, bool, error) {
	water := !a.IsLand()
	onRoad := halfAxis > 0 && a.HasRoad(halfAxis)
	slowest, moving := 0.0, false
	for _, t := range p.members {
		if t.ableness < minimumAblenessForMove {
			continue
		}
		bonuses, err := p.terrainBonus(ctx, db, gameID, t.race, a.TerrainTypeID)
		if err != nil {
			return 0, true, err
		}
		best, mode := standstillSpeed-1, -1
		for _, m := range t.modes {
			tm := p.modes[m.mode]
			if water && !tm.aquatic && !tm.aerial || !water && tm.aquatic && !tm.aerial {
				continue
			}
			s := m.standard + bonuses[m.mode] + a.temperatureCost
			if !tm.ignoreTerrainCosts {
				s += float64(a.MovementCost)
			}
			if a.weather < tm.badWeatherThreshold {
				s += tm.badWeatherBonus
			}
			if s > best {
				best, mode = s, m.mode
			}
		}
		if mode < 0 {
			continue
		}
		s := best + logSpeedBase(t.ableness) + min(max(math.Abs(t.stealth), 0), 1)*fullStealthSpeedPenalty + t.dutyBonus
		switch t.obj.Type {
		case objects.Character:
			s += logSpeedBase(t.constitution) + logSpeedBase(t.hindrance)
		case objects.SoldierUnit:
			s += logSpeedBase(t.hindrance)
		}
		if onRoad && useRoads && !p.modes[mode].ignoreTerrainCosts {
			s += roadSpeedBonus
		}
		if !moving || s < slowest {
			slowest, moving = s, true
		}
	}
	if !moving {
		return standstillSpeed - 1, true, nil
	}
	size, err := p.sizeModifier(ctx, db, gameID)
	if err != nil {
		return 0, true, err
	}
	guide, err := p.guideModifier(ctx, db, gameID, a)
	if err != nil {
		return 0, true, err
	}
	total := slowest + size + guide
	return total, total < standstillSpeed, nil
}

func (p *party) member(obj objects.Object) (traveler, bool) {
	for _, t := range p.members {
		if t.obj == obj {
			return t, true
		}
	}
	return traveler{}, false
}

// sizeModifier implements Speed_Modifier_for_Leadership_and_Size: a group of
// more than one person slows by log10 of its size, less so under a leader
// with leadership and tactics.
func (p *party) sizeModifier(ctx context.Context, db DB, gameID int64) (float64, error) {
	if p.mover.Type == objects.Character || p.persons <= 1 {
		return 0, nil
	}
	skill := 0.0
	if leader, ok := p.member(objects.New(objects.Character, p.leader)); ok && p.leader > 0 && leader.ableness > 0 {
		for _, id := range []int{SkillLeadership, SkillTactics} {
			level, err := EffectiveSkillLevel(ctx, db, gameID, p.leader, id)
			if err != nil {
				return 0, err
			}
			skill += AttributeEffectFactor(level)
		}
	}
	return -math.Log10(p.persons) / (sizeModifierBase + skill), nil
}

// guideModifier implements Speed_Modifier_from_Guides: the best scouting
// skill among the party's guides and scouts, or its leader when it has
// none, adjusted for where the guide comes from and whether it scouts.
func (p *party) guideModifier(ctx context.Context, db DB, gameID int64, a travelArea) (float64, error) {
	var guides, scouts objects.List
	if p.mover.Type == objects.Character || p.persons <= 1 {
		for _, t := range p.members {
			if t.obj.Type == objects.Character {
				guides = objects.List{t.obj}
				break
			}
		}
	} else {
		var err error
		if scouts, err = dutyPersons(ctx, db, gameID, p.mover.ID, dutyTypeScout); err != nil {
			return 0, err
		}
		if guides, err = dutyPersons(ctx, db, gameID, p.mover.ID, dutyTypeGuide); err != nil {
			return 0, err
		}
		guides = append(guides, scouts...)
		if len(guides) == 0 && p.leader > 0 {
			if _, ok := p.member(objects.New(objects.Character, p.leader)); ok {
				guides = objects.List{objects.New(objects.Character, p.leader)}
			}
		}
	}
	best, found := 0.0, false
	for _, g := range guides {
		if _, ok := p.member(g); !ok {
			continue
		}
		var skill float64
		var err error
		switch g.Type {
		case objects.Character:
			skill, err = EffectiveSkillLevel(ctx, db, gameID, g.ID, SkillScouting)
		case objects.SoldierUnit:
			skill, err = soldierUnitEffSkillLevel(ctx, db, gameID, g.ID, SkillScouting)
		}
		if err != nil {
			return 0, err
		}
		scout := false
		for _, s := range scouts {
			scout = scout || s == g
		}
		if g.Type == objects.Character || scout {
			bonus, err := originBonus(ctx, db, gameID, g, a.RegionID)
			if err != nil {
				return 0, err
			}
			skill += bonus
		}
		if !scout {
			if a.wilderness {
				skill += nonScoutWildernessGuide
			} else {
				skill += nonScoutCivilizedGuide
			}
		}
		if !found || skill > best {
			best, found = skill, true
		}
	}
	return best, nil
}

// originBonus is a guide's bonus for coming from the region it guides in.
func originBonus(ctx context.Context, db DB, gameID int64, guide objects.Object, region int64) (float64, error) {
	origin, err := originOf(ctx, db, gameID, guide)
	if err != nil {
		return 0, err
	}
	switch origin.Type {
	case objects.Region:
		if origin.ID == region {
			return guideHomeRegionBonus, nil
		}
	case objects.Estate, objects.Habitation:
		home, err := regionOf(ctx, db, gameID, origin)
		if err != nil || home != region {
			return 0, err
		}
		if origin.Type == objects.Estate {
			return guideHomeRegionBonus, nil
		}
		return guideHabitationBonus, nil
	}
	return 0, nil
}

// dutyPersons implements Doing_Duty_For for a group: the persons of every
// group and every character on that duty for it.
func dutyPersons(ctx context.Context, db DB, gameID, groupID int64, duty int) (objects.List, error) {
	onDuty, err := func() (objects.List, error) {
		rows, err := db.QueryContext(ctx, `
			SELECT ?, group_id FROM group_duties WHERE game_id = ? AND group_id > 0 AND duty_type_id = ? AND target_group_id = ?
			UNION ALL
			SELECT ?, character_id FROM character_duties WHERE game_id = ? AND character_id > 0 AND duty_type_id = ? AND target_group_id = ?`,
			objects.Group, gameID, duty, groupID, objects.Character, gameID, duty, groupID)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var list objects.List
		for rows.Next() {
			var o objects.Object
			if err := rows.Scan(&o.Type, &o.ID); err != nil {
				return nil, err
			}
			list = append(list, o)
		}
		return list, rows.Err()
	}()
	if err != nil {
		return nil, err
	}
	var out objects.List
	for _, o := range onDuty {
		persons, err := objects.Persons(ctx, db, gameID, o)
		if err != nil {
			return nil, err
		}
		out = append(out, persons...)
	}
	return out, nil
}

// subareaHalfAxisLength implements Subarea_Half_Axis_Length off the edge.
func subareaHalfAxisLength(halfAxis int) float64 {
	if halfAxis%2 == 0 {
		return math.Sqrt2 * halfAxisLength
	}
	return halfAxisLength
}

// journey is the state Movement_Main carries from step to step.
//
// SIMPLIFIED: the party never travels along an area's edge, so rivers and
// coasts neither carry nor stop it, ships and currents do not move it, the
// order's travel mode, night and stream preferences are ignored, and it
// does not see what it passes (Area_Sightings).
type journey struct {
	party    *party
	gameID   int64
	season   int
	area     travelArea
	halfAxis int
	traverse float64
	daysLeft float64
	minSpeed float64
	useRoads bool
	entered  int
	speed    float64
	userErr  string
}

const (
	stepDone = iota
	stepStopped
	stepUserError
)

// walk moves the party along halfAxis from traverse point from to to. When
// time runs out it stops partway (Move_to_Subarea_Execute).
//
// INTENT: legacy works out whether the party is on a road only when the
// terrain changes, so the second half-axis of a step takes the first one's
// road. Each half-axis here has its own.
func (j *journey) walk(ctx context.Context, db DB, halfAxis int, from, to float64) (bool, error) {
	speed, standstill, err := j.party.speed(ctx, db, j.gameID, j.area, halfAxis, j.useRoads)
	if err != nil || standstill {
		return false, err
	}
	j.speed = speed
	km := math.Abs(to-from) * subareaHalfAxisLength(halfAxis) * j.area.sideKM
	days := km / (math.Pow(speedCategoryBase, speed) * standardAreaDistance)
	if days <= j.daysLeft {
		j.daysLeft -= days
		j.halfAxis, j.traverse = halfAxis, to
		if to == 0 {
			j.halfAxis = 1
		}
		return true, nil
	}
	j.halfAxis, j.traverse = halfAxis, from+j.daysLeft/days*(to-from)
	j.daysLeft = 0
	return false, nil
}

// step implements Movement_Step_Intermediate: walk to the edge of the area
// in direction dir and switch into the next area.
func (j *journey) step(ctx context.Context, db DB, dir int) (int, error) {
	nx, ny := NeighborCoords(j.area.X, j.area.Y, dir)
	next, err := loadTravelArea(ctx, db, j.gameID, j.season, j.area.MapID, nx, ny)
	if errors.Is(err, sql.ErrNoRows) {
		j.userErr = "reached the edge of the map"
		return stepUserError, nil
	}
	if err != nil {
		return stepStopped, err
	}
	if j.traverse > negligibleTraverse && j.halfAxis != dir {
		if ok, err := j.walk(ctx, db, j.halfAxis, j.traverse, 0); err != nil || !ok {
			return stepStopped, err
		}
	}
	start := 0.0
	if j.halfAxis == dir {
		start = j.traverse
	}
	if ok, err := j.walk(ctx, db, dir, start, 1); err != nil || !ok {
		return stepStopped, err
	}
	if next.TerrainTypeID != j.area.TerrainTypeID {
		speed, standstill, err := j.party.speed(ctx, db, j.gameID, next, 0, j.useRoads)
		if err != nil {
			return stepStopped, err
		}
		if standstill || speed < j.minSpeed+areaSwitchSpeedModifier {
			j.userErr = "travel into the next area would be too slow"
			return stepUserError, nil
		}
	}
	j.area = next
	j.halfAxis, j.traverse = OppositeDirection(dir), 1
	j.entered++
	return stepDone, nil
}

// travelMain implements msim_movement.Movement_Main for land travel: it
// takes the steps (digits 1–8) one by one, then walks to the center of the
// last area. It returns the steps not taken and the order's status: Begun
// when time runs out, Half successful or Unsuccessful when the party stops
// for another reason.
func (j *journey) travelMain(ctx context.Context, db DB, steps string) (string, int, error) {
	todays := len(steps)
	for {
		if steps == "" {
			if j.traverse <= negligibleTraverse {
				return "", orders.StatusSuccessful, nil
			}
			ok, err := j.walk(ctx, db, j.halfAxis, j.traverse, 0)
			if err != nil {
				return steps, orders.StatusSystemError, err
			}
			if ok {
				return "", orders.StatusSuccessful, nil
			}
		} else {
			dir := int(steps[0] - '0')
			if dir < DirNorth || dir > DirNorthWest {
				j.userErr = "wrong move direction"
				return steps, orders.StatusUserError, nil
			}
			result, err := j.step(ctx, db, dir)
			if err != nil {
				return steps, orders.StatusSystemError, err
			}
			if result == stepUserError {
				return steps, orders.StatusUserError, nil
			}
			if result == stepDone {
				steps = steps[1:]
				continue
			}
		}
		switch {
		case j.daysLeft <= 0:
			return steps, orders.StatusBegun, nil
		case len(steps) < todays:
			return steps, orders.StatusHalfSuccessful, nil
		}
		return steps, orders.StatusUnsuccessful, nil
	}
}

// drawLineSteps implements mstd_math.Draw_Line_Algorithm and
// Cvt_Draw_Line_Array_To_Steps: the steps of a Bresenham line between two
// areas.
func drawLineSteps(x1, y1, x2, y2 int64) string {
	dx, dy := abs64(x2-x1), abs64(y2-y1)
	xinc1, xinc2, yinc1, yinc2 := int64(1), int64(1), int64(1), int64(1)
	if x2 < x1 {
		xinc1, xinc2 = -1, -1
	}
	if y2 < y1 {
		yinc1, yinc2 = -1, -1
	}
	var den, num, add, n int64
	if dx >= dy {
		xinc1, yinc2 = 0, 0
		den, add, n = dx, dy, dx
	} else {
		xinc2, yinc1 = 0, 0
		den, add, n = dy, dx, dy
	}
	// VBA rounds den/2 half to even when it stores it in a Long.
	num = int64(math.RoundToEven(float64(den) / 2))
	steps := make([]byte, 0, n)
	x, y := x1, y1
	for range n {
		px, py := x, y
		num += add
		if num >= den {
			num -= den
			x += xinc1
			y += yinc1
		}
		x += xinc2
		y += yinc2
		steps = append(steps, byte('0'+DirectionTowards(px, py, x, y)))
	}
	return string(steps)
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func seasonOf(ctx context.Context, db DB, gameID int64, day int) (int, error) {
	cal, err := calendar.LoadForGame(ctx, db, gameID)
	if err != nil {
		return 0, err
	}
	return cal.SeasonOf(day), nil
}
