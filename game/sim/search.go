package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"app/game/objects"
)

// Skills a search weighs (mstd_character_constants gci_SKILL_*).
const (
	SkillCharting                  = 7
	SkillDiscoveringDisarmingTraps = 11
	SkillNavigation                = 28
	SkillPersuasion                = 32
	SkillScouting                  = 37
	SkillSpying                    = 40
)

// Constants of msim_find, mstd_character and mstd_game_object.
const (
	searchGroupSizeExponent    = 1.25 // cd_EXPONENT_INCREASING_GROUP_SIZE
	searchHomeRegionModifier   = 2.0  // cd_MODIFIER_IF_SEARCHING_IN_HOME_REGION
	searchAnarchyModifier      = 0.7  // cd_SKILL_MODIFIERS_FOR_ANARCHY
	governmentAnarchy          = 1    // gci_GOVERNMENT_TYPE_ANARCHY
	traitPrudentID             = 9    // gci_TRAIT_PRUDENT
	townInhabitants            = 500  // cl_SITUATION_HAB_SIZE_FOR_TOWN
	landTerrain                = 1    // gci_LAND_TERRAIN
	minNonhandicapIntelligence = 1.0 / 3
)

// situation is the part of mstd_game_object.Situation_Of that a search reads.
type situation struct {
	spirit, water, underwater, town, building bool
}

// situationOf implements Situation_Of(obj): whether obj is in spirit space,
// and the situation of the place it is in. A group's place is the group.
func situationOf(ctx context.Context, db DB, gameID int64, obj objects.Object) (situation, error) {
	spirit, err := inSpiritSpace(ctx, db, gameID, obj)
	if err != nil {
		return situation{}, err
	}
	site := obj
	if obj.Type != objects.Group {
		if site, err = locationOf(ctx, db, gameID, obj); err != nil {
			return situation{}, err
		}
	}
	sit, err := situationInside(ctx, db, gameID, site)
	sit.spirit = spirit
	return sit, err
}

// situationInside implements Situation_Of(site, b_use_target_as_site =
// True): the situation of whatever is inside site.
func situationInside(ctx context.Context, db DB, gameID int64, site objects.Object) (situation, error) {
	var sit situation
	switch site.Type {
	case objects.Group, objects.Estate:
		around, err := locationOf(ctx, db, gameID, site)
		if err != nil {
			return sit, err
		}
		if sit, err = situationInside(ctx, db, gameID, around); err != nil || site.Type != objects.Group || around.Type != objects.Area {
			return sit, err
		}
		// A group in the countryside is in water only as a fleet or while
		// crossing a river.
		err = db.QueryRowContext(ctx, `
			SELECT COALESCE((SELECT is_fleet FROM groups WHERE game_id = ? AND id = ?), 0) <> 0
			    OR EXISTS (SELECT 1 FROM movements WHERE game_id = ? AND group_id = ? AND COALESCE(is_crossing_river, 0) <> 0
			               AND fractional_passage > 0 AND fractional_passage < 1)`,
			gameID, site.ID, gameID, site.ID).Scan(&sit.water)
		return sit, err
	case objects.Area:
		var err error
		sit.water, err = onWaterTerrain(ctx, db, gameID, site)
		return sit, err
	case objects.Habitation, objects.Building, objects.Dungeon:
	default:
		return sit, nil
	}

	around, err := locationOf(ctx, db, gameID, site)
	if err != nil {
		return sit, err
	}
	area, err := locationOfUntil(ctx, db, gameID, site, objects.Area)
	if err != nil {
		return sit, err
	}
	onSea, err := onWaterTerrain(ctx, db, gameID, area)
	if err != nil {
		return sit, err
	}
	// The habitation the place is in, or is.
	hab := site
	switch {
	case site.Type == objects.Building && around.Type == objects.Habitation:
		hab = around
	case site.Type == objects.Dungeon && around.Type == objects.Habitation:
		hab = around
	case site.Type == objects.Dungeon && around.Type == objects.Building:
		if hab, err = locationOf(ctx, db, gameID, around); err != nil {
			return sit, err
		}
	}
	var inhabitants float64
	var subsurface bool
	if hab.Type == objects.Habitation {
		err := db.QueryRowContext(ctx, `SELECT COALESCE(inhabitants, 0), COALESCE(subsurface, 0) <> 0 FROM habitations WHERE game_id = ? AND id = ?`,
			gameID, hab.ID).Scan(&inhabitants, &subsurface)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return sit, err
		}
	}
	switch site.Type {
	case objects.Habitation:
		sit.water = onSea && subsurface
		sit.town = inhabitants >= townInhabitants
	case objects.Building:
		sit.water = onSea && (hab.Type != objects.Habitation || subsurface)
		sit.town = hab.Type == objects.Habitation && inhabitants >= townInhabitants
		sit.building = true
	case objects.Dungeon:
		sit.water = onSea && hab.Type == objects.Habitation && subsurface
		if !sit.water {
			err := db.QueryRowContext(ctx, `SELECT COALESCE(subsea, 0) <> 0 FROM dungeons WHERE game_id = ? AND id = ?`, gameID, site.ID).Scan(&sit.water)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return sit, err
			}
		}
		sit.building = true
	}
	sit.underwater = sit.water
	return sit, nil
}

