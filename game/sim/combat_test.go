package sim

import (
	"context"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestCombatAndRaidingActions(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
		UPDATE characters
		SET strength = 8.0, agility = 8.0, constitution = 8.0, time_left = 3.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id = 93012;
		UPDATE characters
		SET strength = 1.0, agility = 1.0, constitution = 1.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id = 93016;
	`)
	if err != nil {
		t.Fatal(err)
	}

	var habID int64
	_ = db.QueryRowContext(ctx, `SELECT id FROM habitations WHERE game_id = 10 AND id > 0 ORDER BY id LIMIT 1`).Scan(&habID)

	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99931, 5, 'TACT', 0, 0, 172, 0, 0, 0, '', 'TACT(172,0,0,"c#93012",2)', 0, 3, 0, 0, 0, 0),
		(10, 99932, 5, 'ATK',  0, 0, 172, 0, 0, 0, '', 'ATK(172,0,0,"c#93012","c#93016")', 0, 3, 0, 0, 0, 0),
		(10, 99933, 5, 'PLND', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0)
	`, `PLND(172,0,0,"c#93012","h#`+itoa64(habID)+`")`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(1212))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	for _, oid := range []int64{99931, 99932, 99933} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}

	def, err := LoadCharacterState(ctx, db, 10, 93016)
	if err != nil || def.CurrentHealth >= 1.0 {
		t.Errorf("defender health after AMBU = %v (err=%v), want < 1.0", def.CurrentHealth, err)
	}
}
