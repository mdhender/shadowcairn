package sim

import (
	"context"
	"database/sql"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"app/game/calendar"
	"app/game/orders"
	"app/game/random"
	"app/game/reports"
	"app/game/text"
	_ "modernc.org/sqlite"
)

func copyAppDBToTemp(t *testing.T) (*sql.DB, string) {
	t.Helper()
	srcPath := filepath.Join("..", "..", "storage", "database.sqlite")
	src, err := os.Open(srcPath)
	if err != nil {
		t.Skip("application database not present")
	}
	defer src.Close()

	dstPath := filepath.Join(t.TempDir(), "test_game.sqlite")
	dst, err := os.Create(dstPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		t.Fatal(err)
	}
	if err := dst.Close(); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", dstPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, dstPath
}

// runScheduledOrders applies setup to a fresh copy of the app database, schedules each
// order line for position 5 on day 172 with IDs from 99600, and executes the day.
func runScheduledOrders(t *testing.T, setup string, orderLines ...string) *orders.DayExecutionSummary {
	t.Helper()
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	if strings.TrimSpace(setup) != "" {
		if _, err := db.ExecContext(ctx, setup); err != nil {
			t.Fatal(err)
		}
	}
	for i, line := range orderLines {
		code, _, _ := strings.Cut(line, "(")
		if _, err := db.ExecContext(ctx, `
			INSERT INTO scheduled_orders (
				game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
				module_day, retries_left, repeats_left, default_urgency,
				condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
				failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
			) VALUES (10, ?, 5, ?, 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0)
		`, 99600+i, code, line); err != nil {
			t.Fatal(err)
		}
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(505))
	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	return summary
}

// runCompiledMove compiles lines as position 5's move for day 172, the way
// players write them with $ constants, schedules the orders and executes the day.
func runCompiledMove(t *testing.T, db *sql.DB, lines ...string) (*orders.Result, *orders.DayExecutionSummary) {
	t.Helper()
	ctx := context.Background()
	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	cal, err := calendar.LoadForGame(ctx, db, 10)
	if err != nil {
		t.Fatal(err)
	}
	mv, err := cat.ReadMove("begin_Mys(10,5,\"P\",5,\"pw\")\n" + strings.Join(lines, "\n") + "\nend_Mys()\n")
	if err != nil {
		t.Fatal(err)
	}
	res := (&orders.Compiler{Catalog: cat, Calendar: cal}).Compile(mv, orders.Position{Today: 172, FirstOrderID: 99700})
	if res.SyntaxErrors != 0 || len(res.Orders) != len(lines) {
		t.Fatalf("compiled %d orders with %d syntax errors:\n%s", len(res.Orders), res.SyntaxErrors, res.ReportText(false))
	}
	for _, ord := range res.Orders {
		if _, err := db.ExecContext(ctx, `
			INSERT INTO scheduled_orders (
				game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
				module_day, retries_left, repeats_left, default_urgency,
				condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
				failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
			) VALUES (10, ?, 5, ?, 0, 0, ?, 0, 0, 0, ?, ?, 0, ?, 0, 0, 0, 0)
		`, ord.ID, ord.Code, ord.Day, ord.Condition, ord.Order, ord.FirstRuntimeParam); err != nil {
			t.Fatal(err)
		}
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(505))
	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	return res, summary
}

func TestAttributeEffectFactorAndCurrentDate(t *testing.T) {
	if got := AttributeEffectFactor(3.0); math.Abs(got-1.0) > 1e-9 {
		t.Errorf("AttributeEffectFactor(3) = %v, want 1.0", got)
	}
	// cd_MAX_EFFECT_FACTOR is 10000, so the factor is attribute/3 between
	// 3/10000 and 30000, and 1/10000 below.
	if got := AttributeEffectFactor(0.5); math.Abs(got-0.5/3.0) > 1e-9 {
		t.Errorf("AttributeEffectFactor(0.5) = %v, want 1/6", got)
	}
	if got := AttributeEffectFactor(12.0); math.Abs(got-4.0) > 1e-9 {
		t.Errorf("AttributeEffectFactor(12) = %v, want 4", got)
	}
	if got := AttributeEffectFactor(0.0002); math.Abs(got-1.0/10000) > 1e-12 {
		t.Errorf("AttributeEffectFactor(0.0002) = %v, want 1/10000", got)
	}
	if got := CurrentDate(171, 0); got != 171 {
		t.Errorf("CurrentDate(171, 0) = %d, want 171", got)
	}
	if got := CurrentDate(171, 2.0); got != 170 {
		t.Errorf("CurrentDate(171, 2.0) = %d, want 170", got)
	}
	if got := CurrentDate(171, 2.5); got != 169 {
		t.Errorf("CurrentDate(171, 2.5) = %d, want 169", got)
	}
}

