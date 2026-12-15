package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestOrganisationOrders(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Schedule CGRP (Hawk creates a group), JOGR (Carian joins or Gwynna leaves/joins),
	// ADTY/RDTY, SETC/SETG, SEND, and REOR on day 172.
	_, err := db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99401, 5, 'CGRP', 0, 0, 172, 0, 0, 0, '', 'CGRP(172,0,0,"c#93015","Hawk Scouts")', 0, 3, 0, 0, 0, 0),
		(10, 99402, 5, 'LEGR', 0, 0, 172, 0, 0, 0, '', 'LEGR(172,0,0,"c#93013")', 0, 3, 0, 0, 0, 0),
		(10, 99403, 5, 'JOGR', 0, 0, 172, 0, 0, 0, '', 'JOGR(172,0,0,"c#93013","g#93003")', 0, 3, 0, 0, 0, 0),
		(10, 99404, 5, 'APLD', 0, 0, 172, 0, 0, 0, '', 'APLD(172,0,0,"g#93003","c#93013")', 0, 3, 0, 0, 0, 0),
		(10, 99405, 5, 'ADTY', 0, 0, 172, 0, 0, 0, '', 'ADTY(172,0,0,"c#93012",1,"c#93013",1)', 0, 3, 0, 0, 0, 0),
		(10, 99406, 5, 'SETC', 0, 0, 172, 0, 0, 0, '', 'SETC(172,0,0,"c#93012",1,1)', 0, 3, 0, 0, 0, 0),
		(10, 99407, 5, 'SETG', 0, 0, 172, 0, 0, 0, '', 'SETG(172,0,0,"g#93003",2,1)', 0, 3, 0, 0, 0, 0),
		(10, 99408, 5, 'SEND', 0, 0, 172, 0, 0, 0, '', 'SEND(172,0,0,"c#93012","c#93015","Meet at dawn")', 0, 3, 0, 0, 0, 0),
		(10, 99409, 5, 'REOR', 0, 0, 172, 0, 0, 0, '', 'REOR(172,0,0,"c#93012",173,175)', 0, 3, 0, 0, 0, 0),
		(10, 99410, 5, 'REST', 0, 0, 174, 0, 0, 0, '', 'REST(174,0,0,"c#93012",1)', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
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
	for _, oid := range []int64{99401, 99402, 99403, 99404, 99405, 99406, 99407, 99408, 99409} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}

	// Verify Hawk's new group exists and he is inside it.
	hawk, err := LoadCharacterState(ctx, db, 10, 93015)
	if err != nil || hawk.GroupID <= 0 {
		t.Errorf("Hawk GroupID = %d (err=%v), want > 0", hawk.GroupID, err)
	}
	// Verify Gwynna is leader of group 93003.
	grp, err := LoadGroup(ctx, db, 10, 93003)
	if err != nil || grp.LeadingCharacterID != 93013 || !grp.AllowItemTransfer {
		t.Errorf("Group 93003 = %+v (err=%v), want leader=93013 allowItemTransfer=true", grp, err)
	}
	// Verify future order 99410 was revoked by REOR.
	var status int
	if err := db.QueryRowContext(ctx, `SELECT order_execution_status_id FROM scheduled_orders WHERE game_id=10 AND id=99410`).Scan(&status); err != nil || status != orders.StatusRevoked {
		t.Errorf("order 99410 status = %d (err=%v), want StatusRevoked", status, err)
	}
}

func TestOrganisationOrdersReportDatabaseErrors(t *testing.T) {
	summary := runOrganisationOrders(t, `
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
		CREATE TRIGGER fail_character_updates BEFORE UPDATE ON characters
		BEGIN SELECT RAISE(ABORT, 'characters are read-only'); END;
	`,
		`SEND(172,0,0,"c#93012","c#93015","Meet at dawn")`,
		`SETC(172,0,0,"c#93012",1,1)`,
	)
	for i, want := range []string{"reports are read-only", "characters are read-only"} {
		res := summary.Results[99600+int64(i)]
		if res.Status != orders.StatusSystemError || !strings.Contains(res.Message, want) {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning %q", 99600+i, res, want)
		}
	}
}

func TestOrganisationOrdersTellMissingRowsFromDatabaseErrors(t *testing.T) {
	missing := runOrganisationOrders(t, ``, `JOGR(172,0,0,"c#93013","g#999999")`)
	if res := missing.Results[99600]; res.Status != orders.StatusUserError || res.Message != "target group not found" {
		t.Errorf("JOGR into a missing group = %+v, want StatusUserError \"target group not found\"", res)
	}

	broken := runOrganisationOrders(t, `ALTER TABLE groups RENAME COLUMN group_name_german TO group_name_de`,
		`JOGR(172,0,0,"c#93013","g#93003")`)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "group_name_german") {
		t.Errorf("JOGR when the group lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
}

// runOrganisationOrders applies setup to a fresh copy of the app database, schedules each
// order line for position 5 on day 172 with IDs from 99600, and executes the day.
func runOrganisationOrders(t *testing.T, setup string, orderLines ...string) *orders.DayExecutionSummary {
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
