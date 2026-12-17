package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

func TestEnterExitHabitationBuildingAndFind(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Find a real habitation with a building in game 10.
	var habID, bldID, mapID, x, y int64
	err := db.QueryRowContext(ctx, `
		SELECT h.id, b.id, h.map_id, h.x_coord_id, h.y_coord_id
		FROM habitations h
		JOIN buildings b ON b.game_id = h.game_id AND b.habitation_id = h.id
		WHERE h.game_id = 10 AND h.id > 0 AND b.id > 0 AND h.map_id > 0 AND COALESCE(b.entry_fee, 0) = 0
		ORDER BY h.id, b.id
		LIMIT 1
	`).Scan(&habID, &bldID, &mapID, &x, &y)
	if err != nil {
		t.Fatalf("find habitation+building fixture: %v", err)
	}

	// Place Hawk Wilkens (#93015) in that area outside the habitation with full time_left.
	_, err = db.ExecContext(ctx, `
		UPDATE characters
		SET body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
		    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?,
		    habitation_id = 0, soul_in_habitation_id = 0,
		    building_id = 0, soul_in_building_id = 0,
		    time_left = 2.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id = 93015
	`, mapID, x, y, mapID, x, y)
	if err != nil {
		t.Fatal(err)
	}

	// Schedule ENTH -> ENTB (conditional on INHA) -> FIND building -> EXIB (conditional on INBU) -> EXIH.
	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99301, 5, 'ENTH', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99302, 5, 'ENTB', 0, 0, 172, 0, 0, 0, ?, ?, 0, 3, 0, 0, 0, 0),
		(10, 99303, 5, 'FIND', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99304, 5, 'EXIB', 0, 0, 172, 0, 0, 0, ?, 'EXIB(172,0,0,"c#93015")', 0, 3, 0, 0, 0, 0),
		(10, 99305, 5, 'EXIH', 0, 0, 172, 0, 0, 0, '', 'EXIH(172,0,0,"c#93015")', 0, 3, 0, 0, 0, 0)
	`,
		`ENTH(172,0,0,"c#93015","h#`+itoa64(habID)+`")`,
		`INHA("c#93015","h#`+itoa64(habID)+`")`,
		`ENTB(172,0,0,"c#93015","b#`+itoa64(bldID)+`")`,
		`FIND(172,0,0,"c#93015","h#`+itoa64(habID)+`",0.5)`,
		`INBU("c#93015","b#`+itoa64(bldID)+`")`,
	)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(404))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	for _, oid := range []int64{99301, 99302, 99303, 99304, 99305} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}

	hawk, err := LoadCharacterState(ctx, db, 10, 93015)
	if err != nil {
		t.Fatal(err)
	}
	if hawk.HabitationID != 0 || hawk.BuildingID != 0 {
		t.Errorf("Hawk after EXIB+EXIH: hab=%d bld=%d, want (0, 0)", hawk.HabitationID, hawk.BuildingID)
	}

	// Verify place loaders work on real game 10 data.
	hab, err := LoadHabitation(ctx, db, 10, habID)
	if err != nil || hab.ID != habID {
		t.Errorf("LoadHabitation = (%+v, %v)", hab, err)
	}
	bld, err := LoadBuilding(ctx, db, 10, bldID)
	if err != nil || bld.ID != bldID {
		t.Errorf("LoadBuilding = (%+v, %v)", bld, err)
	}
}

func TestPlaceOrdersReportDatabaseErrors(t *testing.T) {
	summary := runScheduledOrders(t, `
		UPDATE characters SET habitation_id = 1 WHERE game_id = 10 AND id = 93012;
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`, `EXIH(172,0,0,"c#93012")`)
	if res := summary.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
		t.Errorf("EXIH when its report fails = %+v, want StatusSystemError mentioning the trigger", res)
	}

	missing := runScheduledOrders(t, ``, `ENTB(172,0,0,"c#93012","b#999999")`)
	if res := missing.Results[99600]; res.Status != orders.StatusUserError || res.Message != "building not found" {
		t.Errorf("ENTB into a missing building = %+v, want StatusUserError \"building not found\"", res)
	}

	broken := runScheduledOrders(t, `ALTER TABLE buildings RENAME COLUMN building_name_german TO building_name_de`,
		`ENTB(172,0,0,"c#93012","b#4023")`)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "building_name_german") {
		t.Errorf("ENTB when the building lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
}

// Group 93003 holds only its habitation, Perditia at (22/16), as legacy rows
// do. Leaving puts it on Perditia's area (Group_Exit_Habitation relocates to
// Location_Of(habitation)), not nowhere.
func TestExitHabitationLeavesOnTheHabitationsArea(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	if _, err := db.Exec(`UPDATE characters SET time_left = 1, current_health = 1 WHERE game_id = 10 AND id IN (93012, 93013, 93014)`); err != nil {
		t.Fatal(err)
	}
	res, summary := runCompiledMove(t, db, `EXIt_Habitation("g#93003")`)
	if got := summary.Results[int64(res.Orders[0].ID)]; got.Status != orders.StatusSuccessful {
		t.Fatalf("EXIH = %+v, want success", got)
	}
	got, err := locationOf(ctx, db, 10, objects.New(objects.Group, 93003))
	if want := objects.NewArea(10, 22, 16); err != nil || got != want {
		t.Errorf("group 93003 after EXIH is at %v (err=%v), want %v", got, err, want)
	}
}
