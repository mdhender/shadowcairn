package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestDungeonExploreAndExit(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	var dungeonID int64
	if err := db.QueryRowContext(ctx, `SELECT id FROM dungeons WHERE game_id = 10 AND id > 0 ORDER BY id LIMIT 1`).Scan(&dungeonID); err != nil {
		t.Fatal(err)
	}

	_, err := db.ExecContext(ctx, `
		UPDATE characters SET time_left = 2.0, current_health = 1.0, current_freshness = 1.0, perception = 6.0
		WHERE game_id = 10 AND id = 93012
	`)
	if err != nil {
		t.Fatal(err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99901, 5, 'EXDU', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99902, 5, 'EXID', 0, 0, 172, 0, 0, 0, '', 'EXID(172,0,0,"c#93012")', 0, 3, 0, 0, 0, 0)
	`, `EXDU(172,0,0,"c#93012","d#`+itoa64(dungeonID)+`",0.5)`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(1010))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	if summary.Results[99901].Status != orders.StatusSuccessful || summary.Results[99902].Status != orders.StatusSuccessful {
		t.Fatalf("dungeon results = %+v, want both StatusSuccessful", summary.Results)
	}

	var curDungeon int64
	_ = db.QueryRowContext(ctx, `SELECT COALESCE(dungeon_id, 0) FROM characters WHERE game_id = 10 AND id = 93012`).Scan(&curDungeon)
	if curDungeon != 0 {
		t.Errorf("dungeon_id after EXID = %d, want 0", curDungeon)
	}
}

func TestDungeonOrdersReportDatabaseErrors(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	var dungeonID int64
	if err := db.QueryRowContext(ctx, `SELECT id FROM dungeons WHERE game_id = 10 AND id > 0 ORDER BY id LIMIT 1`).Scan(&dungeonID); err != nil {
		t.Fatal(err)
	}
	_, err := db.ExecContext(ctx, `
		UPDATE characters SET time_left = 2.0, current_health = 1.0 WHERE game_id = 10 AND id = 93012;
		INSERT INTO dungeon_adventures (game_id, dungeon_id, character_id, group_id) VALUES (10, 1, 93012, 0);
		CREATE TRIGGER fail_adventure_insert BEFORE INSERT ON dungeon_adventures
		BEGIN SELECT RAISE(ABORT, 'adventures are read-only'); END;
		CREATE TRIGGER fail_adventure_delete BEFORE DELETE ON dungeon_adventures
		BEGIN SELECT RAISE(ABORT, 'adventures are read-only'); END;
	`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99911, 5, 'EXDU', 0, 0, 172, 0, 0, 0, '', 'EXDU(172,0,0,"c#93012","d#999999",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99912, 5, 'EXDU', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99913, 5, 'EXID', 0, 0, 172, 0, 0, 0, '', 'EXID(172,0,0,"c#93012")', 0, 3, 0, 0, 0, 0)
	`, `EXDU(172,0,0,"c#93012","d#`+itoa64(dungeonID)+`",0.5)`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(1010))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	if res := summary.Results[99911]; res.Status != orders.StatusUserError || res.Message != "dungeon not found" {
		t.Errorf("EXDU into a missing dungeon = %+v, want StatusUserError \"dungeon not found\"", res)
	}
	for _, oid := range []int64{99912, 99913} {
		if res := summary.Results[oid]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "adventures are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError from the trigger", oid, res)
		}
	}
}
