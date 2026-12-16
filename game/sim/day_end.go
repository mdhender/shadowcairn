package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"app/game/random"
)

// Constants from msim_day_end and mstd_global_constants.
const (
	daysPerMonth              = 30.0
	daysPerYear               = 360.0
	defaultUpdateFrequency    = 1.0
	healthLossStarving        = 1.0 / 30.0
	healthLossStarvingVar     = 0.2
	reportTypeCharacterEvents = 4
)

// DayEndSummary records counts of entities processed during end-of-day checks.
type DayEndSummary struct {
	PaymentsProcessed       int
	CharactersAged          int
	SupplyCharactersChecked int
	SupplyStarving          int
	EconomyCyclesRun        int
	TrainingRecordsRemoved  int64
	ZeroItemsRemoved        int64
}

// DayEnd implements msim_day_end.End_of_Simulation_Day_Checks.
func DayEnd(ctx context.Context, db DB, gameID int64, moduleDate int, rng *random.RNG) (DayEndSummary, error) {
	var summary DayEndSummary
	if rng == nil {
		rng = random.New()
	}

	payments, err := doPaymentsForHiredGOBs(ctx, db, gameID)
	if err != nil {
		return summary, fmt.Errorf("day end payments: %w", err)
	}
	summary.PaymentsProcessed = payments

	checked, starving, err := applyPlayerCharacterSupply(ctx, db, gameID, moduleDate, rng)
	if err != nil {
		return summary, fmt.Errorf("day end supply: %w", err)
	}
	summary.SupplyCharactersChecked = checked
	summary.SupplyStarving = starving

	econ, err := RunEconomyCycle(ctx, db, gameID, moduleDate)
	if err != nil {
		return summary, fmt.Errorf("day end economy: %w", err)
	}
	summary.EconomyCyclesRun = econ.CyclesRun

	aged, err := applyCharacterPassageOfTime(ctx, db, gameID)
	if err != nil {
		return summary, fmt.Errorf("day end passage of time: %w", err)
	}
	summary.CharactersAged = aged

	removedTrain, err := removeUnusedTrainingRecords(ctx, db, gameID)
	if err != nil {
		return summary, fmt.Errorf("day end remove training: %w", err)
	}
	summary.TrainingRecordsRemoved = removedTrain

	removedItems, err := removeZeroAmountItems(ctx, db, gameID)
	if err != nil {
		return summary, fmt.Errorf("day end remove zero items: %w", err)
	}
	summary.ZeroItemsRemoved = removedItems

	if err := setSpeedStatus(ctx, db, gameID); err != nil {
		return summary, fmt.Errorf("day end speed status: %w", err)
	}
	if _, err := ExpireSpellsInEffect(ctx, db, gameID, moduleDate); err != nil {
		return summary, fmt.Errorf("day end expire spells: %w", err)
	}

	return summary, nil
}

func doPaymentsForHiredGOBs(ctx context.Context, db DB, gameID int64) (int, error) {
	processed := 0

	// Characters with non-zero monthly_pay: payments_made -= monthly_pay / 30.
	res, err := db.ExecContext(ctx, `
		UPDATE characters
		SET payments_made = COALESCE(payments_made, 0) - (monthly_pay * ? / ?)
		WHERE game_id = ? AND id > 0 AND COALESCE(monthly_pay, 0) != 0
	`, defaultUpdateFrequency, daysPerMonth, gameID)
	if err != nil {
		return processed, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return processed, err
	}
	processed += int(n)

	// Soldier units with non-zero daily_pay: payments_made -= daily_pay.
	res, err = db.ExecContext(ctx, `
		UPDATE soldier_units
		SET payments_made = COALESCE(payments_made, 0) - (daily_pay * ?)
		WHERE game_id = ? AND id > 0 AND COALESCE(daily_pay, 0) != 0
	`, defaultUpdateFrequency, gameID)
	if err != nil {
		return processed, err
	}
	n, err = res.RowsAffected()
	if err != nil {
		return processed, err
	}
	processed += int(n)

	return processed, nil
}

