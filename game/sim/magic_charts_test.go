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
		    current_freshness = 1.0, current_soul_health = 1.0, ordering_game_position = 5,
		    group_id = 0, soul_in_group_id = 0, body_map_id = 10, body_x_coord_id = 22, body_y_coord_id = 17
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
		(10, 99951, 5, 'CASP', 0, 0, 172, 0, 0, 0, '', 'CASP(172,0,0,"c#93014","Prana Vata",0.25,"c#93012")', 0, 3, 0, 0, 0, 0),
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
		SET supernaturalism = 8.0, time_left = 3.0, current_health = 1.0, current_soul_health = 1.0, group_id = 0, soul_in_group_id = 0, body_map_id = 10, body_x_coord_id = 22, body_y_coord_id = 17
		WHERE game_id = 10 AND id = 93012;
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`,
		`CASP(172,0,0,"c#93012","Prana Vata",0.25,"c#93013")`,
		`CHRT(172,0,0,"c#93012",0.5)`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := summary.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}

	broken := runScheduledOrders(t, `
		UPDATE characters SET time_left = 3.0, current_health = 1.0, group_id = 0, soul_in_group_id = 0, body_map_id = 10, body_x_coord_id = 22, body_y_coord_id = 17 WHERE game_id = 10 AND id = 93012;
		ALTER TABLE areas RENAME COLUMN roads TO roads_old;
	`, `CHRT(172,0,0,"c#93012",0.5)`)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "roads") {
		t.Errorf("CHRT when the area lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
}

func TestCastSpellReadsFormulaThenTargets(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `
		UPDATE characters SET supernaturalism = 8.0, time_left = 3.0, current_health = 1.0, current_soul_health = 1.0
		WHERE game_id = 10 AND id = 93012;
		DELETE FROM spell_in_effects WHERE game_id = 10;
	`); err != nil {
		t.Fatal(err)
	}

	res, summary := runCompiledMove(t, db,
		// A list holds every target: 2 is the caster's group members, and the
		// item after the list is the focus item, not a target.
		`cast_spell(,,,"c#93012","prana vata+PranaKapha+",0.1,list("c#93014",2),"i#650")`,
		// Without a list every argument after the casting time is a target; 1 is the caster.
		`cast_spell(,,,"c#93012","Prana Vata",0.1,"c#93014",1)`,
		// Both symbols exist, but they belong to different skills.
		`cast_spell(,,,"c#93012","Prana Vata+Nkolkjailqukronavar",0.1,"c#93014")`,
	)
	wantStatus := []int{orders.StatusSuccessful, orders.StatusSuccessful, orders.StatusUserError}
	for i, ord := range res.Orders {
		if got := summary.Results[int64(ord.ID)]; got.Status != wantStatus[i] {
			t.Errorf("%s result = %+v, want status %d", ord.Order, got, wantStatus[i])
		}
	}

	rows, err := db.QueryContext(ctx, `
		SELECT dl_game_object_id, COUNT(*) FROM spell_in_effects
		WHERE game_id = 10 AND game_object_id = 6 AND magic_skill_used_id = 67
		GROUP BY dl_game_object_id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[int64]int{}
	for rows.Next() {
		var id int64
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			t.Fatal(err)
		}
		got[id] = n
	}
	var members []int64
	memberRows, err := db.QueryContext(ctx, `SELECT id FROM characters WHERE game_id = 10 AND group_id = 93003`)
	if err != nil {
		t.Fatal(err)
	}
	defer memberRows.Close()
	for memberRows.Next() {
		var id int64
		if err := memberRows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		members = append(members, id)
	}
	want := map[int64]int{93014: 2, 93012: 1} // explicit target twice, caster once from order 2
	for _, id := range members {
		want[id]++
	}
	if len(got) != len(want) {
		t.Errorf("spells per character = %v, want %v", got, want)
	}
	for id, n := range want {
		if got[id] != n {
			t.Errorf("spells on c#%d = %d, want %d (all: %v)", id, got[id], n, got)
		}
	}

	var report string
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(GROUP_CONCAT(text, ' '), '') FROM reports WHERE game_id = 10`).Scan(&report); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(report, "spell symbol 'Nkolkjailqukronavar' was unknown or incompatible") {
		t.Errorf("reports do not name the incompatible symbol:\n%s", report)
	}
}
