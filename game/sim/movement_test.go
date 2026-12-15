package sim

import (
	"context"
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