func applyCharacterPassageOfTime(ctx context.Context, db DB, gameID int64) (int, error) {
	ageDelta := defaultUpdateFrequency / daysPerYear

	res, err := db.ExecContext(ctx, `
		UPDATE characters
		SET age = COALESCE(age, 0) + ?
		WHERE game_id = ? AND id > 0 AND COALESCE(current_health, 0) > 0
	`, ageDelta, gameID)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	// Characters exceeding their race's life_span die of old age.
	_, err = db.ExecContext(ctx, `
		UPDATE characters
		SET current_health = 0
		WHERE game_id = ? AND id > 0 AND COALESCE(current_health, 0) > 0
		  AND EXISTS (
			SELECT 1 FROM races r
			WHERE r.game_id = characters.game_id
			  AND r.id = characters.race_id
			  AND COALESCE(r.life_span, 0) > 0
			  AND characters.age > r.life_span
		  )
	`, gameID)
	if err != nil {
		return int(n), err
	}

	return int(n), nil
}

func applyPlayerCharacterSupply(ctx context.Context, db DB, gameID int64, moduleDate int, rng *random.RNG) (int, int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, COALESCE(current_health, 0), COALESCE(ordering_game_position, 0),
		       COALESCE(name_presented, first_name, ''), COALESCE(name_presented_german, first_name, '')
		FROM characters
		WHERE game_id = ? AND id > 0
		  AND COALESCE(ordering_game_position, 0) > 0
		  AND COALESCE(current_health, 0) > 0
		ORDER BY id
	`, gameID)
	if err != nil {
		return 0, 0, err
	}

	type supplyChar struct {
		id         int64
		health     float64
		positionID int64
		nameEN     string
		nameDE     string
	}
	var chars []supplyChar
	for rows.Next() {
		var c supplyChar
		if err := rows.Scan(&c.id, &c.health, &c.positionID, &c.nameEN, &c.nameDE); err != nil {
			rows.Close() // the scan error is the one to report
			return 0, 0, err
		}
		chars = append(chars, c)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, 0, err
	}

	checked := 0
	starving := 0
	for _, c := range chars {
		checked++
		// Try consuming 1 unit of an edible item from the character's inventory.
		var itemID int64
		var amount int64
		err := db.QueryRowContext(ctx, `
			SELECT ci.item_id, COALESCE(ci.amount, 0)
			FROM character_x_items ci
			JOIN items i ON i.game_id = ci.game_id AND i.id = ci.item_id
			WHERE ci.game_id = ? AND ci.character_id = ? AND COALESCE(i.edible, 0) != 0
			  AND COALESCE(ci.amount, 0) >= 1
			ORDER BY ci.item_id
			LIMIT 1
		`, gameID, c.id).Scan(&itemID, &amount)
		if err == nil {
			if _, err := db.ExecContext(ctx, `
				UPDATE character_x_items
				SET amount = amount - 1
				WHERE game_id = ? AND character_id = ? AND item_id = ?
			`, gameID, c.id, itemID); err != nil {
				return checked, starving, err
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return checked, starving, err
		}

		// Try buying a meal with coin if the character has money.
		var coinID int64
		var coinAmt int64
		err = db.QueryRowContext(ctx, `
			SELECT ci.item_id, COALESCE(ci.amount, 0)
			FROM character_x_items ci
			JOIN items i ON i.game_id = ci.game_id AND i.id = ci.item_id
			WHERE ci.game_id = ? AND ci.character_id = ? AND COALESCE(i.money, 0) != 0
			  AND COALESCE(ci.amount, 0) >= 1
			ORDER BY COALESCE(i.money_value, 1) ASC, ci.item_id
			LIMIT 1
		`, gameID, c.id).Scan(&coinID, &coinAmt)
		if err == nil {
			if _, err := db.ExecContext(ctx, `
				UPDATE character_x_items
				SET amount = amount - 1
				WHERE game_id = ? AND character_id = ? AND item_id = ?
			`, gameID, c.id, coinID); err != nil {
				return checked, starving, err
			}
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return checked, starving, err
		}

		// No food and no money: apply starvation health loss.
		loss := healthLossStarving * random.RandomVariation(healthLossStarvingVar, rng.Rnd64())
		newHealth := random.Clamp(c.health-loss, 0, 1)
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET current_health = ? WHERE game_id = ? AND id = ?
		`, newHealth, gameID, c.id); err != nil {
			return checked, starving, err
		}
		starving++

		if err := insertCharacterEventReport(ctx, db, gameID, c.id, moduleDate,
			fmt.Sprintf("%s could not find enough food and suffered from hunger.", c.nameEN),
			fmt.Sprintf("%s konnte nicht genug Nahrung finden und litt unter Hunger.", c.nameDE),
		); err != nil {
			return checked, starving, err
		}
	}

	return checked, starving, nil
}

