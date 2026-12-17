package sim

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"slices"

	"app/game/objects"
	"app/game/random"
)

// Skills a target hides with (mstd_character_constants gci_SKILL_*).
const (
	SkillNegotiation = 30
	SkillStealth     = 42
	SkillTactics     = 43
)

// Constants of msim_find for Hiddeness_Of, Hiddeness_Of_GOL and
// Get_Challenge_level.
const (
	hideGroupModifier          = 0.5  // cd_GENERAL_HIDDENESS_MODIFIER_FOR_GROUPS
	hideGroupSizeExponent      = 4.0  // cd_EXPONENT_REDUCING_GROUP_SIZE_ABSOLUTE
	hideTacticsExponent        = 2.0  // cd_EXPONENT_REDUCING_GROUP_SIZE_RELATIVE
	hideTownMinority           = 0.01 // cd_MINORITY_IN_CITY
	hideTownMinorityVariation  = 0.2
	hideTownExponent           = 0.5 // cd_EXPONENT_REDUCE_HIDDENESS_IN_HABITATIONS
	hideInForestModifier       = 1.5 // cd_HIDDENESS_MODIFIER_IF_SPECIAL_ABILITY_HIDE_IN_WOODS
	hideForestTimber           = 0.75
	hideForestTimberVariation  = 0.1
	stealthInDungeon           = 0.9 // cd_MODIFIER_STEALTH_IF_INSIDE_DUNGEON
	stealthInHabitation        = 0.5
	stealthOutside             = 0.75
	hidePersuasionWeight       = 0.7 // cd_MODIFIER_HIDING_SKILL_LEVEL_FOR_*
	hideNegotiationWeight      = 0.3
	hideAdventuringWeight      = 0.4
	monsterMinSize             = 1.5 // cd_MINIMUM_MONSTER_SIZE
	monsterMaxHidingLoss       = 0.5 // cd_MAXIMUM_FACTOR_DECREASING_HIDDENESS_LEVEL_FOR_MONSTERS
	strangeRaceAsMonster       = 0.5 // cd_MODIFIER_FOR_RACE_AS_A_MONSTER
	bulkyItemsBorder           = 0.5 // cd_MINIMUM_BORDER_FOR_ITEMS_BONUS
	bulkyItemsBorderVariation  = 0.1
	animalsBorder              = 1.0 // cd_MINIMUM_BORDER_FOR_ANIMALS_BONUS
	animalsBorderVariation     = 0.3
	itemLengthModifier         = 0.5   // cd_MODIFIER_FOR_ITEMS_LENGTH
	sizeToMeter                = 0.6   // cd_FACTOR_FROM_SIZE_TO_METER
	bulkToCubicMeter           = 0.001 // cd_FACTOR_BULK_TO_CUBIC_METER
	parentPlaceKnownHiddenness = 0.333 // cd_MODIFIER_HIDDENESS_IF_PARENT_PLACE_IS_KNOWN
	specialAbilityHideInForest = 7     // gcl_SPECIAL_ABILITY_HIDE_IN_FOREST
)

// possession is a slot of a Possession_List: an item and how many.
type possession struct {
	item   int64
	amount float64
}

// challengeLevel implements msim_find.Get_Challenge_level with the search
// flags of trivialFindCase: the hiddenness of the target, plus that of each
// place around it up to location. A group around the target counts only when
// it hides better than what it holds.
func challengeLevel(ctx context.Context, db DB, gameID int64, rng *random.RNG, searching, sought, location objects.Object) (float64, error) {
	if sought.Equal(location) || sought.Type == objects.Map || sought.Type == objects.None {
		return 0, nil
	}
	around, err := locationOf(ctx, db, gameID, sought)
	if err != nil {
		return 0, err
	}
	c, err := trivialFindCase(ctx, db, gameID, searching, sought)
	if err != nil {
		return 0, err
	}
	var level float64
	switch c {
	case findNotGiven:
		level, err = hiddennessOf(ctx, db, gameID, rng, sought)
	case findParentPlaceKnown:
		level, err = hiddennessOf(ctx, db, gameID, rng, sought)
		level *= parentPlaceKnownHiddenness
	}
	if err != nil {
		return 0, err
	}
	outer, err := challengeLevel(ctx, db, gameID, rng, searching, around, location)
	if around.Type == objects.Group {
		return math.Max(level, outer), err
	}
	return level + outer, err
}

