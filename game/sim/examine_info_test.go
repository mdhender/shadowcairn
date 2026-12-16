package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestExamineAndInfoOrders(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	var habID, bldID, mapID, x, y int64
	if err := db.QueryRowContext(ctx, `
		SELECT h.id, b.id, h.map_id, h.x_coord_id, h.y_coord_id
		FROM habitations h
		JOIN buildings b ON b.game_id = h.game_id AND b.habitation_id = h.id
		WHERE h.game_id = 10 AND h.id > 0 AND b.id > 0 AND h.map_id > 0
		ORDER BY h.id, b.id LIMIT 1
	`).Scan(&habID, &bldID, &mapID, &x, &y); err != nil {
		t.Fatal(err)
	}

	_, err := db.ExecContext(ctx, `
		UPDATE characters
		SET group_id = 0, body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
		    habitation_id = ?, time_left = 3.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id IN (93012, 93013)
	`, mapID, x, y, habID)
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
		(10, 99501, 5, 'EXAH', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99502, 5, 'EXAB', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99503, 5, 'EXAI', 0, 0, 172, 0, 0, 0, '', 'EXAI(172,0,0,"c#93012","i#1")', 0, 3, 0, 0, 0, 0),
		(10, 99504, 5, 'VTAV', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99505, 5, 'VBUI', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99506, 5, 'CHAT', 0, 0, 172, 0, 0, 0, '', 'CHAT(172,0,0,"c#93012","c#93013",0.25)', 0, 3, 0, 0, 0, 0),
		(10, 99507, 5, 'RVKN', 0, 0, 172, 0, 0, 0, '', 'RVKN(172,0,0,"c#93012","c#93013",0.25)', 0, 3, 0, 0, 0, 0)
	`,
		`EXAH(172,0,0,"c#93012","h#`+itoa64(habID)+`")`,
		`EXAB(172,0,0,"c#93012","b#`+itoa64(bldID)+`")`,
		`VTAV(172,0,0,"c#93012","h#`+itoa64(habID)+`",0.5)`,
		`VBUI(172,0,0,"c#93012","b#`+itoa64(bldID)+`",0.25)`,
	)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(606))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	for _, oid := range []int64{99501, 99502, 99503, 99504, 99505, 99506, 99507} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}
}

func TestExamineAndInfoOrdersReportDatabaseErrors(t *testing.T) {
	summary := runScheduledOrders(t, `
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`,
		`CHAT(172,0,0,"c#93012","c#93013",0.25)`,
		`RVKN(172,0,0,"c#93012","c#93013",0.25)`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := summary.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}

	missing := runScheduledOrders(t, ``, `EXAI(172,0,0,"c#93012","i#999999")`)
	if res := missing.Results[99600]; res.Status != orders.StatusUnsuccessful || res.Message != "item not found" {
		t.Errorf("EXAI of a missing item = %+v, want StatusUnsuccessful \"item not found\"", res)
	}

	broken := runScheduledOrders(t, `ALTER TABLE items RENAME COLUMN item_name_german TO item_name_de`,
		`EXAI(172,0,0,"c#93012","i#1")`)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "item_name_german") {
		t.Errorf("EXAI when the item lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
}

// Without a target, or with one that names no character, legacy Chat talked
// to a random local wherever the speaker found company.
func TestChatWithoutTargetTalksToALocal(t *testing.T) {
	// Group 93003 stands in habitation 90002.
	for _, tc := range []struct {
		name, place, target string
		want                int
		message             string
	}{
		{"blank target in a habitation", `habitation_id = 1`, `Null`, orders.StatusSuccessful, ""},
		{"unknown target name in a habitation", `habitation_id = 1`, `"Nobody Atall Xyzzy"`, orders.StatusSuccessful, ""},
		{"blank target on an estate", `building_id = 6`, `Null`, orders.StatusSuccessful, ""},
		{"blank target in a group in a habitation", `group_id = 93003`, `Null`, orders.StatusSuccessful, ""},
		{"blank target in a dungeon", `dungeon_id = 1`, `Null`, orders.StatusUserError, "no one found to talk to"},
		{"blank target in the open", `group_id = 0`, `Null`, orders.StatusUserError, "no one found to talk to"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			summary := runScheduledOrders(t, `
				UPDATE characters SET group_id = 0, habitation_id = 0, building_id = 0, dungeon_id = 0, time_left = 1.0, `+tc.place+`
				WHERE game_id = 10 AND id = 93013;
			`, `CHAT(172,0,0,"c#93013",`+tc.target+`,0.25)`)
			if res := summary.Results[99600]; res.Status != tc.want || res.Message != tc.message {
				t.Errorf("CHAT = %+v, want status %d %q", res, tc.want, tc.message)
			}
		})
	}
}