// onWaterTerrain implements Is_Water_Terrain for an area's terrain. A
// terrain without a category counts as water, as in legacy; an unknown
// area does not.
func onWaterTerrain(ctx context.Context, db DB, gameID int64, area objects.Object) (bool, error) {
	if area.Type != objects.Area {
		return false, nil
	}
	var water bool
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(t.terrain_type_category_id, 0) <> ? FROM areas a LEFT JOIN terrain_types t ON t.id = a.terrain_type_id
		WHERE a.game_id = ? AND a.map_id = ? AND a.x_coord_id = ? AND a.y_coord_id = ?`,
		landTerrain, gameID, area.ID, area.ID2, area.ID3).Scan(&water)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return water, err
}

// skillWeight is a skill and the weight Multiple_Eff_Skill_Level gives it.
type skillWeight struct {
	skill  int
	weight float64
}

// searchSkills returns the skills Detect_Ability weighs for a target in sit.
// Find_Main gives experience in the same skills.
func searchSkills(sit situation) []skillWeight {
	switch {
	case sit.spirit:
		return []skillWeight{{SkillScouting, 1}}
	case sit.water && !sit.underwater:
		return []skillWeight{{SkillScouting, 1}, {SkillCharting, 0.7}, {SkillAdventuring, 0.5}, {SkillNavigation, 0.6}}
	case sit.building:
		return []skillWeight{{SkillSpying, 1}, {SkillScouting, 0.7}, {SkillAdventuring, 0.5}, {SkillDiscoveringDisarmingTraps, 0.4}}
	case sit.town:
		return []skillWeight{{SkillSpying, 1}, {SkillScouting, 0.8}, {SkillAdventuring, 0.5}, {SkillPersuasion, 0.4}}
	}
	return []skillWeight{{SkillScouting, 1}, {SkillCharting, 0.7}, {SkillAdventuring, 0.5}}
}

// searchingSkill implements msim_find.Calculate_Searching_Skill: the
// searchers' Detect_Ability, doubled for the share of them searching in their
// home region, and lowered in a town in anarchy.
func searchingSkill(ctx context.Context, db DB, gameID int64, searchers objects.List, target objects.Object, sit situation) (float64, error) {
	skill, err := detectAbility(ctx, db, gameID, searchers, sit)
	if err != nil {
		return 0, err
	}
	var home int
	for _, s := range searchers {
		atHome, err := inHomeRegion(ctx, db, gameID, s)
		if err != nil {
			return 0, err
		}
		if atHome {
			home++
		}
	}
	persons, err := personCount(ctx, db, gameID, searchers)
	if err != nil || persons == 0 {
		return 0, err
	}
	skill *= 1 + float64(home)/persons*(searchHomeRegionModifier-1)
	if sit.town {
		hab, err := locationOfUntil(ctx, db, gameID, target, objects.Habitation)
		if err != nil {
			return 0, err
		}
		var government int
		err = db.QueryRowContext(ctx, `SELECT COALESCE(government_type_id, 0) FROM habitations WHERE game_id = ? AND id = ?`, gameID, hab.ID).Scan(&government)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		if government == governmentAnarchy {
			skill *= searchAnarchyModifier
		}
	}
	return skill, nil
}

// inHomeRegion reports whether a searcher's origin, other than a people, is
// in the region the searcher stands in.
func inHomeRegion(ctx context.Context, db DB, gameID int64, person objects.Object) (bool, error) {
	origin, err := originOf(ctx, db, gameID, person)
	if err != nil || origin.Type == objects.None || origin.Type == objects.People {
		return false, err
	}
	home, err := regionOf(ctx, db, gameID, origin)
	if err != nil {
		return false, err
	}
	area, err := locationOfUntil(ctx, db, gameID, person, objects.Area)
	if err != nil {
		return false, err
	}
	here, err := regionOf(ctx, db, gameID, area)
	return home == here, err
}

// originOf implements mstd_game_object.Origin_Of: a character's origin
// habitation, region or people, or a soldier unit's estate (its rural pop
// group's ID), habitation or people.
func originOf(ctx context.Context, db DB, gameID int64, person objects.Object) (objects.Object, error) {
	var a, b, c int64
	var err error
	switch person.Type {
	case objects.Character:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(origin_habitation_id, 0), COALESCE(origin_region_id, 0), COALESCE(people_id, 0)
			FROM characters WHERE game_id = ? AND id = ?`, gameID, person.ID).Scan(&a, &b, &c)
	case objects.SoldierUnit:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(su.origin_rural_pop_group_id, 0), COALESCE(u.habitation_id, 0), COALESCE(su.origin_people_id, 0)
			FROM soldier_units su LEFT JOIN urban_pop_groups u ON u.game_id = su.game_id AND u.id = su.origin_urban_pop_group_id
			WHERE su.game_id = ? AND su.id = ?`, gameID, person.ID).Scan(&a, &b, &c)
	default:
		return objects.Object{}, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return objects.Object{}, nil
	}
	first, second := objects.Habitation, objects.Region
	if person.Type == objects.SoldierUnit {
		first, second = objects.Estate, objects.Habitation
	}
	switch {
	case err != nil:
		return objects.Object{}, err
	case a > 0:
		return objects.New(first, a), nil
	case b > 0:
		return objects.New(second, b), nil
	case c > 0:
		return objects.New(objects.People, c), nil
	}
	return objects.Object{}, nil
}

// regionOf implements mstd_game_object.Region_Of: the region of the area or
// habitation obj is in, or 0.
//
// INTENT: legacy sets the result for a region to the region itself but then
// goes on to walk its locations, which reach no area or habitation, so a
// region's region came out as region 0. Calculate_Searching_Skill compares a
// character's origin region this way, so a character from a region was
// never at home. A region is its own region here.
func regionOf(ctx context.Context, db DB, gameID int64, obj objects.Object) (int64, error) {
	if obj.Type == objects.Region {
		return obj.ID, nil
	}
	place, err := locationOfUntil(ctx, db, gameID, obj, objects.Area, objects.Habitation)
	if err != nil {
		return 0, err
	}
	var region int64
	switch place.Type {
	case objects.Area:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(region_id, 0) FROM areas WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`,
			gameID, place.ID, place.ID2, place.ID3).Scan(&region)
	case objects.Habitation:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(region_id, 0) FROM habitations WHERE game_id = ? AND id = ?`, gameID, place.ID).Scan(&region)
		if err == nil && region == 0 {
			area, err := locationOf(ctx, db, gameID, place)
			if err != nil {
				return 0, err
			}
			return regionOf(ctx, db, gameID, area)
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return region, err
}

// personCount implements GObject_List_Person_Count for characters and
// soldier units: one per character and the soldiers of each unit.
func personCount(ctx context.Context, db DB, gameID int64, list objects.List) (float64, error) {
	var n float64
	for _, p := range list {
		switch p.Type {
		case objects.Character:
			n++
		case objects.SoldierUnit:
			size, err := soldierUnitSize(ctx, db, gameID, p.ID)
			if err != nil {
				return 0, err
			}
			n += size
		}
	}
	return n, nil
}

func soldierUnitSize(ctx context.Context, db DB, gameID, unitID int64) (float64, error) {
	var amount float64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(amount, 0) FROM soldier_units WHERE game_id = ? AND id = ?`, gameID, unitID).Scan(&amount)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return amount, err
}