func insertCharacterEventReport(ctx context.Context, db DB, gameID, charID int64, moduleDate int, textEN, textDE string) error {
	var nextID int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM reports WHERE game_id = ?`, gameID).Scan(&nextID); err != nil {
		return fmt.Errorf("next report id: %w", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO reports (id, report_type_id, game_id, player_position_id, creation_date, public, module_day, text, text_german, non_proportional_font)
		VALUES (?, ?, ?, 0, ?, 0, ?, ?, ?, 0)
	`, nextID, reportTypeCharacterEvents, gameID, time.Now().UTC().Format("2006-01-02 15:04:05"), float64(moduleDate), textEN, textDE); err != nil {
		return fmt.Errorf("insert character event report: %w", err)
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO report_x_characters (game_id, report_id, character_id)
		VALUES (?, ?, ?)
	`, gameID, nextID, charID); err != nil {
		return fmt.Errorf("link report %d to character %d: %w", nextID, charID, err)
	}
	return nil
}

func removeUnusedTrainingRecords(ctx context.Context, db DB, gameID int64) (int64, error) {
	var total int64
	for _, tbl := range []string{"teaches", "trains"} {
		res, err := db.ExecContext(ctx, fmt.Sprintf(`
			DELETE FROM %s
			WHERE game_id = ?
			  AND order_to_be_executed_id IN (
				SELECT id FROM scheduled_orders
				WHERE game_id = ? AND COALESCE(order_execution_status_id, 0) NOT IN (0, 2, 4)
			  )
		`, tbl), gameID, gameID)
		if err != nil {
			return total, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}

func removeZeroAmountItems(ctx context.Context, db DB, gameID int64) (int64, error) {
	var total int64
	tables := []string{
		"character_x_items",
		"building_x_items",
		"group_x_items",
		"rural_pop_group_x_items",
		"urban_pop_group_x_items",
	}
	for _, tbl := range tables {
		res, err := db.ExecContext(ctx, fmt.Sprintf(`
			DELETE FROM %s
			WHERE game_id = ? AND COALESCE(amount, 0) + COALESCE(fraction, 0) <= 0
		`, tbl), gameID)
		if err != nil {
			return total, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}

func setSpeedStatus(ctx context.Context, db DB, gameID int64) error {
	if _, err := db.ExecContext(ctx, `
		UPDATE groups
		SET currently_moving = 0
		WHERE game_id = ? AND COALESCE(currently_moving, 0) != 0
		  AND id NOT IN (SELECT COALESCE(group_id, 0) FROM movements WHERE game_id = ?)
	`, gameID, gameID); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `
		UPDATE characters
		SET currently_moving = 0, soul_currently_moving = 0
		WHERE game_id = ? AND COALESCE(currently_moving, 0) != 0
		  AND COALESCE(separated_soul, 0) = 0
		  AND id NOT IN (SELECT COALESCE(character_id, 0) FROM movements WHERE game_id = ?)
		  AND COALESCE(group_id, 0) NOT IN (SELECT COALESCE(group_id, 0) FROM movements WHERE game_id = ? AND COALESCE(group_id, 0) > 0)
	`, gameID, gameID, gameID); err != nil {
		return err
	}
	return nil
}
