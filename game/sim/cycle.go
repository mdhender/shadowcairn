package sim

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"app/game/calendar"
	"app/game/orders"
	"app/game/random"
	"app/game/reports"
	"app/game/text"
)

// CycleOptions configures a single simulation day run (msim_main.Simulation_Cycle_Main).
type CycleOptions struct {
	GameID int64
	// GenerateRandomSeed replaces the game's secret base seed, from which
	// each day's seed is derived. A game without one gets one anyway.
	GenerateRandomSeed bool
	// SeedOverride, when not 0, is the day's seed itself, for rerunning a
	// day with a known seed.
	SeedOverride      int64
	BackupDir         string
	SkipBackup        bool
	SkipReports       bool
	ReportPositionIDs []int64
	Now               time.Time
	// RegisterActions registers the day's actions, which draw from rng.
	RegisterActions func(exec *orders.Executor, rng *random.RNG)
}

// PrepareResult is returned by StepPrepare and carried into subsequent workflow steps.
type PrepareResult struct {
	ModuleDate int    `json:"module_date"`
	RandomSeed int64  `json:"random_seed"`
	BackupPath string `json:"backup_path"`
	// RNGState starts the day's random sequence: the generator's state
	// after Random_Reset with the day's seed.
	RNGState uint32 `json:"rng_state"`
}

// ExecuteOrdersResult is returned by StepExecuteOrders. RNGState is where
// order execution left the day's random sequence, for day end to continue.
type ExecuteOrdersResult struct {
	Orders   orders.DayExecutionSummary `json:"orders"`
	RNGState uint32                     `json:"rng_state"`
}

// CycleResult summarizes one completed simulation day.
type CycleResult struct {
	GameID            int64                      `json:"game_id"`
	ModuleDate        int                        `json:"module_date"`
	RandomSeed        int64                      `json:"random_seed"`
	BackupPath        string                     `json:"backup_path"`
	PostponedCompiled int                        `json:"postponed_compiled"`
	DayBegin          DayBeginSummary            `json:"day_begin"`
	Orders            orders.DayExecutionSummary `json:"orders"`
	DayEnd            DayEndSummary              `json:"day_end"`
	ReportsGenerated  int                        `json:"reports_generated"`
}

// newSeedBase returns a new secret base for a game's day seeds.
func newSeedBase() (int64, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return 0, fmt.Errorf("generate random seed base: %w", err)
	}
	return int64(binary.BigEndian.Uint64(b[:])>>1) | 1, nil
}

// daySeed derives a day's seed from the game's secret base and the path
// game/day, so a rerun of a day draws the same numbers while players, who
// never see the base, cannot work out a coming day's draws. The seed lies in
// legacy's range of 1 to 8640000.
//
// INTENT: legacy kept the same seed every day unless asked for a new one,
// so every day started with the same draws. The owner decided each day gets
// its own seed (#103).
func daySeed(base, gameID int64, day int) int64 {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d/%d/%d", base, gameID, day))
	return int64(binary.BigEndian.Uint64(sum[:8])%8640000) + 1
}

