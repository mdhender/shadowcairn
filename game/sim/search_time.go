package sim

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"math/bits"

	"app/game/objects"
	"app/game/random"
)

// Constants of msim_find for Time_Used_For_Searching,
// Total_Time_Used_For_Searching and Time_Searching_Modifier, in days.
const (
	searchNearlyTrivialTime    = 5.0 / 1440  // cd_TIME_FOR_NEARLY_TRIVIAL_CASES
	searchTimePerInhabitant    = 1.0 / 86400 // cd_TIME_CONST_PER_INHABITANT
	searchTimePublicBuilding   = 1.0 / 86400 // cd_TIME_CONST_FOR_PUBLIC_BUILDINGS
	searchTimePrivateBuilding  = 5.0 / 86400
	searchTimeArea             = 1.0   // cd_TIME_CONST_FOR_AREA
	searchDungeonTimeModifier  = 0.004 // cd_MODIFIER_TIME_DUNGEON
	searchDungeonRoomExponent  = 1.4   // cd_EXPONENT_TIME_PER_DUNGEON_ROOM
	searchParentPlaceKnownTime = 0.333 // cd_MODIFIER_TIME_IF_PARENT_PLACE_IS_KNOWN
	searchFlyingModifier       = 10.0  // cd_MODIFIER_SEARCHING_TIME_FLYING
	// cd_FACTOR_METERS_PER_SECOND_TO_KILOMETERS_PER_DAY: a third of a
	// 10-hour work day's seconds, in kilometers.
	metersPerSecondToKmPerDay = 10 * 3600 / 1000.0 / 3
	minimumDisplacementSpeed  = -14 // ci_ABSOLUTE_MINIMUM_SPEED_NECESSARY_FOR_DISPLACEMENT
	maxBodyZones              = 20  // ci_MAX_BODY_ZONES
)

// searchTime is how long a search takes in days, split as Find_Main splits
// it: in the open, where flyers search faster, and closed in.
type searchTime struct {
	open, closed float64
}

// subPlaceQueries select the candidates for the places of each type that
// Total_Time_Used_For_Searching looks into inside a location of a type.
var subPlaceQueries = map[objects.Type][]struct {
	typ   objects.Type
	query string
}{
	objects.Area: {
		{objects.Estate, `SELECT id FROM estates WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`},
		{objects.Building, `SELECT id FROM buildings WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`},
		{objects.Habitation, `SELECT id FROM habitations WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`},
		{objects.Dungeon, `SELECT id FROM dungeons WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`},
		{objects.Group, `SELECT id FROM groups WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`},
	},
	objects.Habitation: {
		{objects.Dungeon, `SELECT id FROM dungeons WHERE game_id = ? AND habitation_id = ?`},
		{objects.Group, `SELECT id FROM groups WHERE game_id = ? AND habitation_id = ?`},
		{objects.Building, `SELECT id FROM buildings WHERE game_id = ? AND habitation_id = ?`},
	},
	objects.Estate: {{objects.Building, `SELECT id FROM buildings WHERE game_id = ? AND estate_id = ?`}},
	objects.Building: {
		{objects.Group, `SELECT id FROM groups WHERE game_id = ? AND building_id = ?`},
		{objects.Dungeon, `SELECT id FROM dungeons WHERE game_id = ? AND building_id = ?`},
	},
	objects.Dungeon: {{objects.Group, `SELECT id FROM groups WHERE game_id = ? AND dungeon_id = ?`}},
	objects.Group:   {{objects.Group, `SELECT id FROM groups WHERE game_id = ? AND parent_group_id = ?`}},
}

// canBeInside is Total_Time_Used_For_Searching's b_can_be_inside: whether a
// target of type sought can lie inside a place of type place.
func canBeInside(place, sought objects.Type) bool {
	switch place {
	case objects.Habitation:
		return sought != objects.Estate
	case objects.Estate:
		return sought != objects.Habitation
	case objects.Building:
		return sought == objects.Dungeon || isPerson(objects.Object{Type: sought})
	}
	return isPerson(objects.Object{Type: sought})
}

