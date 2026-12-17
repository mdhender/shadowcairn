package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestCriminalAndCustodyActions(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Boost Gwynna (#93013) agility/strength/perception so stealth & custody tests succeed cleanly.
	_, err := db.ExecContext(ctx, `
		UPDATE characters
		SET agility = 10.0, strength = 10.0, perception = 10.0, willpower = 10.0,
		    time_left = 4.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id = 93013
	`)
	if err != nil {
		t.Fatal(err)
	}
	// Give target #93016 low stats and some shillings, and make it another
	// player's character: legacy refuses crimes against the player's own.
	_, err = db.ExecContext(ctx, `
		UPDATE characters SET agility = 1.0, strength = 1.0, perception = 1.0, constitution = 1.0, current_health = 1.0,
		    controlling_character_id = 0, ordering_game_position = 0
		WHERE game_id = 10 AND id IN (93016, 93017);
		UPDATE groups SET dungeon_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 90000;
	`)
	if err != nil {
		t.Fatal(err)
	}
	_ = AddItemToCharacter(ctx, db, 10, 93016, ItemShilling, 20)

	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99701, 5, 'STEL', 0, 0, 172, 0, 0, 0, '', 'STEL(172,0,0,"c#93013","c#93016",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99702, 5, 'SPY',  0, 0, 172, 0, 0, 0, '', 'SPY(172,0,0,"c#93013","c#93016",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99703, 5, 'CAPT', 0, 0, 172, 0, 0, 0, '', 'CAPT(172,0,0,"c#93013","c#93016")', 0, 3, 0, 0, 0, 0),
		(10, 99704, 5, 'FREE', 0, 0, 172, 0, 0, 0, '', 'FREE(172,0,0,"c#93013","c#93016")', 0, 3, 0, 0, 0, 0),
		(10, 99705, 5, 'ASS',  0, 0, 172, 0, 0, 0, '', 'ASS(172,0,0,"c#93013","c#93017")', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(808))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	for _, oid := range []int64{99701, 99702, 99703, 99704, 99705} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}

	target, err := LoadCharacterState(ctx, db, 10, 93016)
	if err != nil {
		t.Fatal(err)
	}
	if target.Imprisoned {
		t.Error("expected target to be freed after FREE")
	}
	// The capture leaves #93016 under its captor's control, so the
	// assassination targets #93017 instead.
	victim, err := LoadCharacterState(ctx, db, 10, 93017)
	if err != nil {
		t.Fatal(err)
	}
	if victim.CurrentHealth >= 1.0 {
		t.Errorf("victim health after ASS = %v, expected < 1.0", victim.CurrentHealth)
	}
}

func TestCriminalOrdersReportDatabaseErrors(t *testing.T) {
	summary := runScheduledOrders(t, `
		UPDATE characters SET time_left = 4.0, current_health = 1.0 WHERE game_id = 10 AND id = 93012;
		UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0 WHERE game_id = 10 AND id = 93016;
		UPDATE groups SET dungeon_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 90000;
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`, `STEL(172,0,0,"c#93012","c#93016",0.5)`)
	if res := summary.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
		t.Errorf("STEL when its report fails = %+v, want StatusSystemError mentioning the trigger", res)
	}

	frozen := runScheduledOrders(t, `
		UPDATE characters SET time_left = 4.0, current_health = 1.0 WHERE game_id = 10 AND id = 93012;
		UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0 WHERE game_id = 10 AND id = 93016;
		UPDATE groups SET dungeon_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 90000;
		CREATE TRIGGER fail_time BEFORE UPDATE OF time_left ON characters
		BEGIN SELECT RAISE(ABORT, 'time is frozen'); END;
	`, `ASS(172,0,0,"c#93012","c#93016")`)
	if res := frozen.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "time is frozen") {
		t.Errorf("ASS when spending time fails = %+v, want StatusSystemError mentioning the trigger", res)
	}

	missing := runScheduledOrders(t, `
		UPDATE characters SET time_left = 4.0, current_health = 1.0 WHERE game_id = 10 AND id = 93012;
	`, `ASS(172,0,0,"c#93012","c#999999")`)
	if res := missing.Results[99600]; res.Status != orders.StatusUserError || res.Message != "target does not exist" {
		t.Errorf("ASS of a missing target = %+v, want StatusUserError \"target does not exist\"", res)
	}
}
