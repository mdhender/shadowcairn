package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestMagicAndChartActions(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Prepare Lucandir (#93014, Druid) with high supernaturalism and a magical item.
	_, err := db.ExecContext(ctx, `
		UPDATE characters
		SET supernaturalism = 8.0, time_left = 3.0, current_health = 1.0,
		    current_freshness = 1.0, current_soul_health = 1.0, ordering_game_position = 5
		WHERE game_id = 10 AND id = 93014
	`)
	if err != nil {
		t.Fatal(err)
	}
	_ = AddItemToCharacter(ctx, db, 10, 93014, 650, 1) // light healing potion / item

	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99951, 5, 'CASP', 0, 0, 172, 0, 0, 0, '', 'CASP(172,0,0,"c#93014","c#93012")', 0, 3, 0, 0, 0, 0),
		(10, 99952, 5, 'CAIS', 0, 0, 172, 0, 0, 0, '', 'CAIS(172,0,0,"c#93014","i#650","c#93012")', 0, 3, 0, 0, 0, 0),
		(10, 99953, 5, 'CHRT', 0, 0, 172, 0, 0, 0, '', 'CHRT(172,0,0,"c#93014",0.5)', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(1414))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	for _, oid := range []int64{99951, 99952, 99953} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}

	// Verify active spells persisted and expire cleanly after end day.
	var activeSpells int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM spell_in_effects WHERE game_id = 10 AND dl_game_object_id = 93012`).Scan(&activeSpells)
	if activeSpells < 2 {
		t.Errorf("activeSpells = %d, want >= 2", activeSpells)
	}
	expired, err := ExpireSpellsInEffect(ctx, db, 10, 200)
	if err != nil || expired < 2 {
		t.Errorf("ExpireSpellsInEffect(200) = (%d, %v), want >= 2", expired, err)
	}

	// Verify RenderAreaChart produces a 5x5 ASCII grid around Perditia (22/17).
	grid, ascii, err := RenderAreaChart(ctx, db, 10, 1, 22, 17, 2)
	if err != nil {
		t.Fatalf("RenderAreaChart: %v", err)
	}
	if len(grid) != 5 || len(strings.Split(ascii, "\n")) != 5 {
		t.Errorf("unexpected chart grid dimensions: len=%d ascii=%q", len(grid), ascii)
	}
}

func TestMagicAndChartOrdersReportDatabaseErrors(t *testing.T) {
	summary := runScheduledOrders(t, `
		UPDATE characters
		SET supernaturalism = 8.0, time_left = 3.0, current_health = 1.0, current_soul_health = 1.0
		WHERE game_id = 10 AND id = 93012;
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`,
		`CASP(172,0,0,"c#93012","c#93013")`,
		`CHRT(172,0,0,"c#93012",0.5)`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := summary.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}

	broken := runScheduledOrders(t, `
		UPDATE characters SET time_left = 3.0, current_health = 1.0 WHERE game_id = 10 AND id = 93012;
		ALTER TABLE areas RENAME COLUMN roads TO roads_old;
	`, `CHRT(172,0,0,"c#93012",0.5)`)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "roads") {
		t.Errorf("CHRT when the area lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
}
