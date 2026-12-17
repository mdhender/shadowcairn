package sim

import (
	"context"
	"database/sql"
	"math"
	"strings"
	"testing"

	"app/game/orders"
	"app/game/random"
)

func TestTerrainDirectionAndRiverHelpers(t *testing.T) {
	dirs, err := ParseDirections("N, NO, O, SO, S, SW, W, NW")
	if err != nil {
		t.Fatalf("ParseDirections DE: %v", err)
	}
	want := []int{DirNorth, DirNorthEast, DirEast, DirSouthEast, DirSouth, DirSouthWest, DirWest, DirNorthWest}
	if len(dirs) != len(want) {
		t.Fatalf("dirs = %v, want %v", dirs, want)
	}
	for i := range want {
		if dirs[i] != want[i] {
			t.Errorf("dir[%d] = %d, want %d", i, dirs[i], want[i])
		}
		if got := OppositeDirection(OppositeDirection(dirs[i])); got != dirs[i] {
			t.Errorf("Opposite(Opposite(%d)) = %d", dirs[i], got)
		}
	}

	nx, ny := NeighborCoords(22, 17, DirNorthEast)
	if nx != 23 || ny != 16 {
		t.Errorf("NeighborCoords(22,17,NE) = (%d,%d), want (23,16)", nx, ny)
	}
	if got := DirectionTowards(22, 17, 25, 17); got != DirEast {
		t.Errorf("DirectionTowards(22,17 -> 25,17) = %d, want DirEast", got)
	}

	a := AreaInfo{TerrainCategoryID: TerrainCatLand, Roads: 1 << (DirEast - 1), RiverSides: 1 << (DirNorth - 1)}
	if !a.HasRoad(DirEast) || a.HasRoad(DirWest) {
		t.Errorf("HasRoad unexpected: E=%v W=%v", a.HasRoad(DirEast), a.HasRoad(DirWest))
	}
	if !a.HasRiverEdge(DirNorth) || a.HasRiverEdge(DirSouth) {
		t.Errorf("HasRiverEdge unexpected: N=%v S=%v", a.HasRiverEdge(DirNorth), a.HasRiverEdge(DirSouth))
	}
}

