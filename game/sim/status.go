// Package sim implements the Mysticora daily simulation cycle,
// beginning-of-day resets, end-of-day checks, and game status management.
package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"app/game/calendar"
)

// DB is the minimal database interface satisfied by *sql.DB, *sql.Tx, and *db.DB.
type DB interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Simulation status constants matching tfix_simulation_status / gci_SIMULATION_STATUS_*.
const (
	StatusIdle              = 0
	StatusRunning           = 1
	StatusParallelDayBegin  = 2
	StatusParallelOrderExec = 3
	StatusParallelDayEnd    = 4
)

// ErrGameLocked is returned when attempting to simulate or mutate a game whose
// simulation tick is already running.
var ErrGameLocked = errors.New("game simulation is already running")

// GameStatus holds the live status of a game from the games table (mstd_current_game_status).
type GameStatus struct {
	GameID                   int64
	ScenarioID               int64
	SimulationStatusID       int
	CurrentModuleDate        int
	CurrentModuleDateUpdated bool
	RandomSeedUsed           int64
	ProductionCycle          int
	LastProductionModuleDate int
	SimulationCycle          int
	ScenarioDateStart        int
}

// LoadGameStatus reads the current status of gameID from the games table.
func LoadGameStatus(ctx context.Context, db DB, gameID int64) (GameStatus, error) {
	var st GameStatus
	var updated int
	err := db.QueryRowContext(ctx, `
		SELECT id, scenario_id, simulation_status_id, current_module_date,
		       COALESCE(current_module_date_updated, 1), COALESCE(random_seed_used, 0),
		       COALESCE(production_cycle, 3), COALESCE(last_production_module_date, 0),
		       COALESCE(simulation_cycle, 1), COALESCE(scenario_date_start, 1)
		FROM games
		WHERE id = ?
	`, gameID).Scan(
		&st.GameID, &st.ScenarioID, &st.SimulationStatusID, &st.CurrentModuleDate,
		&updated, &st.RandomSeedUsed,
		&st.ProductionCycle, &st.LastProductionModuleDate,
		&st.SimulationCycle, &st.ScenarioDateStart,
	)
	if err != nil {
		return GameStatus{}, fmt.Errorf("load game %d status: %w", gameID, err)
	}
	st.CurrentModuleDateUpdated = updated != 0
	return st, nil
}

// CurrentDate implements mstd_current_game_status.Current_Date, returning the
// game's current module date or a past date offset by daysIntoPast.
func CurrentDate(currentModuleDate int, daysIntoPast float64) int {
	if daysIntoPast <= 0 {
		return currentModuleDate
	}
	whole := int(daysIntoPast)
	if daysIntoPast-float64(whole) == 0 {
		whole--
	}
	return currentModuleDate - whole
}

// CurrentSeason implements mstd_current_game_status.Current_Season.
func CurrentSeason(cal calendar.Calendar, currentModuleDate int, daysIntoPast float64) int {
	day := currentModuleDate
	if daysIntoPast > 0 {
		day = int(float64(currentModuleDate) - daysIntoPast)
	}
	return cal.SeasonOf(day)
}

// IsGameLocked reports whether a simulation tick is currently holding the lock for gameID.
func IsGameLocked(ctx context.Context, db DB, gameID int64) (bool, error) {
	var status int
	err := db.QueryRowContext(ctx, `SELECT simulation_status_id FROM games WHERE id = ?`, gameID).Scan(&status)
	if err != nil {
		return false, fmt.Errorf("check game %d lock: %w", gameID, err)
	}
	return status != StatusIdle, nil
}

