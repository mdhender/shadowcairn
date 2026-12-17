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
		(10, 99406, 5, 'SETC', 0, 0, 172, 0, 0, 0, '', 'SETC(172,0,0,"c#93012",13,1)', 0, 3, 0, 0, 0, 0),
		(10, 99407, 5, 'SETG', 0, 0, 172, 0, 0, 0, '', 'SETG(172,0,0,"g#93003",6,1)', 0, 3, 0, 0, 0, 0),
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

// TestCreateGroupLeavesFounderInHisGroup checks mstd_group.Create_Group: the
// founder joins only when he stands where the new group is made, and a
// founder in a group stands in that group, so he stays in it.
func TestCreateGroupLeavesFounderInHisGroup(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := t.Context()
	if res := runDay(t, db, 172, `CGRP(172,0,0,"c#93012","Splinter")`)[99300]; res.Status != orders.StatusSuccessful {
		t.Fatalf("CGRP = %+v, want StatusSuccessful", res)
	}
	var group, soulGroup, leader int64
	if err := db.QueryRowContext(ctx, `SELECT c.group_id, c.soul_in_group_id, g.leading_character_id
		FROM characters c, groups g WHERE c.game_id = 10 AND c.id = 93012 AND g.game_id = 10 AND g.group_name = 'Splinter'`).
		Scan(&group, &soulGroup, &leader); err != nil {
		t.Fatal(err)
	}
	if group != 93003 || soulGroup != 93003 || leader != 93012 {
		t.Errorf("founder in group %d (soul %d), Splinter led by %d; want 93003, 93003, 93012", group, soulGroup, leader)
	}
}

func TestOrganisationOrdersReportDatabaseErrors(t *testing.T) {
	summary := runScheduledOrders(t, `
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
		CREATE TRIGGER fail_character_updates BEFORE UPDATE ON characters
		BEGIN SELECT RAISE(ABORT, 'characters are read-only'); END;
	`,
		`SEND(172,0,0,"c#93012","c#93015","Meet at dawn")`,
		`SETC(172,0,0,"c#93012",13,1)`,
	)
	for i, want := range []string{"reports are read-only", "characters are read-only"} {
		res := summary.Results[99600+int64(i)]
		if res.Status != orders.StatusSystemError || !strings.Contains(res.Message, want) {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning %q", 99600+i, res, want)
		}
	}
}

func TestOrderSystemErrorKeepsNoneOfItsWrites(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// CGRP inserts the group and sets the founder's group_id before it writes
	// its report, so failing the report leaves a half-done order to roll back.
	var hawkGroup int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(group_id, 0) FROM characters WHERE game_id = 10 AND id = 93015`).Scan(&hawkGroup); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES (10, 99401, 5, 'CGRP', 0, 0, 172, 0, 0, 0, '', 'CGRP(172,0,0,"c#93015","Hawk Scouts")', 0, 3, 0, 0, 0, 0)
	`); err != nil {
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
	if res := summary.Results[99401]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
		t.Fatalf("CGRP result = %+v, want StatusSystemError mentioning the report insert", res)
	}

	var groups, status int
	var group int64
	if err := db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM groups WHERE game_id = 10 AND group_name = 'Hawk Scouts'),
			(SELECT COALESCE(group_id, 0) FROM characters WHERE game_id = 10 AND id = 93015),
			(SELECT order_execution_status_id FROM scheduled_orders WHERE game_id = 10 AND id = 99401)
	`).Scan(&groups, &group, &status); err != nil {
		t.Fatal(err)
	}
	if groups != 0 || group != hawkGroup {
		t.Errorf("after the failed CGRP: %d Hawk Scouts groups and Hawk in group %d, want 0 and group %d", groups, group, hawkGroup)
	}
	if status != orders.StatusSystemError {
		t.Errorf("CGRP order status = %d, want StatusSystemError recorded", status)
	}
}

func TestOrganisationOrdersTellMissingRowsFromDatabaseErrors(t *testing.T) {
	missing := runScheduledOrders(t, ``, `JOGR(172,0,0,"c#93013","g#999999")`)
	if res := missing.Results[99600]; res.Status != orders.StatusUserError || res.Message != "target does not exist" {
		t.Errorf("JOGR into a missing group = %+v, want StatusUserError \"target does not exist\"", res)
	}

	broken := runScheduledOrders(t, `ALTER TABLE groups RENAME COLUMN group_name_german TO group_name_de`,
		`JOGR(172,0,0,"c#93013","g#93003")`)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "group_name_german") {
		t.Errorf("JOGR when the group lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
}

// Players name the objects in their orders; legacy looked the names up when
// the order ran (GOB_by_Name), so the actions receive them as objects.
func TestOrdersNameTheirExecutorAndTarget(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	// Jeremy must be where the group is to join it.
	if _, err := db.Exec(`UPDATE characters SET body_map_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93015`); err != nil {
		t.Fatal(err)
	}

	res, summary := runCompiledMove(t, db, `JOin_GRoup("Jeremy","Carian of Oakbridge and friends")`)
	got := summary.Results[int64(res.Orders[0].ID)]
	if got.Status != orders.StatusSuccessful || got.ExecutorID != 93015 {
		t.Fatalf("JOGR by names = %+v, want character 93015 to succeed", got)
	}
	var groupID int64
	if err := db.QueryRowContext(context.Background(),
		`SELECT COALESCE(group_id, 0) FROM characters WHERE game_id = 10 AND id = 93015`).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	if groupID != 93003 {
		t.Errorf("character 93015 is in group %d, want 93003", groupID)
	}
}