// totalSearchTime implements msim_find.Total_Time_Used_For_Searching: the
// time to search location itself, plus that of each place inside it the
// target could be in and inside lets the searchers look into.
func totalSearchTime(ctx context.Context, db DB, gameID int64, searching, sought, location objects.Object, inside searchInside) (searchTime, error) {
	if location.Equal(sought) {
		return searchTime{closed: searchNearlyTrivialTime}, nil
	}
	total, err := searchTimeOf(ctx, db, gameID, searching, location)
	if err != nil {
		return searchTime{}, err
	}
	args := []any{gameID, location.ID}
	if location.Type == objects.Area {
		args = append(args, location.ID2, location.ID3)
	}
	for _, sub := range subPlaceQueries[location.Type] {
		if !inside.allows(sub.typ) || !canBeInside(sub.typ, sought.Type) {
			continue
		}
		ids, err := queryIDs(ctx, db, sub.query, args...)
		if err != nil {
			return searchTime{}, err
		}
		for _, id := range ids {
			place := objects.New(sub.typ, id)
			// The port's rows can name more than one place, so a
			// candidate counts only where locationOf puts it: in
			// location, or on any level of it.
			around, err := locationOf(ctx, db, gameID, place)
			if err != nil {
				return searchTime{}, err
			}
			if around.Type == objects.Dungeon && location.Type == objects.Dungeon {
				around.ID2 = location.ID2
			}
			if !around.Equal(location) {
				continue
			}
			c, _, err := trivialFindCase(ctx, db, gameID, searching, place, inside)
			if err != nil {
				return searchTime{}, err
			}
			var t searchTime
			switch c {
			case findNotGiven, findParentPlaceKnown:
				if t, err = totalSearchTime(ctx, db, gameID, searching, sought, place, inside); err != nil {
					return searchTime{}, err
				}
				if c == findParentPlaceKnown {
					t.open *= searchParentPlaceKnownTime
					t.closed *= searchParentPlaceKnownTime
				}
			case findFound:
				t.closed = searchNearlyTrivialTime
			}
			total.open += t.open
			total.closed += t.closed
		}
	}
	return total, nil
}

// searchTimeOf implements msim_find.Time_Used_For_Searching: the time to
// search place itself. An area takes its size squared against the sight
// range, the weather and the searchers' best walking speed; other places
// take time by their size, rooms or people. Every search of a closed place
// takes at least a few minutes.
func searchTimeOf(ctx context.Context, db DB, gameID int64, searching, place objects.Object) (searchTime, error) {
	var t searchTime
	var err error
	switch place.Type {
	case objects.Area:
		t.open, err = areaSearchTime(ctx, db, gameID, searching, place)
	case objects.Building:
		err = db.QueryRowContext(ctx, `
			SELECT COALESCE(t.area_of_site, 0) * CASE WHEN COALESCE(t.public, 0) <> 0 THEN ? ELSE ? END
			FROM buildings b JOIN building_types t ON t.id = b.building_type_id WHERE b.game_id = ? AND b.id = ?`,
			searchTimePublicBuilding, searchTimePrivateBuilding, gameID, place.ID).Scan(&t.closed)
	case objects.Dungeon:
		t.closed, err = dungeonSearchTime(ctx, db, gameID, place.ID)
	case objects.Habitation:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(inhabitants, 0) FROM habitations WHERE game_id = ? AND id = ?`, gameID, place.ID).Scan(&t.closed)
		t.closed *= searchTimePerInhabitant
	case objects.Group, objects.Character, objects.SoldierUnit:
		persons := objects.List{place}
		if place.Type == objects.Group {
			if persons, err = groupPersons(ctx, db, gameID, place.ID); err != nil {
				return t, err
			}
		}
		var n float64
		n, err = personCount(ctx, db, gameID, persons)
		t.closed = n * searchTimePerInhabitant
	case objects.Estate:
		t.open = searchNearlyTrivialTime
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return searchTime{}, err
	}
	if t.open == 0 {
		t.closed = math.Max(t.closed, searchNearlyTrivialTime)
	}
	return t, nil
}

// areaSearchTime is Time_Used_For_Searching's time to search an area in the
// open: its size squared over the area in sight and the distance the
// fastest able searcher walks.
func areaSearchTime(ctx context.Context, db DB, gameID int64, searching, area objects.Object) (float64, error) {
	persons, err := ablePersons(ctx, db, gameID, searching)
	if err != nil {
		return 0, err
	}
	var speed float64
	for _, p := range persons {
		s, err := walkingSpeed(ctx, db, gameID, p)
		if err != nil {
			return 0, err
		}
		speed = math.Max(speed, s)
	}
	var size, sight, weather float64
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(m.area_size, 0), COALESCE(t.sight_range, 0), COALESCE(a.current_weather, 0)
		FROM areas a JOIN maps m ON m.game_id = a.game_id AND m.id = a.map_id JOIN terrain_types t ON t.id = a.terrain_type_id
		WHERE a.game_id = ? AND a.map_id = ? AND a.x_coord_id = ? AND a.y_coord_id = ?`,
		gameID, area.ID, area.ID2, area.ID3).Scan(&size, &sight, &weather)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if speed == 0 {
		// INTENT: legacy divides by zero here and keeps the size squared
		// as the time. Searchers who cannot walk never finish an area.
		return math.Inf(1), nil
	}
	view := math.Sqrt(math.Pi * sight * sight * math.Max(weather, 0.0001))
	return size * size / (view * speed * metersPerSecondToKmPerDay) * searchTimeArea, nil
}