// StepPrepare implements msim_main.Simulation_Cycle_Preparation:
// acquires the game lock, enables WAL mode, advances current_module_date if the
// previous day finished, takes a pre-day SQLite backup, and derives and stores the
// day's RNG seed.
func StepPrepare(ctx context.Context, db DB, opts CycleOptions) (_ PrepareResult, err error) {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}

	if err := EnableWALMode(ctx, db); err != nil {
		return PrepareResult{}, err
	}
	if err := AcquireGameLock(ctx, db, opts.GameID, now); err != nil {
		return PrepareResult{}, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, ReleaseGameLock(ctx, db, opts.GameID))
		}
	}()

	st, err := LoadGameStatus(ctx, db, opts.GameID)
	if err != nil {
		return PrepareResult{}, err
	}

	nextDate := st.CurrentModuleDate
	if st.CurrentModuleDateUpdated && st.CurrentModuleDate > 0 {
		nextDate = st.CurrentModuleDate + 1
	} else if st.CurrentModuleDate <= 1 {
		nextDate = 1
	}

	if _, err := db.ExecContext(ctx, `
		UPDATE games
		SET current_module_date = ?, current_module_date_updated = 0
		WHERE id = ?
	`, nextDate, opts.GameID); err != nil {
		return PrepareResult{}, fmt.Errorf("advance module date: %w", err)
	}

	var backupPath string
	if !opts.SkipBackup && opts.BackupDir != "" {
		backupPath = filepath.Join(opts.BackupDir, fmt.Sprintf("game_%03d_day_%05d.sqlite", opts.GameID, nextDate-1))
		if err := BackupDatabase(ctx, db, backupPath); err != nil {
			return PrepareResult{}, err
		}
		if err := LogRemark(ctx, db, opts.GameID, nextDate, "Copied database backup to: "+backupPath, "sim: StepPrepare", now); err != nil {
			return PrepareResult{}, err
		}
	}

	var base int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(random_seed_base, 0) FROM games WHERE id = ?`, opts.GameID).Scan(&base); err != nil {
		return PrepareResult{}, fmt.Errorf("load random seed base: %w", err)
	}
	if base == 0 || opts.GenerateRandomSeed {
		if base, err = newSeedBase(); err != nil {
			return PrepareResult{}, err
		}
	}
	seed := opts.SeedOverride
	if seed == 0 {
		seed = daySeed(base, opts.GameID, nextDate)
	}
	if _, err := db.ExecContext(ctx, `UPDATE games SET random_seed_base = ?, random_seed_used = ? WHERE id = ?`, base, seed, opts.GameID); err != nil {
		return PrepareResult{}, fmt.Errorf("save random seed: %w", err)
	}

	if err := LogRemark(ctx, db, opts.GameID, nextDate,
		fmt.Sprintf("Starting simulation cycle for module date #%d (seed %d)", nextDate, seed),
		"sim: StepPrepare", now); err != nil {
		return PrepareResult{}, err
	}

	return PrepareResult{
		ModuleDate: nextDate,
		RandomSeed: seed,
		RNGState:   random.NewSeeded(float64(seed)).Seed(),
		BackupPath: backupPath,
	}, nil
}

// StepCompilePostponed compiles any postponed move_submissions whose
// compile_after_day <= moduleDate.
func StepCompilePostponed(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time) (compiled int, err error) {
	if now.IsZero() {
		now = time.Now()
	}
	err = orders.Atomically(ctx, db, func(db orders.DBExecer) error {
		compiled, err = compilePostponed(ctx, db, gameID, moduleDate, now)
		return err
	})
	return compiled, err
}

func compilePostponed(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time) (int, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, position_id, account_id, raw_move
		FROM move_submissions
		WHERE game_id = ? AND status = 'postponed' AND compile_after_day <= ?
		ORDER BY id
	`, gameID, moduleDate)
	if err != nil {
		return 0, err
	}

	type pendingSub struct {
		id         int64
		positionID int64
		accountID  int64
		rawMove    string
	}
	var subs []pendingSub
	for rows.Next() {
		var s pendingSub
		if err := rows.Scan(&s.id, &s.positionID, &s.accountID, &s.rawMove); err != nil {
			rows.Close() // the scan error is the one to report
			return 0, err
		}
		subs = append(subs, s)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}
	if len(subs) == 0 {
		return 0, nil
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		return 0, fmt.Errorf("load order catalog: %w", err)
	}
	cal, err := calendar.LoadForGame(ctx, db, gameID)
	if err != nil {
		return 0, fmt.Errorf("load calendar: %w", err)
	}
	comp := &orders.Compiler{Catalog: cat, Calendar: cal}
	compiledCount := 0

	for _, s := range subs {
		var altLang int
		var defRetries int
		var defUrgency int
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(alternative_language, 0), COALESCE(default_retries, 3), COALESCE(default_order_urgency, 0)
			FROM positions WHERE game_id = ? AND id = ?
		`, gameID, s.positionID).Scan(&altLang, &defRetries, &defUrgency)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return compiledCount, fmt.Errorf("load position %d: %w", s.positionID, err)
		}

		mv, readErr := cat.ReadMove(s.rawMove)
		if readErr != nil {
			if _, err := db.ExecContext(ctx, `
				UPDATE move_submissions SET status = 'rejected', rejection_reason = ? WHERE id = ?
			`, readErr.Error(), s.id); err != nil {
				return compiledCount, fmt.Errorf("reject move submission %d: %w", s.id, err)
			}
			continue
		}
		var nextOrderID int
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM scheduled_orders WHERE game_id = ?`, gameID).Scan(&nextOrderID); err != nil {
			return compiledCount, fmt.Errorf("next scheduled order id: %w", err)
		}

		res := comp.Compile(mv, orders.Position{
			German:       altLang != 0,
			Today:        moduleDate,
			Urgent:       defUrgency != 0,
			Retries:      defRetries,
			FirstOrderID: nextOrderID,
		})

		for _, ord := range res.Orders {
			if _, err := db.ExecContext(ctx, `
				INSERT INTO scheduled_orders (
					game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
					module_day, retries_left, repeats_left, default_urgency,
					condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
					failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
				) VALUES (?, ?, ?, ?, 0, 0, ?, ?, ?, ?, ?, ?, 0, ?, 0, 0, 0, 0)
			`, gameID, ord.ID, s.positionID, ord.Code, ord.Day, ord.Retries, ord.Repeats,
				boolToInt(ord.Urgent), ord.Condition, ord.Order, ord.FirstRuntimeParam); err != nil {
				return compiledCount, fmt.Errorf("schedule order %d from move submission %d: %w", ord.ID, s.id, err)
			}
		}

		if _, err := db.ExecContext(ctx, `
			UPDATE move_submissions
			SET status = 'compiled', compiled_on_day = ?, order_count = ?, syntax_errors = ?,
			    report_english = ?, report_german = ?
			WHERE id = ?
		`, moduleDate, res.OrderCount, res.SyntaxErrors, joinOrderReport(res.Report, false), joinOrderReport(res.Report, true), s.id); err != nil {
			return compiledCount, fmt.Errorf("mark move submission %d compiled: %w", s.id, err)
		}
		compiledCount++
	}

	err = LogRemark(ctx, db, gameID, moduleDate, fmt.Sprintf("Compiled %d postponed move submission(s)", compiledCount), "sim: StepCompilePostponed", now)
	return compiledCount, err
}

