package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"app/game/calendar"
	"app/game/random"
)

type txBeginner interface {
	BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error)
}

// Constants from msim_day_begin and mstd_character.
const (
	mediumAttribute   = 3.0
	maxEffectFactor   = 3.0
	traitAmbitiousID  = 13
	socialClassBonded = 2

	healthRegainDefault            = 1.0 / 40.0
	minTimeAlwaysAvailableForHeal  = 0.25
	minFreshnessAlwaysAssumed      = 0.1
	healthRegainNotHospitalized    = 0.5
	healthRegainPrisoner           = 0.5
	healthRegainPoorLivingOrMoving = 0.5
	healthHostileTerrainBase       = 2.0
	healthOutsideRaceTempMod       = 0.25
	healthOutsidePeopleTempMod     = 0.5
	freshnessWeightOfConstitution  = 0.5
	freshnessOverworkTimeModifier  = 0.25
	modifierFreshnessToHealthCarry = 0.1
	dailyTimeAddedForCharacters    = 1.0
	dailyTimeAddedForSoldierUnits  = 1.0
	dailyAuraRegenerationRate      = 0.1
)

// DayBeginSummary records counts of entities processed during beginning-of-day resets.
type DayBeginSummary struct {
	OrphanedOrdersDeleted int64
	CharactersReset       int
	SoldierUnitsReset     int
	DutiesApplied         int
}

// AttributeEffectFactor implements mstd_character.Attribute_Effect_Factor.
func AttributeEffectFactor(attrVal float64) float64 {
	if attrVal <= mediumAttribute/maxEffectFactor {
		return 1.0 / maxEffectFactor
	}
	return math.Min(attrVal/mediumAttribute, maxEffectFactor)
}

// DayBegin implements msim_day_begin.Beginning_of_Simulation_Day_Resets.
func DayBegin(ctx context.Context, db DB, gameID int64, moduleDate int, cal calendar.Calendar) (DayBeginSummary, error) {
	var summary DayBeginSummary

	if err := applyAilmentDurationTicks(ctx, db, gameID); err != nil {
		return summary, fmt.Errorf("day begin ailments: %w", err)
	}

	deleted, err := pruneOrphanedOrders(ctx, db, gameID)
	if err != nil {
		return summary, fmt.Errorf("day begin prune orders: %w", err)
	}
	summary.OrphanedOrdersDeleted = deleted

	season := cal.SeasonOf(moduleDate)
	charsReset, err := resetCharactersDayBegin(ctx, db, gameID, season)
	if err != nil {
		return summary, fmt.Errorf("day begin characters: %w", err)
	}
	summary.CharactersReset = charsReset

	soldiersReset, err := resetSoldierUnitsDayBegin(ctx, db, gameID)
	if err != nil {
		return summary, fmt.Errorf("day begin soldier units: %w", err)
	}
	summary.SoldierUnitsReset = soldiersReset

	duties, err := subtractTimeForDuties(ctx, db, gameID)
	if err != nil {
		return summary, fmt.Errorf("day begin duties: %w", err)
	}
	summary.DutiesApplied = duties

	return summary, nil
}

func applyAilmentDurationTicks(ctx context.Context, db DB, gameID int64) error {
	// Legacy msim_day_begin.Apply_Health_And_Fatigue_Loss_By_Ailments had the
	// actual health/freshness subtraction and "+ 1" commented out in the 2004
	// VBA snapshot, so this is intentionally a safe no-op until ailments are
	// expanded in later combat/magic slices.
	_ = ctx
	_ = db
	_ = gameID
	return nil
}