// detectAbility implements msim_find.Detect_Ability with the group modifier:
// each searcher's best weighted skill or perception, summed and divided by
// the number of persons to the power 1.25. A character's skill is scaled by
// its prudence.
//
// Characters' skill levels are their stored effective levels, as
// EffectiveSkillLevel reads them everywhere in the port.
func detectAbility(ctx context.Context, db DB, gameID int64, searchers objects.List, sit situation) (float64, error) {
	weights := searchSkills(sit)
	var sum, persons float64
	for _, s := range searchers {
		var best, perception float64
		switch s.Type {
		case objects.Character:
			persons++
			for _, w := range weights {
				level, err := EffectiveSkillLevel(ctx, db, gameID, s.ID, w.skill)
				if err != nil {
					return 0, err
				}
				best = math.Max(best, level*w.weight)
			}
			err := db.QueryRowContext(ctx, `SELECT COALESCE(perception, ?) FROM characters WHERE game_id = ? AND id = ?`, mediumAttribute, gameID, s.ID).Scan(&perception)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return 0, err
			}
			prudence, err := characterTraitValues(ctx, db, gameID, traitPrudentID, s.ID)
			if err != nil {
				return 0, err
			}
			trait, ok := prudence[s.ID]
			if !ok {
				trait = mediumAttribute
			}
			best = math.Max(best, perception) * AttributeEffectFactor(trait)
		case objects.SoldierUnit:
			size, err := soldierUnitSize(ctx, db, gameID, s.ID)
			if err != nil {
				return 0, err
			}
			persons += size
			for _, w := range weights {
				level, err := soldierUnitEffSkillLevel(ctx, db, gameID, s.ID, w.skill)
				if err != nil {
					return 0, err
				}
				best = math.Max(best, level*w.weight)
			}
			err = db.QueryRowContext(ctx, `
				SELECT COALESCE(r.perception, ?) FROM soldier_units su
				JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
				JOIN races r ON r.game_id = t.game_id AND r.id = t.race_id
				WHERE su.game_id = ? AND su.id = ?`, mediumAttribute, gameID, s.ID).Scan(&perception)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return 0, err
			}
			best = math.Max(best, perception)
		}
		sum += best
	}
	if persons == 0 {
		return 0, nil
	}
	return sum / math.Pow(persons, searchGroupSizeExponent), nil
}