// StepDayBegin runs beginning-of-day resets for the game.
func StepDayBegin(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time) (DayBeginSummary, error) {
	if now.IsZero() {
		now = time.Now()
	}
	cal, err := calendar.LoadForGame(ctx, db, gameID)
	if err != nil {
		return DayBeginSummary{}, fmt.Errorf("load calendar: %w", err)
	}
	if err := SetSimulationStatus(ctx, db, gameID, StatusParallelDayBegin); err != nil {
		return DayBeginSummary{}, err
	}
	var summary DayBeginSummary
	err = orders.Atomically(ctx, db, func(db orders.DBExecer) error {
		var err error
		if summary, err = DayBegin(ctx, db, gameID, moduleDate, cal); err != nil {
			return err
		}
		return LogRemark(ctx, db, gameID, moduleDate,
			fmt.Sprintf("Beginning-of-day resets complete (%d characters, %d soldier units, %d duties)",
				summary.CharactersReset, summary.SoldierUnitsReset, summary.DutiesApplied),
			"sim: StepDayBegin", now)
	})
	return summary, errors.Join(err, SetSimulationStatus(ctx, db, gameID, StatusRunning))
}

// StepExecuteOrders runs scheduled orders for moduleDate through
// orders.Executor, drawing from the day's random sequence where rngState
// leaves it.
func StepExecuteOrders(ctx context.Context, db DB, gameID int64, moduleDate int, rngState uint32, now time.Time, registerActions func(*orders.Executor, *random.RNG)) (ExecuteOrdersResult, error) {
	if now.IsZero() {
		now = time.Now()
	}
	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		return ExecuteOrdersResult{}, fmt.Errorf("load order catalog: %w", err)
	}
	if err := SetSimulationStatus(ctx, db, gameID, StatusParallelOrderExec); err != nil {
		return ExecuteOrdersResult{}, err
	}
	if registerActions == nil {
		registerActions = RegisterAllActions
	}
	var res ExecuteOrdersResult
	err = orders.Atomically(ctx, db, func(db orders.DBExecer) error {
		rng := random.New()
		rng.SetSeed(rngState)
		exec := orders.NewExecutor(cat, db, gameID, moduleDate)
		registerActions(exec, rng)
		s, err := exec.ExecuteDay(ctx)
		if s != nil {
			res.Orders = *s
		}
		if err != nil {
			return err
		}
		res.RNGState = rng.Seed()
		return LogRemark(ctx, db, gameID, moduleDate,
			fmt.Sprintf("Order execution complete (examined=%d, executed=%d, unported=%d)",
				res.Orders.Examined, res.Orders.Executed, len(res.Orders.Unported)),
			"sim: StepExecuteOrders", now)
	})
	return res, errors.Join(err, SetSimulationStatus(ctx, db, gameID, StatusRunning))
}