func TestActionMoveAndMoveToOnPerditia(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Hawk Wilkens (#93015) is at Perditia (22/17). Give him full time_left.
	_, err := db.ExecContext(ctx, `
		UPDATE characters SET time_left = 2.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id = 93015
	`)
	if err != nil {
		t.Fatal(err)
	}

	hawkBefore, err := LoadCharacterState(ctx, db, 10, 93015)
	if err != nil {
		t.Fatal(err)
	}
	startMap, startX, startY := hawkBefore.MapID, hawkBefore.XCoord, hawkBefore.YCoord

	// Find a valid land neighbor direction from Hawk's current area.
	var stepDir int
	var stepX, stepY int64
	for d := DirNorth; d <= DirNorthWest; d++ {
		nx, ny := NeighborCoords(startX, startY, d)
		a, aErr := LoadArea(ctx, db, 10, startMap, nx, ny)
		if aErr == nil && a.IsLand() {
			stepDir = d
			stepX, stepY = nx, ny
			break
		}
	}
	if stepDir == 0 {
		t.Fatalf("no passable land neighbor found around (%d/%d)", startX, startY)
	}
	dirEN, _ := DirectionName(stepDir)

	// Schedule MOV 1 step in dirEN, then MOVT back to (startX/startY).
	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99201, 5, 'MOV',  0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99202, 5, 'MOVT', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0)
	`,
		`MOV(172,0,0,"c#93015","`+dirEN+`")`,
		`MOVT(172,0,0,"c#93015","a#`+itoa64(startMap)+`/`+itoa64(startX)+`/`+itoa64(startY)+`")`,
	)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(303))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	if summary.Results[99201].Status != orders.StatusSuccessful {
		t.Errorf("MOV result = %+v, want StatusSuccessful (expected step to %d/%d)", summary.Results[99201], stepX, stepY)
	}
	if summary.Results[99202].Status != orders.StatusSuccessful {
		t.Errorf("MOVT result = %+v, want StatusSuccessful", summary.Results[99202])
	}

	hawkAfter, err := LoadCharacterState(ctx, db, 10, 93015)
	if err != nil {
		t.Fatal(err)
	}
	if hawkAfter.XCoord != startX || hawkAfter.YCoord != startY {
		t.Errorf("Hawk after round-trip = (%d/%d), want (%d/%d)", hawkAfter.XCoord, hawkAfter.YCoord, startX, startY)
	}
	if hawkAfter.TimeLeft >= 2.0 {
		t.Errorf("Hawk time_left = %v, expected < 2.0 after moving", hawkAfter.TimeLeft)
	}
}

// walkerOnGrassland makes Hawk Wilkens (#93015), a human, a plain walker at
// the center of (22/17) on map 10, in a block of civilized grassland with
// fair weather and no temperature effect, so that his speed category is the
// human walk of 2 plus the −0.5 for guiding himself without scouting duty
// (msim_movement.Speed_Modifier_from_Guides) = 1.5.
const walkerOnGrassland = `
	UPDATE areas SET terrain_type_id = 2, roads = 0, current_weather = 1, climate_zone_id = 0, region_id = 90002
	WHERE game_id = 10 AND map_id = 10 AND x_coord_id BETWEEN 20 AND 26 AND y_coord_id BETWEEN 15 AND 19;
	UPDATE regions SET wilderness = 0 WHERE game_id = 10 AND id = 90002;
	UPDATE characters SET time_left = 1.0, current_health = 1.0, current_freshness = 1.0, applying_stealth = 0,
	    half_axis = 1, traverse_point = 0, group_id = 0, soul_in_group_id = 0, habitation_id = 0, building_id = 0,
	    origin_habitation_id = 0, origin_region_id = 0, people_id = 0,
	    constitution = (SELECT r.constitution FROM races r WHERE r.game_id = 10 AND r.id = characters.race_id)
	WHERE game_id = 10 AND id = 93015;
	DELETE FROM character_x_items WHERE game_id = 10 AND character_id = 93015;
	DELETE FROM character_x_skills WHERE game_id = 10 AND character_id = 93015 AND skill_id = 37;
	DELETE FROM character_duties WHERE game_id = 10 AND character_id = 93015;
`

// halfAxisDays is how long a speed category takes to cross a straight
// half-axis of a 20 km area: 10 km at √2^category × 20 km a day.
func halfAxisDays(category float64) float64 {
	return 10 / (math.Pow(math.Sqrt2, category) * 20)
}

// TestMovementTakesLegacyTravelTime checks myr_MOVe's time budget against
// msim_movement's speed formula: a travel day is 8 of the 10 working hours,
// the party walks from the center to the edge and on to the next center,
// and the executor pays 0.8 of the travel days it used.
func TestMovementTakesLegacyTravelTime(t *testing.T) {
	grass := halfAxisDays(1.5)
	for _, tc := range []struct {
		name, setup, order string
		x, y               int64
		travelDays         float64
	}{
		{"straight", "", `MOV(172,0,0,"c#93015","E")`, 23, 17, 2 * grass},
		{"diagonal", "", `MOV(172,0,0,"c#93015","NE")`, 23, 16, 2 * math.Sqrt2 * grass},
		// Roads count per half-axis: east out of (22/17), west into (23/17).
		{"road", `UPDATE areas SET roads = 4 WHERE game_id = 10 AND map_id = 10 AND x_coord_id = 22 AND y_coord_id = 17;
			UPDATE areas SET roads = 64 WHERE game_id = 10 AND map_id = 10 AND x_coord_id = 23 AND y_coord_id = 17;`,
			`MOV(172,0,0,"c#93015","E")`, 23, 17, 2 * halfAxisDays(2.5)},
		{"into forest", `UPDATE areas SET terrain_type_id = 3 WHERE game_id = 10 AND map_id = 10 AND x_coord_id = 23 AND y_coord_id = 17;`,
			`MOV(172,0,0,"c#93015","E")`, 23, 17, grass + halfAxisDays(-0.5)},
		{"move to", "", `MOVT(172,0,0,"c#93015","23/18")`, 23, 18, 2 * math.Sqrt2 * grass},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := copyAppDBToTemp(t)
			ctx := t.Context()
			if _, err := db.ExecContext(ctx, walkerOnGrassland+tc.setup); err != nil {
				t.Fatal(err)
			}
			if res := runDay(t, db, 172, tc.order)[99300]; res.Status != orders.StatusSuccessful {
				t.Fatalf("%s = %+v, want StatusSuccessful", tc.order, res)
			}
			hawk, err := LoadCharacterState(ctx, db, 10, 93015)
			if err != nil {
				t.Fatal(err)
			}
			if hawk.XCoord != tc.x || hawk.YCoord != tc.y {
				t.Errorf("Hawk at (%d/%d), want (%d/%d)", hawk.XCoord, hawk.YCoord, tc.x, tc.y)
			}
			if want := 1 - 0.8*tc.travelDays; math.Abs(hawk.TimeLeft-want) > 1e-9 {
				t.Errorf("time_left = %.6f, want %.6f", hawk.TimeLeft, want)
			}
			if hawk.CurrentFreshness != 1 {
				t.Errorf("freshness = %v, want 1: legacy travel does not tire", hawk.CurrentFreshness)
			}
		})
	}
}

// TestMovementContinuesNextDay checks Movement_Main's Begun result: a party
// that runs out of time stops partway along a half-axis, keeps its remaining
// steps in tdta_movement, and goes on from there the next day.
func TestMovementContinuesNextDay(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := t.Context()
	if _, err := db.ExecContext(ctx, walkerOnGrassland+`UPDATE characters SET time_left = 0.4 WHERE game_id = 10 AND id = 93015;`); err != nil {
		t.Fatal(err)
	}
	grass := halfAxisDays(1.5)
	if res := runDay(t, db, 172, `MOV(172,0,0,"c#93015","EE")`)[99300]; res.Status != orders.StatusBegun {
		t.Fatalf("day 172: MOV = %+v, want StatusBegun", res)
	}
	// 0.4 working days are 0.5 travel days: the east half-axis of (22/17),
	// then part of the west half-axis of (23/17) back toward its center.
	wantTraverse := 1 - (0.5-grass)/grass
	var x, halfAxis int64
	var traverse, timeLeft float64
	var steps string
	if err := db.QueryRowContext(ctx, `SELECT body_x_coord_id, half_axis, traverse_point, time_left,
		(SELECT step_directions FROM movements WHERE game_id = 10 AND character_id = 93015)
		FROM characters WHERE game_id = 10 AND id = 93015`).Scan(&x, &halfAxis, &traverse, &timeLeft, &steps); err != nil {
		t.Fatal(err)
	}
	if x != 23 || halfAxis != DirWest || math.Abs(traverse-wantTraverse) > 1e-9 || steps != "3" {
		t.Errorf("after day 172: x=%d half_axis=%d traverse=%.4f steps=%q, want 23, %d, %.4f, \"3\"", x, halfAxis, traverse, steps, DirWest, wantTraverse)
	}
	if math.Abs(timeLeft) > 1e-9 {
		t.Errorf("time_left = %v, want 0: a move never overspends", timeLeft)
	}

	if _, err := db.ExecContext(ctx, `UPDATE characters SET time_left = 1.0 WHERE game_id = 10 AND id = 93015`); err != nil {
		t.Fatal(err)
	}
	if res := runDay(t, db, 173)[99300]; res.Status != orders.StatusSuccessful {
		t.Fatalf("day 173: MOV = %+v, want StatusSuccessful", res)
	}
	var records int
	if err := db.QueryRowContext(ctx, `SELECT body_x_coord_id, time_left, (SELECT COUNT(*) FROM movements WHERE game_id = 10)
		FROM characters WHERE game_id = 10 AND id = 93015`).Scan(&x, &timeLeft, &records); err != nil {
		t.Fatal(err)
	}
	if want := 1 - 0.8*(wantTraverse*grass+2*grass); x != 24 || math.Abs(timeLeft-want) > 1e-9 || records != 0 {
		t.Errorf("after day 173: x=%d time_left=%.6f movements=%d, want 24, %.6f, 0", x, timeLeft, records, want)
	}
}

// TestMovementRefusesTheSea checks Switch_Area_Test_Speed: a walker has no
// travel mode at sea, so stepping into it is a user error and he stays put.
func TestMovementRefusesTheSea(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := t.Context()
	if _, err := db.ExecContext(ctx, walkerOnGrassland+`
		UPDATE areas SET terrain_type_id = 1 WHERE game_id = 10 AND map_id = 10 AND x_coord_id = 23 AND y_coord_id = 17;`); err != nil {
		t.Fatal(err)
	}
	if res := runDay(t, db, 172, `MOV(172,0,0,"c#93015","E")`)[99300]; res.Status != orders.StatusUserError {
		t.Fatalf("MOV into the sea = %+v, want StatusUserError", res)
	}
	if hawk, err := LoadCharacterState(ctx, db, 10, 93015); err != nil || hawk.XCoord != 22 {
		t.Errorf("Hawk at x=%d (err %v), want 22", hawk.XCoord, err)
	}
}

// TestDrawLineSteps checks the Bresenham steps of mstd_math, including
// VBA's half-to-even rounding of the starting numerator: 3/2 rounds to 2, so
// the diagonal comes first.
func TestDrawLineSteps(t *testing.T) {
	for _, tc := range []struct {
		x1, y1, x2, y2 int64
		want           string
	}{
		{0, 0, 3, 1, "433"},
		{0, 0, 5, 1, "33433"},
		{5, 5, 5, 2, "111"},
		{3, 3, 0, 0, "888"},
	} {
		if got := drawLineSteps(tc.x1, tc.y1, tc.x2, tc.y2); got != tc.want {
			t.Errorf("drawLineSteps(%d,%d → %d,%d) = %q, want %q", tc.x1, tc.y1, tc.x2, tc.y2, got, tc.want)
		}
	}
}

// runDay schedules orderLines for position 5 and executes day.
func runDay(t *testing.T, db *sql.DB, day int, orderLines ...string) map[int64]orders.ActionResult {
	t.Helper()
	ctx := t.Context()
	for i, line := range orderLines {
		code, _, _ := strings.Cut(line, "(")
		if _, err := db.ExecContext(ctx, `
			INSERT INTO scheduled_orders (
				game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
				module_day, retries_left, repeats_left, default_urgency,
				condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
				failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
			) VALUES (10, ?, 5, ?, 0, 0, ?, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0)`, 99300+i, code, day, line); err != nil {
			t.Fatal(err)
		}
	}
	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, day)
	RegisterAllActions(exec, random.NewSeeded(303))
	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	return summary.Results
}

func itoa64(n int64) string {
	return string([]byte(func() string {
		if n == 0 {
			return "0"
		}
		var buf [20]byte
		i := len(buf)
		neg := n < 0
		if neg {
			n = -n
		}
		for n > 0 {
			i--
			buf[i] = byte('0' + n%10)
			n /= 10
		}
		if neg {
			i--
			buf[i] = '-'
		}
		return string(buf[i:])
	}()))
}

func TestMovementOrdersReportDatabaseErrors(t *testing.T) {
	const ready = `
		UPDATE characters SET group_id = 0, habitation_id = 0, building_id = 0, time_left = 2.0, current_health = 1.0
		WHERE game_id = 10 AND id = 93015;
	`

	db, _ := copyAppDBToTemp(t)
	hawk, err := LoadCharacterState(context.Background(), db, 10, 93015)
	if err != nil {
		t.Fatal(err)
	}
	var dirEN string
	for d := DirNorth; d <= DirNorthWest && dirEN == ""; d++ {
		nx, ny := NeighborCoords(hawk.XCoord, hawk.YCoord, d)
		if a, err := LoadArea(context.Background(), db, 10, hawk.MapID, nx, ny); err == nil && a.IsLand() {
			dirEN, _ = DirectionName(d)
		}
	}
	if dirEN == "" {
		t.Fatalf("no passable land neighbor around (%d/%d)", hawk.XCoord, hawk.YCoord)
	}

	reports := runScheduledOrders(t, ready+`
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`, `MOV(172,0,0,"c#93015","`+dirEN+`")`)
	if res := reports.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
		t.Errorf("MOV when its report fails = %+v, want StatusSystemError mentioning the trigger", res)
	}

	broken := runScheduledOrders(t, ready+`ALTER TABLE areas RENAME COLUMN fords TO fords_old;`,
		`MOV(172,0,0,"c#93015","N")`,
		`MOVT(172,0,0,"c#93015","25/17")`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := broken.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "fords") {
			t.Errorf("order %d when the area lookup fails = %+v, want StatusSystemError naming the missing column", id, res)
		}
	}

	offMap := runScheduledOrders(t, ready+`
		UPDATE characters SET body_x_coord_id = 9999, body_y_coord_id = 9999 WHERE game_id = 10 AND id = 93015;
	`,
		`MOV(172,0,0,"c#93015","N")`,
		`MOVT(172,0,0,"c#93015","25/17")`,
	)
	// Check_GOB_OK refuses a location that does not exist.
	for _, id := range []int64{99600, 99601} {
		if res := offMap.Results[id]; res.Status != orders.StatusUserError || !strings.Contains(res.Message, "cannot be carried out in this area") {
			t.Errorf("order %d off the map = %+v, want a user error for the missing area", id, res)
		}
	}
}