// dungeonSearchTime is Time_Used_For_Searching's time to search a dungeon:
// its rooms to the power 1.4 over its entries.
//
// INTENT: legacy joins the levels with the area, building and habitation
// entry rows in one query, so it multiplies the rooms by the rows and
// counts the exits with the entries. The port sums each level's rooms once
// and counts the rows marked as entries.
func dungeonSearchTime(ctx context.Context, db DB, gameID, dungeonID int64) (float64, error) {
	var nodes, entries float64
	err := db.QueryRowContext(ctx, `
		SELECT (SELECT COALESCE(SUM(t.nodes), 0) FROM dungeon_levels l JOIN dungeon_level_types t ON t.id = l.level_type_id
		        WHERE l.game_id = ? AND l.dungeon_id = ?),
		       (SELECT COUNT(*) FROM dungeon_level_x_areas WHERE game_id = ? AND dungeon_id = ? AND COALESCE(entry, 0) <> 0)
		     + (SELECT COUNT(*) FROM dungeon_level_x_buildings WHERE game_id = ? AND dungeon_id = ? AND COALESCE(entry, 0) <> 0)
		     + (SELECT COUNT(*) FROM dungeon_level_x_habitations WHERE game_id = ? AND dungeon_id = ? AND COALESCE(entry, 0) <> 0)`,
		gameID, dungeonID, gameID, dungeonID, gameID, dungeonID, gameID, dungeonID).Scan(&nodes, &entries)
	if err != nil {
		return 0, err
	}
	return math.Pow(nodes, searchDungeonRoomExponent) / math.Max(entries, 0.001) * searchDungeonTimeModifier, nil
}

// ablePersons implements Check_For_Ableness on the persons of obj: its
// characters who are neither hospitalized nor imprisoned, and its soldier
// units holding no prisoners.
func ablePersons(ctx context.Context, db DB, gameID int64, obj objects.Object) (objects.List, error) {
	persons := objects.List{obj}
	if obj.Type == objects.Group {
		var err error
		if persons, err = groupPersons(ctx, db, gameID, obj.ID); err != nil {
			return nil, err
		}
	}
	var able objects.List
	for _, p := range persons {
		query := `SELECT COALESCE(hospitalized, 0) = 0 AND COALESCE(imprisoned, 0) = 0 FROM characters WHERE game_id = ? AND id = ?`
		switch p.Type {
		case objects.SoldierUnit:
			query = `SELECT COALESCE(prisoners, 0) = 0 FROM soldier_units WHERE game_id = ? AND id = ?`
		case objects.Character:
		default:
			continue
		}
		var ok bool
		err := db.QueryRowContext(ctx, query, gameID, p.ID).Scan(&ok)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if ok {
			able = append(able, p)
		}
	}
	return able, nil
}