// StepDayEnd runs end-of-day checks for the game, continuing the day's
// random sequence where rngState leaves it.
func StepDayEnd(ctx context.Context, db DB, gameID int64, moduleDate int, rngState uint32, now time.Time) (DayEndSummary, error) {
	if now.IsZero() {
		now = time.Now()
	}
	if err := SetSimulationStatus(ctx, db, gameID, StatusParallelDayEnd); err != nil {
		return DayEndSummary{}, err
	}
	var summary DayEndSummary
	err := orders.Atomically(ctx, db, func(db orders.DBExecer) error {
		rng := random.New()
		rng.SetSeed(rngState)
		var err error
		if summary, err = DayEnd(ctx, db, gameID, moduleDate, rng); err != nil {
			return err
		}
		return LogRemark(ctx, db, gameID, moduleDate,
			fmt.Sprintf("End-of-day checks complete (payments=%d, aged=%d, supply=%d, starving=%d)",
				summary.PaymentsProcessed, summary.CharactersAged, summary.SupplyCharactersChecked, summary.SupplyStarving),
			"sim: StepDayEnd", now)
	})
	return summary, errors.Join(err, SetSimulationStatus(ctx, db, gameID, StatusRunning))
}

// StepGenerateReports generates reports for active positions in gameID (or
// only positionIDs if non-empty) and records the day in game_move_logs.
func StepGenerateReports(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time, positionIDs []int64) (generated int, err error) {
	if now.IsZero() {
		now = time.Now()
	}
	err = orders.Atomically(ctx, db, func(db orders.DBExecer) error {
		generated, err = generateReports(ctx, db, gameID, moduleDate, now, positionIDs)
		return err
	})
	return generated, err
}