// AcquireGameLock atomically marks a game as running if it is currently idle.
func AcquireGameLock(ctx context.Context, db DB, gameID int64, now time.Time) error {
	res, err := db.ExecContext(ctx, `
		UPDATE games
		SET simulation_status_id = ?, locked_at = ?
		WHERE id = ? AND simulation_status_id = ?
	`, StatusRunning, now.UTC().Format(time.RFC3339), gameID, StatusIdle)
	if err != nil {
		return fmt.Errorf("acquire game %d lock: %w", gameID, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("game %d: %w", gameID, ErrGameLocked)
	}
	return nil
}

// SetSimulationStatus updates a game's simulation_status_id stage.
func SetSimulationStatus(ctx context.Context, db DB, gameID int64, status int) error {
	_, err := db.ExecContext(ctx, `UPDATE games SET simulation_status_id = ? WHERE id = ?`, status, gameID)
	return err
}

// ReleaseGameLock marks a game idle and clears locked_at.
func ReleaseGameLock(ctx context.Context, db DB, gameID int64) error {
	_, err := db.ExecContext(ctx, `
		UPDATE games
		SET simulation_status_id = ?, locked_at = NULL
		WHERE id = ?
	`, StatusIdle, gameID)
	return err
}

// EnableWALMode enables SQLite write-ahead logging and busy_timeout for safe
// concurrent web reads during simulation ticks. When called inside an existing
// transaction (such as an isolated test transaction), WAL mode is skipped cleanly.
func EnableWALMode(ctx context.Context, db DB) error {
	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode=WAL;`); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "within a transaction") {
			return fmt.Errorf("enable WAL mode: %w", err)
		}
	}
	if _, err := db.ExecContext(ctx, `PRAGMA busy_timeout=5000;`); err != nil {
		if !strings.Contains(strings.ToLower(err.Error()), "within a transaction") {
			return fmt.Errorf("set busy_timeout: %w", err)
		}
	}
	return nil
}

// BackupDatabase creates a consistent SQLite snapshot using VACUUM INTO,
// replacing legacy mod_database_backup.
func BackupDatabase(ctx context.Context, db DB, destPath string) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("create backup dir: %w", err)
	}
	// VACUUM INTO refuses to overwrite an existing file.
	if err := os.Remove(destPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove old backup: %w", err)
	}
	escaped := strings.ReplaceAll(destPath, "'", "''")
	if _, err := db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return fmt.Errorf("sqlite vacuum backup to %s: %w", destPath, err)
	}
	return nil
}

// LogRemark writes a non-error entry to simulation_logs.
func LogRemark(ctx context.Context, db DB, gameID int64, moduleDay int, message, procedure string, now time.Time) error {
	return writeSimLog(ctx, db, gameID, moduleDay, false, 0, message, procedure, now)
}

// LogWarning writes an error/warning entry to simulation_logs.
func LogWarning(ctx context.Context, db DB, gameID int64, moduleDay int, errorCode int, message, procedure string, now time.Time) error {
	return writeSimLog(ctx, db, gameID, moduleDay, true, errorCode, message, procedure, now)
}

func writeSimLog(ctx context.Context, db DB, gameID int64, moduleDay int, isErr bool, errCode int, message, procedure string, now time.Time) error {
	var nextID int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM simulation_logs WHERE game_id = ?`, gameID).Scan(&nextID); err != nil {
		return err
	}
	errInt := 0
	if isErr {
		errInt = 1
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO simulation_logs (id, game_id, module_day, time_stamp, error, error_code, error_fixed, entry_text, procedure)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)
	`, nextID, gameID, moduleDay, now.UTC().Format("2006-01-02 15:04:05"), errInt, errCode, message, procedure)
	return err
}

// LogMove records a completed simulation day in game_move_logs (msim_main.Log_Move).
func LogMove(ctx context.Context, db DB, gameID int64, gameDate int, reportsGenerated int, now time.Time) error {
	ts := now.UTC().Format("2006-01-02 15:04:05")
	_, err := db.ExecContext(ctx, `
		INSERT INTO game_move_logs (game_id, game_date, moves_sent_out, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(game_id, game_date) DO UPDATE SET
			moves_sent_out = excluded.moves_sent_out,
			updated_at = excluded.updated_at
	`, gameID, gameDate, reportsGenerated, ts, ts)
	return err
}
