package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestDiplomaticAndLanguageActions(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Find an NPC character in game 10 and place them in Carian's area.
	carian, err := LoadCharacterState(ctx, db, 10, 93012)
	if err != nil {
		t.Fatal(err)
	}
	cm, cx, cy, ch, _, err := characterEffectiveLocation(ctx, db, carian)
	if err != nil {
		t.Fatal(err)
	}

	var npcID int64
	if err := db.QueryRowContext(ctx, `
		SELECT id FROM characters
		WHERE game_id = 10 AND id > 0 AND COALESCE(ordering_game_position, 0) = 0 AND COALESCE(current_health, 0) > 0
		ORDER BY id LIMIT 1
	`).Scan(&npcID); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `
		UPDATE characters
		SET body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?, habitation_id = ?,
		    group_id = 0, people_id = ?, willpower = 1.0, class_level = 1.0
		WHERE game_id = 10 AND id = ?
	`, cm, cx, cy, ch, carian.RaceID, npcID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `
		UPDATE characters SET charisma = 8.0, time_left = 4.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id = 93012
	`)
	if err != nil {
		t.Fatal(err)
	}
	_ = AddItemToCharacter(ctx, db, 10, 93012, ItemShilling, 200)

	// SharedLanguageComprehension between Carian and Gwynna (both Kynthexian).
	if comp, err := SharedLanguageComprehension(ctx, db, 10, 93012, 93013); err != nil || comp < 0.5 {
		t.Errorf("SharedLanguageComprehension(93012, 93013) = %v, %v, want >= 0.5", comp, err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99601, 5, 'BFR',  0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99602, 5, 'BRB',  0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99603, 5, 'HIRE', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99604, 5, 'DISM', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0)
	`,
		`BFR(172,0,0,"c#93012","c#`+itoa64(npcID)+`",0.5)`,
		`BRB(172,0,0,"c#93012","c#`+itoa64(npcID)+`",0.5,0,50)`,
		`HIRE(172,0,0,"c#93012","c#`+itoa64(npcID)+`",0.5,0,100)`,
		`DISM(172,0,0,"c#93012","c#`+itoa64(npcID)+`")`,
	)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(707))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	if summary.Executed != 4 {
		t.Fatalf("Executed = %d, want 4", summary.Executed)
	}
	if res := summary.Results[99603]; res.Status != orders.StatusSuccessful {
		t.Errorf("HIRE result = %+v, want StatusSuccessful", res)
	}
	if res := summary.Results[99604]; res.Status != orders.StatusSuccessful {
		t.Errorf("DISM result = %+v, want StatusSuccessful", res)
	}
	npcAfter, err := LoadCharacterState(ctx, db, 10, npcID)
	if err != nil || npcAfter.PositionID != 0 {
		t.Errorf("NPC position after DISM = %d (err=%v), want 0", npcAfter.PositionID, err)
	}
}

func TestDiplomaticOrdersReportDatabaseErrors(t *testing.T) {
	summary := runScheduledOrders(t, `
		UPDATE characters SET time_left = 4.0, current_health = 1.0 WHERE game_id = 10 AND id IN (93012, 93013, 93016);
		UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0 WHERE game_id = 10 AND id = 93016;
		UPDATE groups SET dungeon_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 90000;
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`,
		`BFR(172,0,0,"c#93012","c#93016",0.5)`,
		`DISM(172,0,0,"c#93012","c#93013")`,
		`BFR(172,0,0,"c#93012","c#999999",0.5)`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := summary.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}
	if res := summary.Results[99602]; res.Status != orders.StatusUserError || res.Message != "target does not exist" {
		t.Errorf("BFR on a missing target = %+v, want StatusUserError \"target does not exist\"", res)
	}
}
