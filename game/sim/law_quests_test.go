package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestLawWarrantsAndQuests(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Test warrant issuance & lookup.
	if err := IssueWarrant(ctx, db, 10, 93013, 90002, 1, 0, 25.0); err != nil {
		t.Fatalf("IssueWarrant: %v", err)
	}
	w, err := GetWarrant(ctx, db, 10, 93013, 90002)
	if err != nil || w.MinorOffenses < 1 || w.Bounty < 25.0 {
		t.Errorf("GetWarrant = (%+v, %v)", w, err)
	}

	// Seed a deed + character_rewarding_deeds + deed_rewards for QUQU & CLRW.
	_, err = db.ExecContext(ctx, `
		INSERT OR REPLACE INTO deeds (game_id, id, prestige_gained, divine_grace_gained) VALUES (10, 88001, 5, 0.5);
		INSERT OR REPLACE INTO character_rewarding_deeds (game_id, character_id, deed_id, momentarily_forgotten) VALUES (10, 93013, 88001, 0);
		INSERT OR REPLACE INTO deed_rewards (game_id, deed_id, item_id, amount, fraction) VALUES (10, 88001, 1, 100, 0);
		UPDATE characters SET time_left = 2.0, current_health = 1.0 WHERE game_id = 10 AND id = 93012;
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
		(10, 99921, 5, 'QUQU', 0, 0, 172, 0, 0, 0, '', 'QUQU(172,0,0,"c#93012","c#93013")', 0, 3, 0, 0, 0, 0),
		(10, 99922, 5, 'CLRW', 0, 0, 172, 0, 0, 0, '', 'CLRW(172,0,0,"c#93012","c#93013",88001)', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(1111))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	if summary.Results[99921].Status != orders.StatusSuccessful || summary.Results[99922].Status != orders.StatusSuccessful {
		t.Fatalf("QUQU/CLRW results = %+v, want both StatusSuccessful", summary.Results)
	}

	var committed int
	if err := db.QueryRowContext(ctx, `SELECT times_committed FROM standard_deeds WHERE game_id=10 AND deed_id=88001 AND character_id=93012`).Scan(&committed); err != nil || committed != 1 {
		t.Errorf("standard_deeds times_committed = (%d, %v), want 1", committed, err)
	}
}

func TestQuestOrdersReportDatabaseErrors(t *testing.T) {
	ready := `
		INSERT OR REPLACE INTO deeds (game_id, id, prestige_gained, divine_grace_gained) VALUES (10, 88001, 5, 0.5);
		INSERT OR REPLACE INTO character_rewarding_deeds (game_id, character_id, deed_id, momentarily_forgotten) VALUES (10, 93013, 88001, 0);
		INSERT OR REPLACE INTO deed_rewards (game_id, deed_id, item_id, amount, fraction) VALUES (10, 88001, 1, 100, 0);
		UPDATE characters SET time_left = 2.0, current_health = 1.0 WHERE game_id = 10 AND id = 93012;
	`
	summary := runScheduledOrders(t, ready+`
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`,
		`QUQU(172,0,0,"c#93012","c#93013")`,
		`CLRW(172,0,0,"c#93012","c#93013",88001)`,
		`CLRW(172,0,0,"c#93012","c#999999")`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := summary.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}
	if res := summary.Results[99602]; res.Status != orders.StatusUnsuccessful || res.Message != "no rewardable deed found" {
		t.Errorf("CLRW from a rewarder without deeds = %+v, want StatusUnsuccessful \"no rewardable deed found\"", res)
	}

	broken := runScheduledOrders(t, ready+`ALTER TABLE character_rewarding_deeds RENAME COLUMN deed_id TO deed_id_old;`,
		`CLRW(172,0,0,"c#93012","c#93013")`)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "deed_id") {
		t.Errorf("CLRW when the deed lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
}
