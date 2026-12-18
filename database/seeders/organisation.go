package seeders

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.laravel.com/db"
	_ "modernc.org/sqlite"
)

const (
	defaultSetupExport   = "data/myr_setup.sqlite"
	defaultGame10PosDirs = "channing/mysproj/Games/Game010/Positions"
)

func organisationData(ctx context.Context) error {
	setupPath := os.Getenv("LEGACY_SETUP_PATH")
	if setupPath == "" {
		setupPath = defaultSetupExport
	}
	posDir := os.Getenv("LEGACY_GAME10_POSITIONS_DIR")
	if posDir == "" {
		posDir = defaultGame10PosDirs
	}
	return SeedOrganisationFrom(ctx, setupPath, 10, posDir)
}

// SeedOrganisationFrom imports scenarios, games, accounts, and positions from
// the setupdump SQLite export, then fills any missing game-10 positions found
// in the migrated characters table or legacy Games/Game010/Positions folders.
func SeedOrganisationFrom(ctx context.Context, setupPath string, gameID int64, posDir string) error {
	src, err := sql.Open("sqlite", "file:"+setupPath+"?mode=ro")
	if err != nil {
		return fmt.Errorf("open setup export %s: %w", setupPath, err)
	}
	defer src.Close()

	return db.Transaction(ctx, func(ctx context.Context) error {
		dst := db.From(ctx)
		if err := seedScenarios(ctx, src, dst); err != nil {
			return fmt.Errorf("scenarios: %w", err)
		}
		if err := seedGames(ctx, src, dst); err != nil {
			return fmt.Errorf("games: %w", err)
		}
		if err := seedAccounts(ctx, src, dst); err != nil {
			return fmt.Errorf("accounts: %w", err)
		}
		if err := seedPositions(ctx, src, dst); err != nil {
			return fmt.Errorf("positions: %w", err)
		}
		if err := fillGapPositions(ctx, dst, gameID, posDir); err != nil {
			return fmt.Errorf("gap positions: %w", err)
		}
		return nil
	})
}