// hiddennessOf implements msim_find.Hiddeness_Of: how well obj hides from a
// search. Places have a fixed hiddenness; persons and groups hide by their
// stealth, which a group around them raises.
func hiddennessOf(ctx context.Context, db DB, gameID int64, rng *random.RNG, obj objects.Object) (float64, error) {
	var h float64
	var err error
	switch obj.Type {
	case objects.Character:
		if err = db.QueryRowContext(ctx, `SELECT COALESCE(applying_stealth, 0) FROM characters WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&h); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		stealth, err := enclosingStealth(ctx, db, gameID, obj, h, 2)
		if err != nil {
			return 0, err
		}
		return hiddennessOfList(ctx, db, gameID, rng, objects.List{obj}, true, stealth)
	case objects.Group:
		return groupHiddenness(ctx, db, gameID, rng, obj)
	case objects.SoldierUnit:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(g.applying_stealth, 0) FROM soldier_units su JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
			WHERE su.game_id = ? AND su.id = ?`, gameID, obj.ID).Scan(&h)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		return hiddennessOfList(ctx, db, gameID, rng, objects.List{obj}, true, h)
	case objects.UrbanPopGroup:
		var hab int64
		err = db.QueryRowContext(ctx, `SELECT COALESCE(habitation_id, 0) FROM urban_pop_groups WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&hab)
		if err != nil || hab == 0 {
			break
		}
		return hiddennessOf(ctx, db, gameID, rng, objects.New(objects.Habitation, hab))
	case objects.Building:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(hiddeness, 0) FROM buildings WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&h)
	case objects.Dungeon:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(hiddeness, 0) FROM dungeons WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&h)
	case objects.Habitation:
		err = db.QueryRowContext(ctx, `SELECT COALESCE(hiddeness, 0) FROM habitations WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&h)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return h, err
}

// groupHiddenness is Hiddeness_Of for a group: its persons hiding together,
// or its cache's hiddenness when it has none, and at least its parent's.
func groupHiddenness(ctx context.Context, db DB, gameID int64, rng *random.RNG, group objects.Object) (float64, error) {
	var stealth, cache float64
	var parent, leader int64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(applying_stealth, 0), COALESCE(hiddeness_as_cache, 0), COALESCE(parent_group_id, 0), COALESCE(leading_character_id, 0)
		FROM groups WHERE game_id = ? AND id = ?`, gameID, group.ID).Scan(&stealth, &cache, &parent, &leader)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	size, err := groupSize(ctx, db, gameID, group.ID)
	if err != nil {
		return 0, err
	}
	h := cache
	if size > 0 {
		if stealth, err = enclosingStealth(ctx, db, gameID, group, stealth, 1); err != nil {
			return 0, err
		}
		persons, err := groupPersons(ctx, db, gameID, group.ID)
		if err != nil {
			return 0, err
		}
		// Cvt_GObject_to_Person_List swaps the group's leader to the front.
		//
		// SIMPLIFIED: without a leader in the group, legacy appoints one
		// by Choose_Leader, whose tactics then apply. Here nobody leads.
		i := slices.Index(persons, objects.New(objects.Character, leader))
		if i >= 0 {
			persons[0], persons[i] = persons[i], persons[0]
		}
		if h, err = hiddennessOfList(ctx, db, gameID, rng, persons, i >= 0, stealth); err != nil {
			return 0, err
		}
	}
	if parent > 0 {
		outer, err := hiddennessOf(ctx, db, gameID, rng, objects.New(objects.Group, parent))
		return math.Max(h, outer), err
	}
	return h, nil
}

// groupPersons implements Cvt_GObject_to_Person_List for a group with its
// defaults: the characters whose souls are in the group or a direct
// subgroup, then the soldier units there.
func groupPersons(ctx context.Context, db DB, gameID, groupID int64) (objects.List, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT ?, c.id FROM characters c JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
		WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?)
		UNION ALL
		SELECT ?, su.id FROM soldier_units su JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
		WHERE su.game_id = ? AND (g.id = ? OR g.parent_group_id = ?)
		ORDER BY 1, 2`,
		objects.Character, gameID, groupID, groupID, objects.SoldierUnit, gameID, groupID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out objects.List
	for rows.Next() {
		var p objects.Object
		if err := rows.Scan(&p.Type, &p.ID); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// enclosingStealth raises stealth to the stealth of each of up to levels
// groups around obj.
func enclosingStealth(ctx context.Context, db DB, gameID int64, obj objects.Object, stealth float64, levels int) (float64, error) {
	for range levels {
		place, err := locationOf(ctx, db, gameID, obj)
		if err != nil || place.Type != objects.Group {
			return stealth, err
		}
		var s float64
		err = db.QueryRowContext(ctx, `SELECT COALESCE(applying_stealth, 0) FROM groups WHERE game_id = ? AND id = ?`, gameID, place.ID).Scan(&s)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		stealth, obj = math.Max(stealth, s), place
	}
	return stealth, nil
}

// hiddennessOfList implements msim_find.Hiddeness_Of_GOL for characters and
// soldier units hiding together with the given stealth: half of their
// average and best hiddenness, lowered by their number unless a leader's
// tactics keep them hidden, and in a habitation by being many or strange.
func hiddennessOfList(ctx context.Context, db DB, gameID int64, rng *random.RNG, list objects.List, leaderFirst bool, stealth float64) (float64, error) {
	if len(list) == 0 {
		return 0, nil
	}
	var sum, best float64
	for _, p := range list {
		var h float64
		var err error
		switch p.Type {
		case objects.Character:
			h, err = characterHiddenness(ctx, db, gameID, rng, p, stealth)
		case objects.SoldierUnit:
			h, err = soldierUnitHiddenness(ctx, db, gameID, rng, p, stealth)
		}
		if err != nil {
			return 0, err
		}
		sum += h
		best = math.Max(best, h)
	}
	var tactics float64
	if leaderFirst && list[0].Type == objects.Character {
		var err error
		if tactics, err = EffectiveSkillLevel(ctx, db, gameID, list[0].ID, SkillTactics); err != nil {
			return 0, err
		}
	}
	persons, err := personCount(ctx, db, gameID, list)
	if err != nil {
		return 0, err
	}
	n := math.Max(1, persons)
	h := (sum/n + best) * hideGroupModifier
	h /= math.Pow(n, 1/(hideGroupSizeExponent+tactics*hideTacticsExponent))
	place, err := locationOfUntil(ctx, db, gameID, list[len(list)-1], objects.Habitation, objects.Area)
	if err != nil || place.Type != objects.Habitation {
		return h, err
	}
	return townHiddenness(ctx, db, gameID, rng, list, place.ID, persons, h)
}

// townHiddenness applies Hiddeness_Of_GOL's habitation rules to h: more
// persons than a minority of the inhabitants stand out, and unless the town
// is in anarchy, so do monsters and races that do not live there.
func townHiddenness(ctx context.Context, db DB, gameID int64, rng *random.RNG, list objects.List, hab int64, persons, h float64) (float64, error) {
	var inhabitants float64
	var government int
	err := db.QueryRowContext(ctx, `SELECT COALESCE(inhabitants, 0), COALESCE(government_type_id, 0) FROM habitations WHERE game_id = ? AND id = ?`,
		gameID, hab).Scan(&inhabitants, &government)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	minority := math.Max(1, inhabitants*random.RandomVariation(hideTownMinorityVariation, rng.Roll())*hideTownMinority)
	if persons > minority {
		// INTENT: legacy multiplies by this factor, so a crowd hid better
		// in a town than a few. cd_EXPONENT_REDUCE_HIDDENESS_IN_HABITATIONS
		// says the level is divided by it.
		h /= math.Pow(persons/minority, hideTownExponent)
	}
	if government == governmentAnarchy || persons == 0 {
		return h, nil
	}
	var monsters float64
	for _, p := range list {
		var race int64
		var monster bool
		var size, amount float64
		switch p.Type {
		case objects.Character:
			err = db.QueryRowContext(ctx, `SELECT r.id, COALESCE(r.monster_type, 0) <> 0, COALESCE(c.size, 0), 1
				FROM characters c JOIN races r ON r.game_id = c.game_id AND r.id = c.race_id WHERE c.game_id = ? AND c.id = ?`,
				gameID, p.ID).Scan(&race, &monster, &size, &amount)
		case objects.SoldierUnit:
			err = db.QueryRowContext(ctx, `SELECT r.id, COALESCE(r.monster_type, 0) <> 0, COALESCE(r.size, 0), COALESCE(su.amount, 0)
				FROM soldier_units su JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
				JOIN races r ON r.game_id = t.game_id AND r.id = t.race_id WHERE su.game_id = ? AND su.id = ?`,
				gameID, p.ID).Scan(&race, &monster, &size, &amount)
		default:
			continue
		}
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if monster && size >= monsterMinSize {
			monsters += amount
			continue
		}
		var native bool
		err = db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM urban_pop_groups WHERE game_id = ? AND habitation_id = ? AND race_id = ?)`,
			gameID, hab, race).Scan(&native)
		if err != nil {
			return 0, err
		}
		if !native {
			monsters += amount * strangeRaceAsMonster
		}
	}
	return h * (1 - (1-monsterMaxHidingLoss)*monsters/persons), nil
}

// characterHiddenness is Hiddeness_Of_GOL's hiddenness of one character: its
// stealth skill, or while traveling incognito partly its best social skill,
// scaled by its special abilities, armor and the terrain, less what its
// bulky possessions and animals give away.
func characterHiddenness(ctx context.Context, db DB, gameID int64, rng *random.RNG, char objects.Object, stealth float64) (float64, error) {
	var imprisoned, incognito bool
	var equipment int64
	var size float64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(imprisoned, 0) <> 0, COALESCE(traveling_incognito, 0) <> 0, COALESCE(travel_equipment_id, 0), COALESCE(size, ?)
		FROM characters WHERE game_id = ? AND id = ?`, mediumAttribute, gameID, char.ID).Scan(&imprisoned, &incognito, &equipment, &size)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && imprisoned) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if stealth, err = enclosingStealth(ctx, db, gameID, char, stealth, 2); err != nil {
		return 0, err
	}
	best, err := EffectiveSkillLevel(ctx, db, gameID, char.ID, SkillStealth)
	if err != nil {
		return 0, err
	}
	broad := best
	for _, w := range []skillWeight{{SkillPersuasion, hidePersuasionWeight}, {SkillNegotiation, hideNegotiationWeight}, {SkillAdventuring, hideAdventuringWeight}} {
		level, err := EffectiveSkillLevel(ctx, db, gameID, char.ID, w.skill)
		if err != nil {
			return 0, err
		}
		broad = math.Max(broad, level*w.weight)
	}
	place, err := locationOfUntil(ctx, db, gameID, char, objects.Dungeon, objects.Habitation, objects.Area)
	if err != nil {
		return 0, err
	}
	a := map[objects.Type]float64{objects.Dungeon: stealthInDungeon, objects.Habitation: stealthInHabitation, objects.Area: stealthOutside}[place.Type]
	var b float64
	if incognito {
		b = 1 - a
	}
	h := a*stealth*best + b*broad
	worn, err := possessions(ctx, db, `SELECT item_id, COALESCE(amount, 0) FROM equipment_x_item_worns WHERE game_id = ? AND equipment_id = ? AND item_id > 0`, gameID, equipment)
	if err != nil {
		return 0, err
	}
	if h, err = scaleHiding(ctx, db, gameID, rng, char, h, worn); err != nil {
		return 0, err
	}
	carried, err := possessions(ctx, db, `SELECT item_id, COALESCE(amount, 0) + COALESCE(fraction, 0) FROM character_x_items WHERE game_id = ? AND character_id = ? AND item_id > 0`, gameID, char.ID)
	if err != nil {
		return 0, err
	}
	around, err := locationOf(ctx, db, gameID, char)
	if err != nil {
		return 0, err
	}
	if around.Type == objects.Group {
		shared, err := sharedGroupItems(ctx, db, gameID, rng, around.ID)
		if err != nil {
			return 0, err
		}
		carried = append(carried, shared...)
	}
	bonus, err := possessionsHidingBonus(ctx, db, gameID, rng, carried, size)
	return h + bonus, err
}

// soldierUnitHiddenness is Hiddeness_Of_GOL's hiddenness of a soldier unit:
// its stealth skill scaled by its special abilities, worn armor and the
// terrain, less what its worn items give away.
func soldierUnitHiddenness(ctx context.Context, db DB, gameID int64, rng *random.RNG, unit objects.Object, stealth float64) (float64, error) {
	var prisoners, equipped bool
	var size float64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(su.prisoners, 0) <> 0, COALESCE(su.equipped, 0) <> 0, COALESCE(r.size, ?)
		FROM soldier_units su LEFT JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id
		LEFT JOIN races r ON r.game_id = t.game_id AND r.id = t.race_id WHERE su.game_id = ? AND su.id = ?`,
		mediumAttribute, gameID, unit.ID).Scan(&prisoners, &equipped, &size)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && prisoners) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	skill, err := soldierUnitEffSkillLevel(ctx, db, gameID, unit.ID, SkillStealth)
	if err != nil {
		return 0, err
	}
	// INTENT: legacy leaves an unequipped unit with the possessions of the
	// list member before it. An unequipped unit wears nothing here.
	var worn []possession
	if equipped {
		worn, err = possessions(ctx, db, `SELECT x.item_id, COALESCE(x.amount, 0) FROM soldier_units su
			JOIN soldier_type_x_item_worns x ON x.game_id = su.game_id AND x.soldier_type_id = su.soldier_type_id
			WHERE su.game_id = ? AND su.id = ? AND x.item_id > 0`, gameID, unit.ID)
		if err != nil {
			return 0, err
		}
	}
	h, err := scaleHiding(ctx, db, gameID, rng, unit, stealth*skill, worn)
	if err != nil {
		return 0, err
	}
	bonus, err := possessionsHidingBonus(ctx, db, gameID, rng, worn, size)
	return h + bonus, err
}

// scaleHiding multiplies a person's hiddenness h by its special abilities'
// hiding bonus, its worn armor's, and, directly on an area, the terrain's
// hide factor.
func scaleHiding(ctx context.Context, db DB, gameID int64, rng *random.RNG, person objects.Object, h float64, worn []possession) (float64, error) {
	bonus, err := specialAbilityHidingBonus(ctx, db, gameID, rng, person)
	if err != nil {
		return 0, err
	}
	h *= bonus
	for _, p := range worn {
		// Get_Armor_Hiddeness_Bonus: the armor type's hide factor to the
		// power of the area of the body zone the item covers.
		var factor, area float64
		err := db.QueryRowContext(ctx, `SELECT COALESCE(a.hide_factor, 1), COALESCE(z.area, 0) FROM items i
			LEFT JOIN armor_types a ON a.id = i.armor_hindrance_type_id LEFT JOIN body_zones z ON z.id = i.body_zone_id
			WHERE i.game_id = ? AND i.id = ?`, gameID, p.item).Scan(&factor, &area)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		h *= math.Pow(factor, area)
	}
	place, err := physicalLocationOf(ctx, db, gameID, person, false)
	if err != nil || place.Type != objects.Area {
		return h, err
	}
	var factor float64
	err = db.QueryRowContext(ctx, `SELECT COALESCE(t.hide_factor, 1) FROM areas a JOIN terrain_types t ON t.id = a.terrain_type_id
		WHERE a.game_id = ? AND a.map_id = ? AND a.x_coord_id = ? AND a.y_coord_id = ?`, gameID, place.ID, place.ID2, place.ID3).Scan(&factor)
	if errors.Is(err, sql.ErrNoRows) {
		return h, nil
	}
	return h * factor, err
}

// sharedGroupItems implements Hiddeness_Of_GOL's share of a group's items
// that one member carries: the first 100/n percent, for the n characters of
// the group, in an order shuffled by a random number.
func sharedGroupItems(ctx context.Context, db DB, gameID int64, rng *random.RNG, groupID int64) ([]possession, error) {
	var characters int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM characters c JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
		WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?)`, gameID, groupID, groupID).Scan(&characters)
	if err != nil || characters == 0 {
		return nil, err
	}
	percent := 100 / characters
	shuffle := float64(random.RandomInt(rng.Rnd64(), 1, 100))
	items, err := possessions(ctx, db, `SELECT item_id, COALESCE(amount, 0) + COALESCE(fraction, 0) FROM group_x_items WHERE game_id = ? AND group_id = ?`, gameID, groupID)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(items, func(a, b possession) int {
		return compareFloat(math.Sin(shuffle*float64(a.item)), math.Sin(shuffle*float64(b.item)))
	})
	// Access's TOP n PERCENT rounds the number of rows up.
	return items[:(len(items)*percent+99)/100], nil
}

func compareFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// possessions reads item and amount rows for args.
func possessions(ctx context.Context, db DB, query string, args ...any) ([]possession, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []possession
	for rows.Next() {
		var p possession
		if err := rows.Scan(&p.item, &p.amount); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// possessionsHidingBonus implements msim_find.Get_Possessions_Hiding_Bonus:
// the volume of the items, beyond a random border, against the hider's size
// cubed, and the size of the animals and slaves against its size. The
// result is never positive.
func possessionsHidingBonus(ctx context.Context, db DB, gameID int64, rng *random.RNG, pos []possession, size float64) (float64, error) {
	if len(pos) == 0 {
		return 0, nil
	}
	var bulky, animals float64
	for _, p := range pos {
		var length, bulk float64
		var animal bool
		var slave int64
		err := db.QueryRowContext(ctx, `SELECT COALESCE(length, 0), COALESCE(bulk, 0), COALESCE(animal, 0) <> 0, COALESCE(enslaved_being_race_id, 0)
			FROM items WHERE game_id = ? AND id = ?`, gameID, p.item).Scan(&length, &bulk, &animal, &slave)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if animal || slave > 0 {
			animals += math.Max(math.Cbrt(bulk*bulkToCubicMeter), itemLengthModifier*length) * p.amount
		} else {
			bulky += math.Max(bulk*bulkToCubicMeter, math.Pow(itemLengthModifier*length, 3)) * p.amount
		}
	}
	if bulky <= bulkyItemsBorder*random.RandomVariation(bulkyItemsBorderVariation, rng.Rnd64()) {
		bulky = 0
	}
	if animals <= animalsBorder*random.RandomVariation(animalsBorderVariation, rng.Rnd64()) {
		animals = 0
	}
	m := size * sizeToMeter
	if m <= 0 {
		return 0, nil
	}
	return -bulky/(m*m*m) - animals/m, nil
}

// specialAbilityHidingBonus implements
// msim_find.Get_Special_Ability_Hiding_Bonus: ×1.5 for hiding in a forest
// while on an area with enough timber, times the hide factor of each other
// special ability that changes hiding. A character is asked only about the
// special abilities it holds itself.
func specialAbilityHidingBonus(ctx context.Context, db DB, gameID int64, rng *random.RNG, person objects.Object) (float64, error) {
	bonus := 1.0
	forest, err := hasSpecialAbility(ctx, db, gameID, person, specialAbilityHideInForest)
	if err != nil {
		return 0, err
	}
	if forest {
		place, err := physicalLocationOf(ctx, db, gameID, person, false)
		if err != nil {
			return 0, err
		}
		if place.Type == objects.Area {
			var timber float64
			err := db.QueryRowContext(ctx, `SELECT COALESCE(timber, 0) FROM areas WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`,
				gameID, place.ID, place.ID2, place.ID3).Scan(&timber)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return 0, err
			}
			if timber >= hideForestTimber*random.RandomVariation(hideForestTimberVariation, rng.Rnd64()) {
				bonus *= hideInForestModifier
			}
		}
	}
	query := `SELECT id, hide_factor FROM special_abilities WHERE hide_factor <> 1 AND id <> ?`
	args := []any{specialAbilityHideInForest}
	if person.Type == objects.Character {
		query = `SELECT s.id, s.hide_factor FROM character_x_special_abilities x JOIN special_abilities s ON s.id = x.special_ability_id
			WHERE x.game_id = ? AND x.character_id = ? AND s.hide_factor <> 1 AND s.id <> ?`
		args = []any{gameID, person.ID, specialAbilityHideInForest}
	}
	// Each row reads as an ability and its hide factor.
	abilities, err := possessions(ctx, db, query, args...)
	if err != nil {
		return 0, err
	}
	for _, a := range abilities {
		has, err := hasSpecialAbility(ctx, db, gameID, person, a.item)
		if err != nil {
			return 0, err
		}
		if has {
			bonus *= a.amount
		}
	}
	return bonus, nil
}

// hasSpecialAbility implements mstd_game_object.Has_Special_Ability for a
// character or soldier unit: the ability is its own, its race's or its
// mutation's, and where it is magical by that source, the place has magic.
func hasSpecialAbility(ctx context.Context, db DB, gameID int64, person objects.Object, ability int64) (bool, error) {
	var byCharacter, byRace, byMutation bool
	err := db.QueryRowContext(ctx, `SELECT COALESCE(magical_if_by_character, 0) <> 0, COALESCE(magical_if_by_race, 0) <> 0, COALESCE(magical_if_by_mutation, 0) <> 0
		FROM special_abilities WHERE id = ?`, ability).Scan(&byCharacter, &byRace, &byMutation)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	magic := true
	if byCharacter || byRace || byMutation {
		flux, err := localFlux(ctx, db, gameID, person)
		if err != nil {
			return false, err
		}
		magic = flux > 0
	}
	var race, mutation int64
	switch person.Type {
	case objects.Character:
		var own bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM character_x_special_abilities
			WHERE game_id = ? AND character_id = ? AND special_ability_id = ? AND COALESCE(momentarily_ineffective, 0) = 0)`,
			gameID, person.ID, ability).Scan(&own)
		if err != nil || (own && (magic || !byCharacter)) {
			return own, err
		}
		err = db.QueryRowContext(ctx, `SELECT COALESCE(race_id, 0) FROM characters WHERE game_id = ? AND id = ?`, gameID, person.ID).Scan(&race)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
	case objects.SoldierUnit:
		err := db.QueryRowContext(ctx, `SELECT COALESCE(t.race_id, 0), COALESCE(t.mutation_id, 0) FROM soldier_units su
			JOIN soldier_types t ON t.game_id = su.game_id AND t.id = su.soldier_type_id WHERE su.game_id = ? AND su.id = ?`,
			gameID, person.ID).Scan(&race, &mutation)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
	default:
		return false, nil
	}
	if race > 0 {
		var racial bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM race_x_special_abilities WHERE game_id = ? AND race_id = ? AND special_ability_id = ?)`,
			gameID, race, ability).Scan(&racial)
		if err != nil || (racial && (magic || !byRace)) {
			return racial, err
		}
	}
	var mutated bool
	switch {
	case mutation > 0:
		err = db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM mutation_x_special_abilities WHERE game_id = ? AND mutation_id = ? AND special_ability_id = ?)`,
			gameID, mutation, ability).Scan(&mutated)
	case person.Type == objects.Character:
		err = db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM mutation_x_special_abilities m
			JOIN character_x_mutations x ON x.game_id = m.game_id AND x.mutation_id = m.mutation_id
			WHERE m.game_id = ? AND x.character_id = ? AND m.special_ability_id = ?)`, gameID, person.ID, ability).Scan(&mutated)
	}
	return mutated && (magic || !byMutation), err
}

// localFlux implements mstd_game_object.Local_Flux_Of: the area's magic flux
// times the flux factor of each building and dungeon on the way to it.
// Missing values count as 1.
func localFlux(ctx context.Context, db DB, gameID int64, obj objects.Object) (float64, error) {
	factor := 1.0
	for range 100 {
		var flux sql.NullFloat64
		var err error
		switch obj.Type {
		case objects.Area:
			err = db.QueryRowContext(ctx, `SELECT magic_flux FROM areas WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?`,
				gameID, obj.ID, obj.ID2, obj.ID3).Scan(&flux)
		case objects.Building:
			err = db.QueryRowContext(ctx, `SELECT flux_factor FROM buildings WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&flux)
		case objects.Dungeon:
			err = db.QueryRowContext(ctx, `SELECT flux_factor FROM dungeons WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&flux)
		case objects.Character, objects.SoldierUnit, objects.Group, objects.Habitation, objects.Estate:
		default:
			return factor, nil
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
		if flux.Valid {
			factor *= flux.Float64
		}
		if obj.Type == objects.Area {
			return factor, nil
		}
		if obj, err = locationOf(ctx, db, gameID, obj); err != nil {
			return 0, err
		}
	}
	return factor, nil
}