// walkingSpeed implements mstd_character.Calc_Walking_Speed as
// Time_Used_For_Searching calls it: √(quickness × ableness × hindrance) for
// a character, √(quickness × ableness) for a soldier unit's race.
//
// SIMPLIFIED: a character's encumbrance factor is taken as 1; the port has
// no carry capacity yet.
func walkingSpeed(ctx context.Context, db DB, gameID int64, person objects.Object) (float64, error) {
	var quickness float64
	switch person.Type {
	case objects.Character:
		err := db.QueryRowContext(ctx, `SELECT COALESCE(quickness, ?) FROM characters WHERE game_id = ? AND id = ?`, mediumAttribute, gameID, person.ID).Scan(&quickness)
		if err != nil {
			return 0, err
		}
		ableness, err := CurrentAbleness(ctx, db, gameID, person.ID)
		if err != nil {
			return 0, err
		}
		hindrance, err := hindranceFactor(ctx, db, gameID, person.ID)
		return math.Sqrt(quickness * ableness * hindrance), err
	case objects.SoldierUnit:
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(r.quickness, ?) FROM soldier_units su
			JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
			JOIN races r ON r.game_id = t.game_id AND r.id = t.race_id
			WHERE su.game_id = ? AND su.id = ?`, mediumAttribute, gameID, person.ID).Scan(&quickness)
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		ableness, err := soldierUnitAbleness(ctx, db, gameID, person.ID)
		return math.Sqrt(quickness * ableness), err
	}
	return 0, nil
}

// hindranceFactor implements mstd_character.Current_Hindrance_Factor: each
// body zone is hindered by the armor of the current equipment that the
// character owns and that covers it, and the zones count by their
// weighting. In spirit space nothing hinders.
func hindranceFactor(ctx context.Context, db DB, gameID, charID int64) (float64, error) {
	spirit, err := inSpiritSpace(ctx, db, gameID, objects.New(objects.Character, charID))
	if err != nil || spirit {
		return 1, err
	}
	owned, err := possessions(ctx, db, `SELECT item_id, COALESCE(amount, 0) + COALESCE(fraction, 0) FROM character_x_items WHERE game_id = ? AND character_id = ? AND item_id > 0`, gameID, charID)
	if err != nil || len(owned) == 0 {
		return 1, err
	}
	left := map[int64]float64{}
	for _, p := range owned {
		if _, ok := left[p.item]; !ok {
			left[p.item] = p.amount
		}
	}
	rows, err := db.QueryContext(ctx, `
		SELECT w.item_id, COALESCE(w.amount, 0), COALESCE(w.body_zone_id, 0), COALESCE(a.hindrance_factor, 1)
		FROM characters c
		JOIN equipment_x_item_worns w ON w.game_id = c.game_id AND w.equipment_id = c.current_equipment_id
		JOIN items i ON i.game_id = w.game_id AND i.id = w.item_id
		JOIN armor_types a ON a.id = i.armor_hindrance_type_id
		WHERE c.game_id = ? AND c.id = ? AND i.armor_hindrance_type_id > 0
		ORDER BY w.item_id`, gameID, charID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var zones [maxBodyZones]float64
	for i := range zones {
		zones[i] = 1
	}
	for rows.Next() {
		var item, zone int64
		var worn, hindrance float64
		if err := rows.Scan(&item, &worn, &zone, &hindrance); err != nil {
			return 0, err
		}
		have, ok := left[item]
		if !ok {
			continue
		}
		n := math.Min(worn, math.Floor(have))
		left[item] = math.Max(0, have-worn)
		if n <= 0 {
			continue
		}
		for i := range zones {
			if zone&(1<<i) != 0 {
				zones[i] *= math.Pow(hindrance, n)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	weights, err := possessions(ctx, db, `SELECT id, COALESCE(hindrance_weighting, 0) FROM body_zones WHERE COALESCE(combined, 0) = 0 AND id > 0`)
	if err != nil {
		return 0, err
	}
	var factor float64
	for _, w := range weights {
		if i := bits.TrailingZeros64(uint64(w.item)); i < maxBodyZones {
			factor += zones[i] * w.amount
		}
	}
	if factor == 0 {
		return 1, nil
	}
	return random.Round(factor, 6), nil
}

// searchTimeModifier implements msim_find.Time_Searching_Modifier for able
// characters and soldier units: how many searchers' worth of time they
// give, each lowered by a mental handicap, and with flying ten times as
// much where that counts.
func searchTimeModifier(ctx context.Context, db DB, gameID int64, persons objects.List, flying bool) (float64, error) {
	var sum float64
	for _, p := range persons {
		var intelligence float64
		var err error
		switch p.Type {
		case objects.Character:
			err = db.QueryRowContext(ctx, `SELECT COALESCE(intelligence, ?) FROM characters WHERE game_id = ? AND id = ?`, mediumAttribute, gameID, p.ID).Scan(&intelligence)
		case objects.SoldierUnit:
			err = db.QueryRowContext(ctx, `
				SELECT COALESCE(r.intelligence, ?) FROM soldier_units su
				JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
				JOIN races r ON r.game_id = t.game_id AND r.id = t.race_id
				WHERE su.game_id = ? AND su.id = ?`, mediumAttribute, gameID, p.ID).Scan(&intelligence)
		default:
			continue
		}
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		d := mentalHandicapFactor(intelligence, mediumAttribute)
		if flying {
			fly, err := canFly(ctx, db, gameID, p)
			if err != nil {
				return 0, err
			}
			if fly {
				d *= searchFlyingModifier
			}
		}
		sum += d
	}
	return sum, nil
}

// canFly implements msim_movement.Can_Fly for one character or soldier
// unit: its race or mutation has an aerial or ethereal travel speed.
//
// SIMPLIFIED: legacy runs the whole travel mode selection, so items, mounts,
// encumbrance, the terrain and the weather also decide whether someone
// flies. The port has no travel mode selection yet.
func canFly(ctx context.Context, db DB, gameID int64, person objects.Object) (bool, error) {
	var fly bool
	var err error
	switch person.Type {
	case objects.Character:
		err = db.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM characters c JOIN race_travel_speeds s ON s.game_id = c.game_id AND s.race_id = c.race_id
			               JOIN travel_modes m ON m.id = s.travel_mode_id
			               WHERE c.game_id = ? AND c.id = ? AND (COALESCE(m.aerial, 0) <> 0 OR COALESCE(m.etheral, 0) <> 0) AND s.standard_speed >= ?)
			    OR EXISTS (SELECT 1 FROM character_x_mutations x JOIN mutation_travel_speeds s ON s.game_id = x.game_id AND s.mutation_id = x.mutation_id
			               JOIN travel_modes m ON m.id = s.travel_mode_id
			               WHERE x.game_id = ? AND x.character_id = ? AND COALESCE(x.momentarily_ineffective, 0) = 0
			                 AND (COALESCE(m.aerial, 0) <> 0 OR COALESCE(m.etheral, 0) <> 0) AND s.standard_speed >= ?)`,
			gameID, person.ID, minimumDisplacementSpeed, gameID, person.ID, minimumDisplacementSpeed).Scan(&fly)
	case objects.SoldierUnit:
		err = db.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM soldier_units su JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
			               JOIN race_travel_speeds s ON s.game_id = t.game_id AND s.race_id = t.race_id
			               JOIN travel_modes m ON m.id = s.travel_mode_id
			               WHERE su.game_id = ? AND su.id = ? AND (COALESCE(m.aerial, 0) <> 0 OR COALESCE(m.etheral, 0) <> 0) AND s.standard_speed >= ?)
			    OR EXISTS (SELECT 1 FROM soldier_units su JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
			               JOIN mutation_travel_speeds s ON s.game_id = t.game_id AND s.mutation_id = t.mutation_id
			               JOIN travel_modes m ON m.id = s.travel_mode_id
			               WHERE su.game_id = ? AND su.id = ? AND (COALESCE(m.aerial, 0) <> 0 OR COALESCE(m.etheral, 0) <> 0) AND s.standard_speed >= ?)`,
			gameID, person.ID, minimumDisplacementSpeed, gameID, person.ID, minimumDisplacementSpeed).Scan(&fly)
	}
	return fly, err
}