func seedScenarios(ctx context.Context, src *sql.DB, dst *db.DB) error {
	rows, err := src.QueryContext(ctx, `SELECT id_scenario, COALESCE(ds_scenario_name, ''), ds_scenario_name_german,
		ds_scenario_subtitle, ds_scenario_subtitle_german, dm_scenario_text, dm_scenario_text_german,
		ds_year_name, ds_year_name_german, COALESCE(dn_days_per_lunar_cycle, 27.3),
		COALESCE(dl_scenario_starting_year, 501), COALESCE(dl_scenario_starting_day, 1),
		COALESCE(cf_days_per_year, 361), dm_scenario_author
		FROM tkey_stp_conf_scenario`)
	if err != nil {
		return err
	}
	defer rows.Close()

	stmt, err := dst.PrepareContext(ctx, `INSERT OR REPLACE INTO scenarios
		(id, name, name_german, subtitle, subtitle_german, text, text_german,
		 year_name, year_name_german, days_per_lunar_cycle, starting_year, starting_day, days_per_year, author)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for rows.Next() {
		var id, startYear, startDay, daysPerYear int64
		var name string
		var nameDE, sub, subDE, text, textDE, yr, yrDE, author sql.NullString
		var lunar float64
		if err := rows.Scan(&id, &name, &nameDE, &sub, &subDE, &text, &textDE, &yr, &yrDE, &lunar, &startYear, &startDay, &daysPerYear, &author); err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, id, name, nameDE, sub, subDE, text, textDE, yr, yrDE, lunar, startYear, startDay, daysPerYear, author); err != nil {
			return err
		}
	}
	return rows.Err()
}

func seedGames(ctx context.Context, src *sql.DB, dst *db.DB) error {
	rows, err := src.QueryContext(ctx, `SELECT id_game, COALESCE(fi_simulation_status, 0),
		COALESCE(db_test_mode, 0) != 0, dt_real_date_start,
		COALESCE(dl_scenario_date_start, 1), COALESCE(dl_current_module_date, 0),
		COALESCE(db_postclimax, 0) != 0, COALESCE(db_accept_new_positions, 0) != 0,
		COALESCE(dn_setup_points, 100), COALESCE(dl_next_entry_date_new_positions, 0),
		COALESCE(dn_setup_point_progression, 0), COALESCE(dl_production_cycle, 3),
		COALESCE(dl_simulation_cycle, 1), COALESCE(dl_report_cycle, 5), COALESCE(dl_move_cycle, 5),
		COALESCE(dl_free_beginning_moves, 0), COALESCE(dc_move_line_cost, 0.06),
		COALESCE(dd_syntax_error_line_size, 0.1), COALESCE(dc_minimum_report_cost, 2.0),
		COALESCE(dc_minimum_move_cost, 3.0), ds_gamemaster_name, dm_global_message, dm_global_message_german
		FROM tkey_stp_conf_game`)
	if err != nil {
		return err
	}
	defer rows.Close()

	stmt, err := dst.PrepareContext(ctx, `INSERT OR REPLACE INTO games
		(id, scenario_id, simulation_status_id, test_mode, real_date_start,
		 scenario_date_start, current_module_date, postclimax, accept_new_positions,
		 setup_points, next_entry_date_new_positions, setup_point_progression,
		 production_cycle, simulation_cycle, report_cycle, move_cycle,
		 free_beginning_moves, move_line_cost, syntax_error_line_size, minimum_report_cost,
		 minimum_move_cost, gamemaster_name, global_message, global_message_german)
		VALUES (?, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for rows.Next() {
		var id, simStatus, scenStart, curDate, nextEntry, prodCyc, simCyc, repCyc, movCyc, freeMoves int64
		var testMode, postclimax, acceptNew bool
		var setupPts, progression, lineCost, errSize, minRep, minMov float64
		var realStart, gmName, msg, msgDE sql.NullString
		if err := rows.Scan(&id, &simStatus, &testMode, &realStart, &scenStart, &curDate, &postclimax, &acceptNew,
			&setupPts, &nextEntry, &progression, &prodCyc, &simCyc, &repCyc, &movCyc, &freeMoves, &lineCost, &errSize, &minRep, &minMov,
			&gmName, &msg, &msgDE); err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, id, simStatus, testMode, realStart, scenStart, curDate, postclimax, acceptNew,
			setupPts, nextEntry, progression, prodCyc, simCyc, repCyc, movCyc, freeMoves, lineCost, errSize, minRep, minMov,
			gmName, msg, msgDE); err != nil {
			return err
		}
	}
	return rows.Err()
}

func seedAccounts(ctx context.Context, src *sql.DB, dst *db.DB) error {
	rows, err := src.QueryContext(ctx, `SELECT id_account, COALESCE(ds_login_name, ''),
		ds_EMail_Adresse, ds_Vorname, ds_Nachname,
		COALESCE(db_Testspieler, 0) != 0, COALESCE(db_admin, 0) != 0, COALESCE(db_development, 0) != 0,
		COALESCE(fi_setup_language, 1)
		FROM tkey_stp_play_account`)
	if err != nil {
		return err
	}
	defer rows.Close()

	stmt, err := dst.PrepareContext(ctx, `INSERT OR REPLACE INTO accounts
		(id, login_name, email, first_name, last_name, is_test_player, is_admin, is_developer, setup_language_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for rows.Next() {
		var id, langID int64
		var login string
		var email, first, last sql.NullString
		var isTest, isAdmin, isDev bool
		if err := rows.Scan(&id, &login, &email, &first, &last, &isTest, &isAdmin, &isDev, &langID); err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, id, login, email, first, last, isTest, isAdmin, isDev, langID); err != nil {
			return err
		}
	}
	return rows.Err()
}

func seedPositions(ctx context.Context, src *sql.DB, dst *db.DB) error {
	rows, err := src.QueryContext(ctx, `SELECT id_position, COALESCE(fi_game, 10), fi_account,
		ds_position_name, ds_position_name_german, fi_main_character,
		COALESCE(db_free_mode, 0) != 0, COALESCE(db_alternative_language, 0) != 0,
		COALESCE(dl_default_retries, 0), COALESCE(db_default_order_urgency, 0) != 0,
		COALESCE(db_translate_messages, 0) != 0, COALESCE(db_numeric_report, 0) != 0,
		COALESCE(db_show_compiler_report, 1) != 0, COALESCE(db_show_position_data, 1) != 0,
		COALESCE(db_show_character_data, 1) != 0, COALESCE(db_show_building_data, 1) != 0,
		COALESCE(db_show_habitation_data, 1) != 0, COALESCE(db_show_estate_data, 1) != 0,
		COALESCE(db_show_group_data, 1) != 0, COALESCE(db_group_events_by_object, 0) != 0,
		COALESCE(db_sort_objects_by_id, 0) != 0, COALESCE(db_hold_report_until_move_sent_in, 0) != 0,
		COALESCE(db_submitted, 0) != 0
		FROM tkey_stp_play_position`)
	if err != nil {
		return err
	}
	defer rows.Close()

	stmt, err := dst.PrepareContext(ctx, `INSERT OR REPLACE INTO positions
		(id, game_id, account_id, name, name_german, main_character_id,
		 free_mode, alternative_language, default_retries, default_order_urgency,
		 translate_messages, numeric_report, show_compiler_report, show_position_data,
		 show_character_data, show_building_data, show_habitation_data, show_estate_data,
		 show_group_data, group_events_by_object, sort_objects_by_id,
		 hold_report_until_move_sent_in, submitted)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for rows.Next() {
		var id, gameID, retries int64
		var acctID, mainCharID sql.NullInt64
		var name, nameDE sql.NullString
		var freeMode, altLang, urgency, translate, numericRep, showComp, showPos, showChar, showBld, showHab, showEst, showGrp, grpEvents, sortByID, holdRep, submitted bool
		if err := rows.Scan(&id, &gameID, &acctID, &name, &nameDE, &mainCharID,
			&freeMode, &altLang, &retries, &urgency, &translate, &numericRep,
			&showComp, &showPos, &showChar, &showBld, &showHab, &showEst,
			&showGrp, &grpEvents, &sortByID, &holdRep, &submitted); err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, id, gameID, acctID, name, nameDE, mainCharID,
			freeMode, altLang, retries, urgency, translate, numericRep,
			showComp, showPos, showChar, showBld, showHab, showEst,
			showGrp, grpEvents, sortByID, holdRep, submitted); err != nil {
			return err
		}
	}
	return rows.Err()
}

func fillGapPositions(ctx context.Context, dst *db.DB, gameID int64, posDir string) error {
	gapIDs := make(map[int64]bool)

	// 1. Positions referenced by characters in the migrated world table.
	rows, err := dst.QueryContext(ctx, `SELECT DISTINCT ordering_game_position FROM characters WHERE game_id = ? AND ordering_game_position IS NOT NULL`, gameID)
	if err == nil {
		for rows.Next() {
			var pid int64
			if err := rows.Scan(&pid); err == nil {
				gapIDs[pid] = true
			}
		}
		rows.Close()
	}

	// 2. Positions present as PosNNNN folders under Games/Game010/Positions.
	if posDir != "" {
		if entries, err := os.ReadDir(posDir); err == nil {
			for _, e := range entries {
				if !e.IsDir() || !strings.HasPrefix(e.Name(), "Pos") {
					continue
				}
				if pid, err := strconv.ParseInt(strings.TrimPrefix(e.Name(), "Pos"), 10, 64); err == nil {
					gapIDs[pid] = true
				}
			}
		}
	}

	stmt, err := dst.PrepareContext(ctx, `INSERT OR IGNORE INTO positions (id, game_id, name) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for pid := range gapIDs {
		if _, err := stmt.ExecContext(ctx, pid, gameID, fmt.Sprintf("Position %d", pid)); err != nil {
			return err
		}
	}
	return nil
}