func TestDayBeginDailyTimeFollowsAmbitiousTrait(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Game 10: 4067 ambitious, 7302 extremely ambitious, 93008 lazy,
	// 7314 extremely lazy, 6501 ambitious but momentarily forgotten, 2 neither.
	if _, err := db.ExecContext(ctx, `UPDATE characters SET time_left = 0 WHERE game_id = 10`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `
		UPDATE character_x_character_traits SET momentarily_forgotten = 1
		WHERE game_id = 10 AND character_id = 6501 AND character_trait_id = 13
	`); err != nil {
		t.Fatal(err)
	}

	if err := orders.Atomically(ctx, db, func(db orders.DBExecer) error {
		_, err := resetCharactersDayBegin(ctx, db, 10, 0)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	want := map[int64]float64{
		4067:  4.0 / 3,
		7302:  5.0 / 3,
		93008: 2.0 / 3,
		7314:  1.0 / 3,
		6501:  1,
		2:     1,
	}
	for id, w := range want {
		var got float64
		if err := db.QueryRowContext(ctx, `SELECT time_left FROM characters WHERE game_id = 10 AND id = ?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if math.Abs(got-w) > 1e-9 {
			t.Errorf("character %d time_left = %v, want %v", id, got, w)
		}
	}
}

func TestGameLockAndBackup(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	now := time.Date(2004, 11, 22, 0, 5, 0, 0, time.UTC)

	if err := EnableWALMode(ctx, db); err != nil {
		t.Fatalf("EnableWALMode: %v", err)
	}
	if err := AcquireGameLock(ctx, db, 10, now); err != nil {
		t.Fatalf("AcquireGameLock: %v", err)
	}
	locked, err := IsGameLocked(ctx, db, 10)
	if err != nil || !locked {
		t.Fatalf("IsGameLocked = (%v, %v), want (true, nil)", locked, err)
	}
	if err := AcquireGameLock(ctx, db, 10, now); err == nil {
		t.Fatal("expected second AcquireGameLock to fail while locked")
	}
	if err := ReleaseGameLock(ctx, db, 10); err != nil {
		t.Fatalf("ReleaseGameLock: %v", err)
	}
	locked, err = IsGameLocked(ctx, db, 10)
	if err != nil || locked {
		t.Fatalf("IsGameLocked after release = (%v, %v), want (false, nil)", locked, err)
	}

	backupPath := filepath.Join(t.TempDir(), "backup.sqlite")
	if err := BackupDatabase(ctx, db, backupPath); err != nil {
		t.Fatalf("BackupDatabase: %v", err)
	}
	info, err := os.Stat(backupPath)
	if err != nil || info.Size() == 0 {
		t.Fatalf("backup file invalid: err=%v, info=%v", err, info)
	}
}

func TestQuietDayStepMatchesRunde040Oracle(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	backupDir := filepath.Join(t.TempDir(), "backups")
	now := time.Date(2004, 11, 22, 0, 5, 0, 0, time.UTC)

	// Record pre-step state for Pos0005 characters (93012..93017).
	type charSnap struct {
		age          float64
		paymentsMade float64
		health       float64
		freshness    float64
	}
	before := make(map[int64]charSnap)
	rows, err := db.QueryContext(ctx, `
		SELECT id, COALESCE(age, 0), COALESCE(payments_made, 0), COALESCE(current_health, 0), COALESCE(current_freshness, 0)
		FROM characters
		WHERE game_id = 10 AND id BETWEEN 93012 AND 93017
	`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int64
		var s charSnap
		if err := rows.Scan(&id, &s.age, &s.paymentsMade, &s.health, &s.freshness); err != nil {
			t.Fatal(err)
		}
		before[id] = s
	}
	rows.Close()

	res, err := RunDay(ctx, db, CycleOptions{
		GameID:            10,
		SeedOverride:      12345,
		BackupDir:         backupDir,
		ReportPositionIDs: []int64{5},
		Now:               now,
	})
	if err != nil {
		t.Fatalf("RunDay: %v", err)
	}

	if res.ModuleDate != 172 {
		t.Errorf("ModuleDate = %d, want 172", res.ModuleDate)
	}
	if res.BackupPath == "" {
		t.Error("expected BackupPath to be populated")
	}
	if _, err := os.Stat(res.BackupPath); err != nil {
		t.Errorf("backup missing at %s: %v", res.BackupPath, err)
	}
	if res.DayBegin.CharactersReset == 0 {
		t.Error("expected DayBegin.CharactersReset > 0")
	}
	if res.DayEnd.PaymentsProcessed == 0 {
		t.Error("expected DayEnd.PaymentsProcessed > 0")
	}
	if res.ReportsGenerated == 0 {
		t.Error("expected ReportsGenerated > 0")
	}

	// Verify lock released and module date updated.
	st, err := LoadGameStatus(ctx, db, 10)
	if err != nil {
		t.Fatal(err)
	}
	if st.SimulationStatusID != StatusIdle {
		t.Errorf("SimulationStatusID = %d, want StatusIdle", st.SimulationStatusID)
	}
	if st.CurrentModuleDate != 172 || !st.CurrentModuleDateUpdated {
		t.Errorf("game date = (%d, updated=%v), want (172, true)", st.CurrentModuleDate, st.CurrentModuleDateUpdated)
	}

	// Verify Pos0005 hired characters (93013..93017) payments_made decreased by 50/30
	// matching Runde039 -> Runde040 oracle (-1.66667 per day) and age increased by 1/360.
	for id := int64(93012); id <= 93017; id++ {
		var after charSnap
		if err := db.QueryRowContext(ctx, `
			SELECT COALESCE(age, 0), COALESCE(payments_made, 0), COALESCE(current_health, 0), COALESCE(current_freshness, 0)
			FROM characters WHERE game_id = 10 AND id = ?
		`, id).Scan(&after.age, &after.paymentsMade, &after.health, &after.freshness); err != nil {
			t.Fatal(err)
		}
		if math.Abs((after.age-before[id].age)-(1.0/360.0)) > 1e-6 {
			t.Errorf("char %d age delta = %v, want %v", id, after.age-before[id].age, 1.0/360.0)
		}
		wantPayDelta := 0.0
		if id >= 93013 {
			wantPayDelta = -50.0 / 30.0
		}
		if math.Abs((after.paymentsMade-before[id].paymentsMade)-wantPayDelta) > 1e-4 {
			t.Errorf("char %d payments_made delta = %v, want %v", id, after.paymentsMade-before[id].paymentsMade, wantPayDelta)
		}
	}

	// Verify game_move_logs recorded day 172.
	var loggedReports int
	if err := db.QueryRowContext(ctx, `SELECT moves_sent_out FROM game_move_logs WHERE game_id = 10 AND game_date = 172`).Scan(&loggedReports); err != nil {
		t.Fatalf("game_move_logs missing day 172: %v", err)
	}
	if loggedReports != res.ReportsGenerated {
		t.Errorf("game_move_logs.moves_sent_out = %d, want %d", loggedReports, res.ReportsGenerated)
	}

	// Verify Pos0005 report generates cleanly for day 172.
	rpt, err := reports.Generate(ctx, db, 10, 5, reports.GenerateOptions{Lang: text.German})
	if err != nil {
		t.Fatalf("reports.Generate after day step: %v", err)
	}
	if rpt.ReportDate != 172 {
		t.Errorf("rpt.ReportDate = %d, want 172", rpt.ReportDate)
	}
	if len(rpt.Characters) != 6 || len(rpt.Groups) != 3 {
		t.Errorf("unexpected Pos0005 report counts: chars=%d groups=%d", len(rpt.Characters), len(rpt.Groups))
	}
}

func TestMultiDayGameSimulation(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	now := time.Date(2004, 11, 22, 0, 5, 0, 0, time.UTC)

	// Schedule orders across 3 consecutive days (172, 173, 174).
	_, err := db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99991, 5, 'FOR',  0, 0, 172, 0, 0, 0, '', 'FOR(172,0,0,"c#93015",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99992, 5, 'ODDJ', 0, 0, 173, 0, 0, 0, '', 'ODDJ(173,0,0,"c#93013",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99993, 5, 'REST', 0, 0, 174, 0, 0, 0, '', 'REST(174,0,0,"c#93012",0.5)', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
	}

	for day := 172; day <= 174; day++ {
		res, err := RunDay(ctx, db, CycleOptions{
			GameID:            10,
			SeedOverride:      int64(day * 100),
			SkipBackup:        true,
			ReportPositionIDs: []int64{5},
			Now:               now.Add(time.Duration(day-172) * 24 * time.Hour),
		})
		if err != nil {
			t.Fatalf("RunDay(%d): %v", day, err)
		}
		if res.ModuleDate != day {
			t.Errorf("RunDay(%d) ModuleDate = %d", day, res.ModuleDate)
		}
		if res.Orders.Executed != 1 {
			t.Errorf("RunDay(%d) Orders.Executed = %d, want 1", day, res.Orders.Executed)
		}
	}

	st, err := LoadGameStatus(ctx, db, 10)
	if err != nil || st.CurrentModuleDate != 174 || st.SimulationStatusID != StatusIdle {
		t.Errorf("final game status = (%+v, %v), want day=174 idle", st, err)
	}
}

func TestFailedStepKeepsNoneOfItsWrites(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	// Day-begin resets characters before soldier units, so failing the soldier
	// units leaves the character resets to roll back.
	if _, err := db.ExecContext(ctx, `
		CREATE TRIGGER fail_soldier_units BEFORE UPDATE ON soldier_units
		BEGIN SELECT RAISE(ABORT, 'soldier units are read-only'); END;
	`); err != nil {
		t.Fatal(err)
	}
	const charactersSQL = `SELECT TOTAL(time_left), TOTAL(current_freshness), TOTAL(current_health) FROM characters WHERE game_id = 10`
	var before, after [3]float64
	if err := db.QueryRowContext(ctx, charactersSQL).Scan(&before[0], &before[1], &before[2]); err != nil {
		t.Fatal(err)
	}

	_, err := StepDayBegin(ctx, db, 10, 172, time.Date(2004, 11, 22, 0, 5, 0, 0, time.UTC))
	if err == nil || !strings.Contains(err.Error(), "soldier units are read-only") {
		t.Fatalf("StepDayBegin error = %v, want the soldier unit failure", err)
	}

	if err := db.QueryRowContext(ctx, charactersSQL).Scan(&after[0], &after[1], &after[2]); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("character time, freshness and health totals = %v after the failed step, want %v unchanged", after, before)
	}
}

func TestRunDayReportsDatabaseErrorsAndReleasesLock(t *testing.T) {
	for _, tc := range []struct{ setup, want string }{
		{`CREATE TRIGGER fail_logs BEFORE INSERT ON simulation_logs
		  BEGIN SELECT RAISE(ABORT, 'simulation log is read-only'); END;`, "simulation log is read-only"},
		{`ALTER TABLE race_x_terrain_types RENAME COLUMN hostility TO hostility_old`, "hostility"},
	} {
		db, _ := copyAppDBToTemp(t)
		ctx := context.Background()
		if _, err := db.ExecContext(ctx, tc.setup); err != nil {
			t.Fatal(err)
		}
		_, err := RunDay(ctx, db, CycleOptions{GameID: 10, SeedOverride: 12345, SkipBackup: true, SkipReports: true,
			Now: time.Date(2004, 11, 22, 0, 5, 0, 0, time.UTC)})
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("RunDay error = %v, want one mentioning %q", err, tc.want)
		}
		if locked, err := IsGameLocked(ctx, db, 10); err != nil || locked {
			t.Errorf("IsGameLocked after failed day = (%v, %v), want (false, nil)", locked, err)
		}
	}
}

// Order execution draws from the sequence the day's seed starts and hands
// on where it stopped, so Gwynna's odd jobs pay the same for the same seed
// and differently for another.
func TestOrdersDrawFromTheDaysSeed(t *testing.T) {
	pay := func(seed float64) (float64, uint32) {
		t.Helper()
		db, _ := copyAppDBToTemp(t)
		ctx := context.Background()
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET time_left = 1.0, current_health = 1.0, current_freshness = 1.0 WHERE game_id = 10 AND id = 93013;
			UPDATE characters SET group_id = 0, soul_in_group_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93013;
			INSERT INTO scheduled_orders (
				game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
				module_day, retries_left, repeats_left, default_urgency,
				condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
				failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
			) VALUES (10, 99103, 5, 'ODDJ', 0, 0, 172, 0, 0, 0, '', 'ODDJ(172,0,0,"c#93013",0.5,0,0)', 0, 3, 0, 0, 0, 0)`); err != nil {
			t.Fatal(err)
		}
		state := random.NewSeeded(seed).Seed()
		res, err := StepExecuteOrders(ctx, db, 10, 172, state, time.Date(2004, 11, 22, 0, 5, 0, 0, time.UTC), nil)
		if err != nil {
			t.Fatal(err)
		}
		if r := res.Orders.Results[99103]; r.Status != orders.StatusSuccessful {
			t.Fatalf("ODDJ result = %+v, want StatusSuccessful", r)
		}
		if res.RNGState == state {
			t.Errorf("RNGState = %d, unchanged by the order's draws", res.RNGState)
		}
		var shillings float64
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(amount, 0) + COALESCE(fraction, 0) FROM character_x_items WHERE game_id = 10 AND character_id = 93013 AND item_id = ?`, ItemShilling).Scan(&shillings); err != nil {
			t.Fatal(err)
		}
		return shillings, res.RNGState
	}
	first, firstState := pay(1)
	again, againState := pay(1)
	other, _ := pay(2)
	if first != again || firstState != againState {
		t.Errorf("seed 1 paid %v and %v, ending in states %d and %d; want the same", first, again, firstState, againState)
	}
	if first == other {
		t.Errorf("seeds 1 and 2 both paid %v, want different pay", first)
	}
}

// Each day's seed is derived from the game's secret base, so the same base
// gives the same seeds on rerun, every day gets its own seed, and another
// base gives other seeds. The base itself stays the same.
func TestDaySeedsFollowTheBase(t *testing.T) {
	now := time.Date(2004, 11, 22, 0, 5, 0, 0, time.UTC)
	seeds := func(base int64) []int64 {
		t.Helper()
		db, _ := copyAppDBToTemp(t)
		ctx := context.Background()
		if _, err := db.ExecContext(ctx, `UPDATE games SET random_seed_base = ? WHERE id = 10`, base); err != nil {
			t.Fatal(err)
		}
		var out []int64
		for day := range 2 {
			res, err := RunDay(ctx, db, CycleOptions{GameID: 10, SkipBackup: true, SkipReports: true, Now: now.Add(time.Duration(day) * 24 * time.Hour)})
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, res.RandomSeed)
		}
		var kept, used int64
		if err := db.QueryRowContext(ctx, `SELECT random_seed_base, random_seed_used FROM games WHERE id = 10`).Scan(&kept, &used); err != nil {
			t.Fatal(err)
		}
		if base != 0 && kept != base {
			t.Errorf("base = %d after two days, want %d", kept, base)
		}
		if base == 0 && kept == 0 {
			t.Error("a game without a base got none")
		}
		if used != out[1] {
			t.Errorf("random_seed_used = %d, want the last day's seed %d", used, out[1])
		}
		return out
	}
	first, rerun, other := seeds(12345), seeds(12345), seeds(54321)
	if !slices.Equal(first, rerun) {
		t.Errorf("seeds = %v, then %v on rerun; want the same", first, rerun)
	}
	if first[0] == first[1] || first[0] < 1 || first[0] > 8640000 {
		t.Errorf("day seeds = %v, want two different seeds in 1..8640000", first)
	}
	if first[0] == other[0] {
		t.Errorf("bases 12345 and 54321 both gave seed %d", first[0])
	}
	seeds(0)
}
