package sim

import (
	"context"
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
	GameID             int64
	GenerateRandomSeed bool
	SeedOverride       int64
	BackupDir          string
	SkipBackup         bool
	SkipReports        bool
	ReportPositionIDs  []int64
	Now                time.Time
	RegisterActions    func(*orders.Executor)
}

// PrepareResult is returned by StepPrepare and carried into subsequent workflow steps.
type PrepareResult struct {
	ModuleDate int    `json:"module_date"`
	RandomSeed int64  `json:"random_seed"`
	BackupPath string `json:"backup_path"`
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

// StepPrepare implements msim_main.Simulation_Cycle_Preparation:
// acquires the game lock, enables WAL mode, advances current_module_date if the
// previous day finished, takes a pre-day SQLite backup, and selects/stores the
// daily RNG seed.
func StepPrepare(ctx context.Context, db DB, opts CycleOptions) (PrepareResult, error) {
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

	st, err := LoadGameStatus(ctx, db, opts.GameID)
	if err != nil {
		_ = ReleaseGameLock(ctx, db, opts.GameID)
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
		_ = ReleaseGameLock(ctx, db, opts.GameID)
		return PrepareResult{}, fmt.Errorf("advance module date: %w", err)
	}

	var backupPath string
	if !opts.SkipBackup && opts.BackupDir != "" {
		backupPath = filepath.Join(opts.BackupDir, fmt.Sprintf("game_%03d_day_%05d.sqlite", opts.GameID, nextDate-1))
		if err := BackupDatabase(ctx, db, backupPath); err != nil {
			_ = ReleaseGameLock(ctx, db, opts.GameID)
			return PrepareResult{}, err
		}
		_ = LogRemark(ctx, db, opts.GameID, nextDate, "Copied database backup to: "+backupPath, "sim: StepPrepare", now)
	}

	seed := st.RandomSeedUsed
	switch {
	case opts.SeedOverride != 0:
		seed = opts.SeedOverride
	case seed == 0 || opts.GenerateRandomSeed:
		seed = (now.UnixMilli() % 8640000) + 1
	}
	if _, err := db.ExecContext(ctx, `UPDATE games SET random_seed_used = ? WHERE id = ?`, seed, opts.GameID); err != nil {
		_ = ReleaseGameLock(ctx, db, opts.GameID)
		return PrepareResult{}, fmt.Errorf("save random seed: %w", err)
	}

	_ = LogRemark(ctx, db, opts.GameID, nextDate,
		fmt.Sprintf("Starting simulation cycle for module date #%d (seed %d)", nextDate, seed),
		"sim: StepPrepare", now)

	return PrepareResult{
		ModuleDate: nextDate,
		RandomSeed: seed,
		BackupPath: backupPath,
	}, nil
}

// StepCompilePostponed compiles any postponed move_submissions whose
// compile_after_day <= moduleDate.
func StepCompilePostponed(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time) (int, error) {
	if now.IsZero() {
		now = time.Now()
	}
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
			rows.Close()
			return 0, err
		}
		subs = append(subs, s)
	}
	rows.Close()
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
		_ = db.QueryRowContext(ctx, `
			SELECT COALESCE(alternative_language, 0), COALESCE(default_retries, 3), COALESCE(default_order_urgency, 0)
			FROM positions WHERE game_id = ? AND id = ?
		`, gameID, s.positionID).Scan(&altLang, &defRetries, &defUrgency)

		mv, err := cat.ReadMove(s.rawMove)
		if err != nil {
			_, _ = db.ExecContext(ctx, `
				UPDATE move_submissions SET status = 'rejected', rejection_reason = ? WHERE id = ?
			`, err.Error(), s.id)
			continue
		}
		var nextOrderID int
		_ = db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM scheduled_orders WHERE game_id = ?`, gameID).Scan(&nextOrderID)

		res := comp.Compile(mv, orders.Position{
			German:       altLang != 0,
			Today:        moduleDate,
			Urgent:       defUrgency != 0,
			Retries:      defRetries,
			FirstOrderID: nextOrderID,
		})

		for _, ord := range res.Orders {
			_, _ = db.ExecContext(ctx, `
				INSERT INTO scheduled_orders (
					game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
					module_day, retries_left, repeats_left, default_urgency,
					condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
					failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
				) VALUES (?, ?, ?, ?, 0, 0, ?, ?, ?, ?, ?, ?, 0, ?, 0, 0, 0, 0)
			`, gameID, ord.ID, s.positionID, ord.Code, ord.Day, ord.Retries, ord.Repeats,
				boolToInt(ord.Urgent), ord.Condition, ord.Order, ord.FirstRuntimeParam)
		}

		_, _ = db.ExecContext(ctx, `
			UPDATE move_submissions
			SET status = 'compiled', compiled_on_day = ?, order_count = ?, syntax_errors = ?,
			    report_english = ?, report_german = ?
			WHERE id = ?
		`, moduleDate, res.OrderCount, res.SyntaxErrors, joinOrderReport(res.Report, false), joinOrderReport(res.Report, true), s.id)
		compiledCount++
	}

	_ = LogRemark(ctx, db, gameID, moduleDate, fmt.Sprintf("Compiled %d postponed move submission(s)", compiledCount), "sim: StepCompilePostponed", now)
	return compiledCount, nil
}

// StepDayBegin runs beginning-of-day resets for the game.
func StepDayBegin(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time) (DayBeginSummary, error) {
	if now.IsZero() {
		now = time.Now()
	}
	_ = SetSimulationStatus(ctx, db, gameID, StatusParallelDayBegin)
	cal, err := calendar.LoadForGame(ctx, db, gameID)
	if err != nil {
		return DayBeginSummary{}, fmt.Errorf("load calendar: %w", err)
	}
	summary, err := DayBegin(ctx, db, gameID, moduleDate, cal)
	_ = SetSimulationStatus(ctx, db, gameID, StatusRunning)
	if err != nil {
		return summary, err
	}
	_ = LogRemark(ctx, db, gameID, moduleDate,
		fmt.Sprintf("Beginning-of-day resets complete (%d characters, %d soldier units, %d duties)",
			summary.CharactersReset, summary.SoldierUnitsReset, summary.DutiesApplied),
		"sim: StepDayBegin", now)
	return summary, nil
}

// StepExecuteOrders runs scheduled orders for moduleDate through orders.Executor.
func StepExecuteOrders(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time, registerActions func(*orders.Executor)) (orders.DayExecutionSummary, error) {
	if now.IsZero() {
		now = time.Now()
	}
	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		return orders.DayExecutionSummary{}, fmt.Errorf("load order catalog: %w", err)
	}
	_ = SetSimulationStatus(ctx, db, gameID, StatusParallelOrderExec)
	exec := orders.NewExecutor(cat, db, gameID, moduleDate)
	if registerActions != nil {
		registerActions(exec)
	} else {
		RegisterAllActions(exec, random.New())
	}
	summary, err := exec.ExecuteDay(ctx)
	_ = SetSimulationStatus(ctx, db, gameID, StatusRunning)
	if err != nil {
		if summary != nil {
			return *summary, err
		}
		return orders.DayExecutionSummary{}, err
	}
	_ = LogRemark(ctx, db, gameID, moduleDate,
		fmt.Sprintf("Order execution complete (examined=%d, executed=%d, unported=%d)",
			summary.Examined, summary.Executed, len(summary.Unported)),
		"sim: StepExecuteOrders", now)
	return *summary, nil
}

// StepDayEnd runs end-of-day checks for the game with the deterministic daily RNG seed.
func StepDayEnd(ctx context.Context, db DB, gameID int64, moduleDate int, seed int64, now time.Time) (DayEndSummary, error) {
	if now.IsZero() {
		now = time.Now()
	}
	_ = SetSimulationStatus(ctx, db, gameID, StatusParallelDayEnd)
	rng := random.New()
	rng.Reset(float64(seed))
	summary, err := DayEnd(ctx, db, gameID, moduleDate, rng)
	_ = SetSimulationStatus(ctx, db, gameID, StatusRunning)
	if err != nil {
		return summary, err
	}
	_ = LogRemark(ctx, db, gameID, moduleDate,
		fmt.Sprintf("End-of-day checks complete (payments=%d, aged=%d, supply=%d, starving=%d)",
			summary.PaymentsProcessed, summary.CharactersAged, summary.SupplyCharactersChecked, summary.SupplyStarving),
		"sim: StepDayEnd", now)
	return summary, nil
}

// StepGenerateReports generates reports for active positions in gameID (or
// only positionIDs if non-empty) and records the day in game_move_logs.
func StepGenerateReports(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time, positionIDs []int64) (int, error) {
	if now.IsZero() {
		now = time.Now()
	}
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
			rows.Close()
			return 0, err
		}
		if len(filter) > 0 && !filter[p.id] {
			continue
		}
		p.german = alt != 0
		positions = append(positions, p)
	}
	rows.Close()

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
	_ = LogRemark(ctx, db, gameID, moduleDate,
		fmt.Sprintf("Generated %d player report(s)", generated),
		"sim: StepGenerateReports", now)
	return generated, nil
}

// StepFinalize marks the module date as updated and releases the game lock.
func StepFinalize(ctx context.Context, db DB, gameID int64, moduleDate int, now time.Time) error {
	if now.IsZero() {
		now = time.Now()
	}
	if _, err := db.ExecContext(ctx, `
		UPDATE games
		SET current_module_date_updated = 1, simulation_status_id = ?, locked_at = NULL
		WHERE id = ?
	`, StatusIdle, gameID); err != nil {
		return fmt.Errorf("finalize simulation day: %w", err)
	}
	_ = LogRemark(ctx, db, gameID, moduleDate,
		fmt.Sprintf("Simulation cycle for module date #%d finished successfully.", moduleDate),
		"sim: StepFinalize", now)
	return nil
}

// RunDay executes all 7 stages of a single simulation day synchronously.
func RunDay(ctx context.Context, db DB, opts CycleOptions) (CycleResult, error) {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	var out CycleResult
	out.GameID = opts.GameID

	prep, err := StepPrepare(ctx, db, opts)
	if err != nil {
		return out, err
	}
	out.ModuleDate = prep.ModuleDate
	out.RandomSeed = prep.RandomSeed
	out.BackupPath = prep.BackupPath

	// Ensure the game lock is always released if any later step fails.
	failed := true
	defer func() {
		if failed {
			_ = ReleaseGameLock(ctx, db, opts.GameID)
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

	ordSummary, err := StepExecuteOrders(ctx, db, opts.GameID, prep.ModuleDate, now, opts.RegisterActions)
	if err != nil {
		return out, err
	}
	out.Orders = ordSummary

	dayEnd, err := StepDayEnd(ctx, db, opts.GameID, prep.ModuleDate, prep.RandomSeed, now)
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
	failed = false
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