func pruneOrphanedOrders(ctx context.Context, db DB, gameID int64) (int64, error) {
	res, err := db.ExecContext(ctx, `
		DELETE FROM scheduled_orders
		WHERE game_id = ?
		  AND position_id NOT IN (SELECT id FROM positions WHERE game_id = ?)
	`, gameID, gameID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

type dayBeginCharRow struct {
	id                int64
	separatedSoul     bool
	constitution      float64
	hospitalized      bool
	enslaved          bool
	imprisoned        bool
	peopleID          int64
	raceID            int64
	currentlyMoving   bool
	socialClassID     int64
	currentEquipID    int64
	travelEquipID     int64
	currentFreshness  float64
	currentSoulHealth float64
	currentHealth     float64
	timeLeft          float64
	magical           bool
	raceMinTemp       int
	raceMaxTemp       int
	groupID           int64
	habitationID      int64
	mapID             int64
	xCoord            int64
	yCoord            int64
}

// characterTraitValues implements mstd_character.Character_Trait_Value for
// every character in the game that has the trait or its opposite. Characters
// without either keep the medium value, so they are left out of the map.
func characterTraitValues(ctx context.Context, db DB, gameID int64, traitID int) (map[int64]float64, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT cx.character_id,
		       COALESCE(cx.momentarily_forgotten, 0),
		       COALESCE(cx.extreme, 0),
		       COALESCE(t.basic_variation, 0),
		       COALESCE(t.extreme_variation, 0)
		FROM character_x_character_traits cx
		JOIN character_traits t ON t.id = cx.character_trait_id
		WHERE cx.game_id = ? AND (cx.character_trait_id = ? OR t.opposite_trait_id = ?)
		ORDER BY cx.character_id, cx.character_trait_id
	`, gameID, traitID, traitID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	values := make(map[int64]float64)
	for rows.Next() {
		var cid int64
		var forgotten, extreme int
		var basic, extremeVariation float64
		if err := rows.Scan(&cid, &forgotten, &extreme, &basic, &extremeVariation); err != nil {
			return nil, err
		}
		if _, done := values[cid]; done || forgotten != 0 {
			continue
		}
		if extreme != 0 {
			values[cid] = mediumAttribute + extremeVariation
		} else {
			values[cid] = mediumAttribute + basic
		}
	}
	return values, rows.Err()
}

func resetCharactersDayBegin(ctx context.Context, db DB, gameID int64, season int) (int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT c.id,
		       COALESCE(c.separated_soul, 0),
		       COALESCE(c.constitution, 3),
		       COALESCE(c.hospitalized, 0),
		       COALESCE(c.enslaved, 0),
		       COALESCE(c.imprisoned, 0),
		       COALESCE(c.people_id, 0),
		       COALESCE(c.race_id, 0),
		       COALESCE(c.currently_moving, 0),
		       COALESCE(c.social_class_id, 0),
		       COALESCE(c.current_equipment_id, 0),
		       COALESCE(c.travel_equipment_id, 0),
		       COALESCE(c.current_freshness, 1),
		       COALESCE(c.current_soul_health, 1),
		       COALESCE(c.current_health, 0),
		       COALESCE(c.time_left, 0),
		       COALESCE(r.magical, 0),
		       COALESCE(r.minimum_temperature_id, 0),
		       COALESCE(r.maximum_temperature_id, 100),
		       COALESCE(c.group_id, 0),
		       COALESCE(c.habitation_id, 0),
		       COALESCE(c.body_map_id, 0),
		       COALESCE(c.body_x_coord_id, 0),
		       COALESCE(c.body_y_coord_id, 0)
		FROM characters c
		LEFT JOIN races r ON r.game_id = c.game_id AND r.id = c.race_id
		WHERE c.game_id = ? AND c.id > 0 AND COALESCE(c.current_health, 0) > 0
		ORDER BY c.id
	`, gameID)
	if err != nil {
		return 0, err
	}

	var chars []dayBeginCharRow
	for rows.Next() {
		var r dayBeginCharRow
		var sep, hosp, ensl, impr, mov, mag int
		if err := rows.Scan(
			&r.id, &sep, &r.constitution, &hosp, &ensl, &impr,
			&r.peopleID, &r.raceID, &mov, &r.socialClassID,
			&r.currentEquipID, &r.travelEquipID, &r.currentFreshness,
			&r.currentSoulHealth, &r.currentHealth, &r.timeLeft,
			&mag, &r.raceMinTemp, &r.raceMaxTemp,
			&r.groupID, &r.habitationID, &r.mapID, &r.xCoord, &r.yCoord,
		); err != nil {
			rows.Close() // the scan error is the one to report
			return 0, err
		}
		r.separatedSoul = sep != 0
		r.hospitalized = hosp != 0
		r.enslaved = ensl != 0
		r.imprisoned = impr != 0
		r.currentlyMoving = mov != 0
		r.magical = mag != 0
		chars = append(chars, r)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}

	ambitious, err := characterTraitValues(ctx, db, gameID, traitAmbitiousID)
	if err != nil {
		return 0, err
	}

	// Preload edible food totals per character.
	foodTotals, err := queryTotalsByID(ctx, db, `
		SELECT ci.character_id, COALESCE(SUM(ci.amount * COALESCE(ci.item_condition, 1)), 0)
		FROM character_x_items ci
		JOIN items i ON i.game_id = ci.game_id AND i.id = ci.item_id
		WHERE ci.game_id = ? AND COALESCE(i.edible, 0) != 0
		GROUP BY ci.character_id
	`, gameID)
	if err != nil {
		return 0, fmt.Errorf("load food totals: %w", err)
	}

	// Preload money totals per character.
	moneyTotals, err := queryTotalsByID(ctx, db, `
		SELECT ci.character_id, COALESCE(SUM((COALESCE(ci.amount, 0) + COALESCE(ci.fraction, 0)) * COALESCE(i.money_value, 0)), 0)
		FROM character_x_items ci
		JOIN items i ON i.game_id = ci.game_id AND i.id = ci.item_id
		WHERE ci.game_id = ? AND COALESCE(i.money, 0) != 0
		GROUP BY ci.character_id
	`, gameID)
	if err != nil {
		return 0, fmt.Errorf("load money totals: %w", err)
	}

	// Preload race_x_terrain_types hostility.
	type raceTerrainKey struct{ raceID, terrainID int64 }
	hostility := make(map[raceTerrainKey]float64)
	hRows, err := db.QueryContext(ctx, `
		SELECT race_id, terrain_type_id, COALESCE(hostility, 0)
		FROM race_x_terrain_types
		WHERE game_id = ?
	`, gameID)
	if err != nil {
		return 0, fmt.Errorf("load terrain hostility: %w", err)
	}
	for hRows.Next() {
		var rid, tid int64
		var h float64
		if err := hRows.Scan(&rid, &tid, &h); err != nil {
			hRows.Close() // the scan error is the one to report
			return 0, err
		}
		hostility[raceTerrainKey{rid, tid}] = h
	}
	if err := errors.Join(hRows.Err(), hRows.Close()); err != nil {
		return 0, err
	}

	type areaInfo struct {
		terrainID int64
		magicFlux float64
		temp      int
	}
	areaCache := make(map[[3]int64]areaInfo)
	lookupArea := func(mapID, x, y int64) (areaInfo, error) {
		key := [3]int64{mapID, x, y}
		if info, ok := areaCache[key]; ok {
			return info, nil
		}
		var info areaInfo
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(a.terrain_type_id, 0), COALESCE(a.magic_flux, 1), COALESCE(cs.temperature_id, 0)
			FROM areas a
			LEFT JOIN climate_zone_x_seasons cs
			  ON cs.game_id = a.game_id AND cs.climate_zone_id = a.climate_zone_id AND cs.season_id = ?
			WHERE a.game_id = ? AND a.map_id = ? AND a.x_coord_id = ? AND a.y_coord_id = ?
		`, season, gameID, mapID, x, y).Scan(&info.terrainID, &info.magicFlux, &info.temp)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return areaInfo{}, err
		}
		areaCache[key] = info
		return info, nil
	}

	var execer DB = db
	var tx *sql.Tx
	if b, ok := db.(txBeginner); ok {
		var err error
		tx, err = b.BeginTx(ctx, nil)
		if err != nil {
			return 0, err
		}
		defer tx.Rollback()
		execer = tx
	}

	const updateCharSQL = `
		UPDATE characters
		SET current_freshness = ?, current_health = ?, current_soul_health = ?,
		    current_equipment_id = ?, time_left = ?
		WHERE game_id = ? AND id = ?
	`
	var stmt *sql.Stmt
	if tx != nil {
		var err error
		stmt, err = tx.PrepareContext(ctx, updateCharSQL)
		if err != nil {
			return 0, err
		}
		defer stmt.Close()
	}

	updatedCount := 0
	for _, c := range chars {
		newFreshness := c.currentFreshness
		newHealth := c.currentHealth
		newSoulHealth := c.currentSoulHealth
		newEquip := c.travelEquipID
		if newEquip == 0 {
			newEquip = c.currentEquipID
		}
		newTimeLeft := c.timeLeft

		// 1. Regain freshness (msim_day_begin.Regain_Freshness).
		if !c.separatedSoul {
			if c.timeLeft >= 0 {
				newFreshness = c.currentFreshness +
					(1-freshnessWeightOfConstitution)*c.timeLeft +
					freshnessWeightOfConstitution*AttributeEffectFactor(c.constitution)
			} else {
				newFreshness = c.currentFreshness +
					(1-freshnessWeightOfConstitution)/freshnessOverworkTimeModifier*c.timeLeft +
					freshnessWeightOfConstitution*AttributeEffectFactor(c.constitution)
			}
		} else {
			newFreshness = c.currentFreshness + 1
		}
		if newFreshness < 0 {
			newHealth = random.Clamp(newHealth+newFreshness*modifierFreshnessToHealthCarry, -1, 1)
			newFreshness = 0
		} else if newFreshness > 1 {
			newFreshness = 1
		}

		// 2. Regain health (msim_day_begin.Regain_Health).
		if newHealth > 0 && newHealth < 1 {
			rate := healthRegainDefault *
				AttributeEffectFactor(c.constitution) *
				math.Max(c.timeLeft, minTimeAlwaysAvailableForHeal) *
				math.Max(newFreshness, minFreshnessAlwaysAssumed)
			if !c.hospitalized {
				rate *= healthRegainNotHospitalized
			}
			if c.enslaved || c.imprisoned {
				rate *= healthRegainPrisoner
			}
			poorLiving := c.currentlyMoving || c.socialClassID <= socialClassBonded
			if !poorLiving {
				resources := foodTotals[c.id]
				if resources <= 1 && c.habitationID > 0 {
					resources += moneyTotals[c.id]
				}
				poorLiving = resources <= 1
			}
			if poorLiving {
				rate *= healthRegainPoorLivingOrMoving
			}
			if c.mapID > 0 {
				ai, err := lookupArea(c.mapID, c.xCoord, c.yCoord)
				if err != nil {
					return 0, fmt.Errorf("load area for character %d: %w", c.id, err)
				}
				if c.magical {
					rate *= ai.magicFlux
				}
				if h, ok := hostility[raceTerrainKey{c.raceID, ai.terrainID}]; ok && h != 0 {
					rate *= math.Pow(healthHostileTerrainBase, h)
				}
			}
			newHealth = random.Clamp(newHealth+rate, -1, 1)
		}

		// 3. Regain aura.
		if newSoulHealth < 1 {
			newSoulHealth = math.Min(1, newSoulHealth+dailyAuraRegenerationRate)
		}

		// 4. Increase daily time (msim_day_begin.Increase_Daily_Time).
		ambVal, ok := ambitious[c.id]
		if !ok {
			ambVal = mediumAttribute
		}
		gain := dailyTimeAddedForCharacters * AttributeEffectFactor(ambVal)
		newTimeLeft = math.Min(c.timeLeft+gain, gain)

		if newFreshness != c.currentFreshness ||
			newHealth != c.currentHealth ||
			newSoulHealth != c.currentSoulHealth ||
			newEquip != c.currentEquipID ||
			newTimeLeft != c.timeLeft {
			if stmt != nil {
				_, err = stmt.ExecContext(ctx, newFreshness, newHealth, newSoulHealth, newEquip, newTimeLeft, gameID, c.id)
			} else {
				_, err = execer.ExecContext(ctx, updateCharSQL, newFreshness, newHealth, newSoulHealth, newEquip, newTimeLeft, gameID, c.id)
			}
			if err != nil {
				return updatedCount, err
			}
			updatedCount++
		}
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			return 0, err
		}
	}
	return updatedCount, nil
}

func resetSoldierUnitsDayBegin(ctx context.Context, db DB, gameID int64) (int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT su.id, COALESCE(su.time_left, 0), COALESCE(su.freshness, 1), COALESCE(su.unwounded, 1)
		FROM soldier_units su
		WHERE su.game_id = ? AND su.id > 0 AND COALESCE(su.amount, 0) > 0 AND COALESCE(su.unwounded, 0) > 0
		ORDER BY su.id
	`, gameID)
	if err != nil {
		return 0, err
	}

	type suRow struct {
		id        int64
		timeLeft  float64
		freshness float64
		unwounded float64
	}
	var units []suRow
	for rows.Next() {
		var u suRow
		if err := rows.Scan(&u.id, &u.timeLeft, &u.freshness, &u.unwounded); err != nil {
			rows.Close() // the scan error is the one to report
			return 0, err
		}
		units = append(units, u)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}

	var execer DB = db
	var tx *sql.Tx
	if b, ok := db.(txBeginner); ok {
		var err error
		tx, err = b.BeginTx(ctx, nil)
		if err != nil {
			return 0, err
		}
		defer tx.Rollback()
		execer = tx
	}

	const updateSUSQL = `
		UPDATE soldier_units SET time_left = ?, freshness = ?, unwounded = ?
		WHERE game_id = ? AND id = ?
	`
	var stmt *sql.Stmt
	if tx != nil {
		var err error
		stmt, err = tx.PrepareContext(ctx, updateSUSQL)
		if err != nil {
			return 0, err
		}
		defer stmt.Close()
	}

	count := 0
	for _, u := range units {
		newFresh := u.freshness
		if u.timeLeft >= 0 {
			newFresh += (1-freshnessWeightOfConstitution)*u.timeLeft + freshnessWeightOfConstitution
		} else {
			newFresh += (1-freshnessWeightOfConstitution)/freshnessOverworkTimeModifier*u.timeLeft + freshnessWeightOfConstitution
		}
		newHealth := u.unwounded
		if newFresh < 0 {
			newHealth = random.Clamp(newHealth+newFresh*modifierFreshnessToHealthCarry, -1, 1)
			newFresh = 0
		} else if newFresh > 1 {
			newFresh = 1
		}
		newTime := math.Min(u.timeLeft+dailyTimeAddedForSoldierUnits, dailyTimeAddedForSoldierUnits)
		if newFresh != u.freshness || newHealth != u.unwounded || newTime != u.timeLeft {
			if stmt != nil {
				_, err = stmt.ExecContext(ctx, newTime, newFresh, newHealth, gameID, u.id)
			} else {
				_, err = execer.ExecContext(ctx, updateSUSQL, newTime, newFresh, newHealth, gameID, u.id)
			}
			if err != nil {
				return count, err
			}
			count++
		}
	}

	if tx != nil {
		if err := tx.Commit(); err != nil {
			return 0, err
		}
	}
	return count, nil
}

func subtractTimeForDuties(ctx context.Context, db DB, gameID int64) (int, error) {
	applied := 0

	// 1) Direct character duties (O(N) via UPDATE ... FROM).
	res, err := db.ExecContext(ctx, `
		UPDATE characters
		SET time_left = COALESCE(characters.time_left, 0) - d.cost
		FROM (
			SELECT cd.character_id AS cid, dt.daily_time_cost AS cost
			FROM character_duties cd
			JOIN duty_types dt ON dt.id = cd.duty_type_id
			WHERE cd.game_id = ? AND COALESCE(dt.daily_time_cost, 0) > 0
		) AS d
		WHERE characters.game_id = ? AND characters.id = d.cid AND COALESCE(characters.time_left, 0) >= 0
	`, gameID, gameID)
	if err != nil {
		return applied, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return applied, err
	}
	applied += int(n)

	// 2) Group duties applied to characters in the group.
	res, err = db.ExecContext(ctx, `
		UPDATE characters
		SET time_left = COALESCE(characters.time_left, 0) - d.cost
		FROM (
			SELECT gd.group_id AS gid, dt.daily_time_cost AS cost
			FROM group_duties gd
			JOIN duty_types dt ON dt.id = gd.duty_type_id
			WHERE gd.game_id = ? AND COALESCE(dt.daily_time_cost, 0) > 0
		) AS d
		WHERE characters.game_id = ? AND characters.soul_in_group_id = d.gid AND COALESCE(characters.time_left, 0) >= 0
	`, gameID, gameID)
	if err != nil {
		return applied, err
	}
	n, err = res.RowsAffected()
	if err != nil {
		return applied, err
	}
	applied += int(n)

	// 3) Group duties applied to soldier units.
	res, err = db.ExecContext(ctx, `
		UPDATE soldier_units
		SET time_left = COALESCE(soldier_units.time_left, 0) - d.cost
		FROM (
			SELECT gd.group_id AS gid, dt.daily_time_cost AS cost
			FROM group_duties gd
			JOIN duty_types dt ON dt.id = gd.duty_type_id
			WHERE gd.game_id = ? AND COALESCE(dt.daily_time_cost, 0) > 0
		) AS d
		WHERE soldier_units.game_id = ? AND soldier_units.group_id = d.gid AND COALESCE(soldier_units.time_left, 0) >= 0
	`, gameID, gameID)
	if err != nil {
		return applied, err
	}
	n, err = res.RowsAffected()
	if err != nil {
		return applied, err
	}
	applied += int(n)

	return applied, nil
}

// queryTotalsByID runs a query of (id, total) rows and returns the totals by ID.
func queryTotalsByID(ctx context.Context, db DB, query string, args ...any) (map[int64]float64, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	totals := make(map[int64]float64)
	for rows.Next() {
		var id int64
		var total float64
		if err := rows.Scan(&id, &total); err != nil {
			return nil, err
		}
		totals[id] = total
	}
	return totals, rows.Err()
}