// soldierUnitEffSkillLevel implements mstd_soldier.Soldier_Unit_Eff_Skill_Level:
// the unit's experience level times its soldier type category's level factor
// for the skill, times the unit's ableness.
//
// Soldier_Unit_Skill_Level also works out an attribute factor from the
// skill's attribute exponents but never applies it, in every version since
// 2001. It makes no difference: trel_soldier_type_x_skill is empty in every
// recovered database, so soldiers search by their race's perception alone.
func soldierUnitEffSkillLevel(ctx context.Context, db DB, gameID, unitID int64, skill int) (float64, error) {
	var level float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(su.experience_level, 0) * COALESCE(x.level_factor, 0)
		FROM soldier_units su
		JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
		JOIN soldier_type_x_skills x ON x.game_id = t.game_id AND x.soldier_type_id = t.soldier_type_category_id
		WHERE su.game_id = ? AND su.id = ? AND x.skill_id = ?`, gameID, unitID, skill).Scan(&level)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && level == 0) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	ableness, err := soldierUnitAbleness(ctx, db, gameID, unitID)
	return level * ableness, err
}

// soldierUnitAbleness implements mstd_soldier.Soldier_Unit_Ableness with its
// defaults: √freshness × unwounded, and outside spirit space also the mental
// handicap of the unit's intelligence against its race's.
func soldierUnitAbleness(ctx context.Context, db DB, gameID, unitID int64) (float64, error) {
	var freshness, unwounded, racial float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(su.freshness, 0), COALESCE(su.unwounded, 0), COALESCE(r.intelligence, ?)
		FROM soldier_units su
		LEFT JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
		LEFT JOIN races r ON r.game_id = t.game_id AND r.id = t.race_id
		WHERE su.game_id = ? AND su.id = ?`, mediumAttribute, gameID, unitID).Scan(&freshness, &unwounded, &racial)
	if errors.Is(err, sql.ErrNoRows) {
		return 1, nil
	}
	if err != nil {
		return 0, err
	}
	ableness := math.Sqrt(math.Max(0, freshness)) * unwounded
	spirit, err := inSpiritSpace(ctx, db, gameID, objects.New(objects.SoldierUnit, unitID))
	if err != nil || spirit {
		return ableness, err
	}
	intelligence, err := soldierUnitAttribute(ctx, db, gameID, unitID, "intelligence")
	return ableness * mentalHandicapFactor(intelligence, racial), err
}

// mentalHandicapFactor implements mstd_character.Mental_Handicap_Factor.
func mentalHandicapFactor(intelligence, racialStandard float64) float64 {
	if threshold := minNonhandicapIntelligence * racialStandard; intelligence < threshold {
		return math.Pow(intelligence/threshold, 2)
	}
	return 1
}

// soldierUnitAttribute implements mstd_soldier.Soldier_Unit_Attribute_Level
// for an attribute other than life: the race's level times the factors of
// the unit's effective ailments and its soldier type's mutation. attribute
// names a column of races, such as "intelligence".
func soldierUnitAttribute(ctx context.Context, db DB, gameID, unitID int64, attribute string) (float64, error) {
	level := mediumAttribute
	err := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COALESCE(r.%[1]s, ?) FROM soldier_units su
		JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
		JOIN races r ON r.game_id = t.game_id AND r.id = t.race_id
		WHERE su.game_id = ? AND su.id = ?`, attribute), mediumAttribute, gameID, unitID).Scan(&level)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`
		SELECT COALESCE(a.%[1]s_factor, 1) FROM soldier_unit_x_ailments x JOIN ailments a ON a.id = x.ailment_id
		WHERE x.game_id = ? AND x.soldier_unit_id = ? AND COALESCE(x.momentarily_ineffective, 0) = 0
		UNION ALL
		SELECT COALESCE(m.%[1]s_factor, 1) FROM soldier_units su
		JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
		JOIN mutations m ON m.game_id = t.game_id AND m.id = t.mutation_id
		WHERE su.game_id = ? AND su.id = ? AND m.id <> 0`, attribute), gameID, unitID, gameID, unitID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var factor float64
		if err := rows.Scan(&factor); err != nil {
			return 0, err
		}
		level *= factor
	}
	return level, rows.Err()
}