func generateReports(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time, positionIDs []int64) (int, error) {
	filter := make(map[int64]bool, len(positionIDs))
	for _, pid := range positionIDs {
		filter[pid] = true
	}
	rows, err := db.QueryContext(ctx, `
		SELECT p.id, COALESCE(p.alternative_language, 0)
		FROM positions p
		WHERE p.game_id = ?
		  AND EXISTS (
			SELECT 1 FROM characters c
			WHERE c.game_id = p.game_id AND c.ordering_game_position = p.id
		  )
		ORDER BY p.id
	`, gameID)
	if err != nil {
		return 0, err
	}
	type posLang struct {
		id     int64
		german bool
	}
	var positions []posLang
	for rows.Next() {
		var p posLang
		var alt int
		if err := rows.Scan(&p.id, &alt); err != nil {
			rows.Close() // the scan error is the one to report
			return 0, err
		}
		if len(filter) > 0 && !filter[p.id] {
			continue
		}
		p.german = alt != 0
		positions = append(positions, p)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return 0, err
	}

	generated := 0
	for _, p := range positions {
		lang := text.English
		if p.german {
			lang = text.German
		}
		if _, err := reports.Generate(ctx, db, gameID, p.id, reports.GenerateOptions{Lang: lang}); err != nil {
			return generated, fmt.Errorf("generate report for game %d pos %d: %w", gameID, p.id, err)
		}
		generated++
	}

	if err := LogMove(ctx, db, gameID, moduleDate, generated, now); err != nil {
		return generated, err
	}
	err = LogRemark(ctx, db, gameID, moduleDate,
		fmt.Sprintf("Generated %d player report(s)", generated),
		"sim: StepGenerateReports", now)
	return generated, err
}

// StepFinalize marks the module date as updated and releases the game lock.
func StepFinalize(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time) error {
	if now.IsZero() {
		now = time.Now()
	}
	return orders.Atomically(ctx, db, func(db orders.DBExecer) error {
		if _, err := db.ExecContext(ctx, `
			UPDATE games
			SET current_module_date_updated = 1, simulation_status_id = ?, locked_at = NULL
			WHERE id = ?
		`, StatusIdle, gameID); err != nil {
			return fmt.Errorf("finalize simulation day: %w", err)
		}
		return LogRemark(ctx, db, gameID, moduleDate,
			fmt.Sprintf("Simulation cycle for module date #%d finished successfully.", moduleDate),
			"sim: StepFinalize", now)
	})
}

// RunDay executes all 7 stages of a single simulation day synchronously.
func RunDay(ctx context.Context, db DB, opts CycleOptions) (out CycleResult, err error) {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	out.GameID = opts.GameID

	prep, err := StepPrepare(ctx, db, opts)
	if err != nil {
		return out, err
	}
	out.ModuleDate = prep.ModuleDate
	out.RandomSeed = prep.RandomSeed
	out.BackupPath = prep.BackupPath

	// Ensure the game lock is always released if any later step fails.
	defer func() {
		if err != nil {
			err = errors.Join(err, ReleaseGameLock(ctx, db, opts.GameID))
		}
	}()

	postponed, err := StepCompilePostponed(ctx, db, opts.GameID, prep.ModuleDate, now)
	if err != nil {
		return out, err
	}
	out.PostponedCompiled = postponed

	dayBegin, err := StepDayBegin(ctx, db, opts.GameID, prep.ModuleDate, now)
	if err != nil {
		return out, err
	}
	out.DayBegin = dayBegin

	executed, err := StepExecuteOrders(ctx, db, opts.GameID, prep.ModuleDate, prep.RNGState, now, opts.RegisterActions)
	if err != nil {
		return out, err
	}
	out.Orders = executed.Orders

	dayEnd, err := StepDayEnd(ctx, db, opts.GameID, prep.ModuleDate, executed.RNGState, now)
	if err != nil {
		return out, err
	}
	out.DayEnd = dayEnd

	if !opts.SkipReports {
		reps, err := StepGenerateReports(ctx, db, opts.GameID, prep.ModuleDate, now, opts.ReportPositionIDs)
		if err != nil {
			return out, err
		}
		out.ReportsGenerated = reps
	}

	if err := StepFinalize(ctx, db, opts.GameID, prep.ModuleDate, now); err != nil {
		return out, err
	}
	return out, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func joinOrderReport(lines []orders.Text, german bool) string {
	out := make([]string, 0, len(lines))
	for _, l := range lines {
		if german {
			out = append(out, l.German)
		} else {
			out = append(out, l.English)
		}
	}
	return strings.Join(out, "\n")
}
