package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestMilitaryUnitsAndBattle(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	var stID int64
	if err := db.QueryRowContext(ctx, `SELECT id FROM soldier_types WHERE game_id = 10 AND id > 0 ORDER BY id LIMIT 1`).Scan(&stID); err != nil {
		t.Fatal(err)
	}

	// Create two soldier units in Pos0005 group 93003 and one enemy unit in group 90000.
	_, err := db.ExecContext(ctx, `
		INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded, daily_pay, payments_made, time_left)
		VALUES (10, 88501, 93003, ?, 30, 2.0, 1.0, 1.0, 1.0, 0, 1.0),
		       (10, 88502, 90000, ?, 15, 1.0, 1.0, 1.0, 1.0, 0, 1.0)
	`, stID, stID)
	if err != nil {
		t.Fatal(err)
	}

	// Test SPSO (split 10 from 88501) and TRSO (transfer 88501 to 90000).
	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99941, 5, 'SPSO', 0, 0, 172, 0, 0, 0, '', 'SPSO(172,0,0,"u#88501",10)', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(1313))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	if summary.Results[99941].Status != orders.StatusSuccessful {
		t.Fatalf("SPSO result = %+v, want StatusSuccessful", summary.Results[99941])
	}
	u1, err := LoadSoldierUnit(ctx, db, 10, 88501)
	if err != nil || u1.Amount != 20 {
		t.Errorf("unit 88501 amount after SPSO = %d (err=%v), want 20", u1.Amount, err)
	}

	// Test ResolveMilitaryBattle between group 93003 (30 soldiers) and group 90000 (15 soldiers).
	outcome, err := ResolveMilitaryBattle(ctx, db, 10, 93003, 90000, random.NewSeeded(1314))
	if err != nil {
		t.Fatalf("ResolveMilitaryBattle: %v", err)
	}
	if outcome.Rounds == 0 || outcome.DefenderCasualties == 0 {
		t.Errorf("unexpected battle outcome: %+v", outcome)
	}
}

func TestMilitaryOrdersReportDatabaseErrors(t *testing.T) {
	summary := runScheduledOrders(t, `
		INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded, daily_pay, payments_made, time_left, owning_character_id)
		VALUES (10, 88501, 93003, 1, 30, 1.0, 1.0, 1.0, 1.0, 0, 1.0, 93012),
		       (10, 88502, 93003, 1, 10, 1.0, 1.0, 1.0, 1.0, 0, 1.0, 93012);
		CREATE TRIGGER keep_units BEFORE DELETE ON soldier_units
		BEGIN SELECT RAISE(ABORT, 'soldier units are permanent'); END;
	`, `COSO(172,0,0,"u#88501","u#88502")`)
	if res := summary.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "soldier units are permanent") {
		t.Errorf("COSO when deleting the source unit fails = %+v, want StatusSystemError mentioning the trigger", res)
	}

	missing := runScheduledOrders(t, `
		INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded, daily_pay, payments_made, time_left)
		VALUES (10, 88501, 93003, 1, 30, 1.0, 1.0, 1.0, 1.0, 0, 1.0);
	`, `TRSO(172,0,0,"u#88501","g#999999")`)
	if res := missing.Results[99600]; res.Status != orders.StatusUserError || res.Message != "target does not exist" {
		t.Errorf("TRSO to a missing group = %+v, want StatusUserError \"target does not exist\"", res)
	}
}
