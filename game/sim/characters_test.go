package sim

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"

	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

func TestFreshnessAfterRestingAndAbleness(t *testing.T) {
	// With constitution 3 (factor 1.0), resting 1 day reduces missing freshness by 0.001.
	got := FreshnessAfterResting(1.0, 0.0, 3.0)
	if math.Abs(got-0.999) > 1e-6 {
		t.Errorf("FreshnessAfterResting(1, 0, 3) = %v, want 0.999", got)
	}
	if got := FreshnessAfterResting(0.5, 0.5, 3.0); got <= 0.5 || got >= 1.0 {
		t.Errorf("FreshnessAfterResting(0.5, 0.5, 3) = %v, expected in (0.5, 1.0)", got)
	}

	c := CharacterState{
		Age:               20,
		RaceMaturityAge:   16,
		CurrentHealth:     0.8,
		CurrentFreshness:  0.25,
		CurrentSoulHealth: 1.0,
	}
	if abl := ComputeAbleness(c); math.Abs(abl-0.4) > 1e-6 {
		t.Errorf("ComputeAbleness = %v, want 0.4", abl)
	}
	c.CurrentHealth = 0
	if abl := ComputeAbleness(c); abl != 0 {
		t.Errorf("dead ComputeAbleness = %v, want 0", abl)
	}
}

func TestActionRestAndTreatWoundsAndExpressions(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Prepare Pos0005 character 93012 (Carian) and 93013 (Gwynna) in group 93003.
	_, err := db.ExecContext(ctx, `
		UPDATE characters SET current_freshness = 0.25, current_health = 1.0, time_left = 1.0
		WHERE game_id = 10 AND id = 93012
	`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `
		UPDATE characters SET current_freshness = 0.5, current_health = 0.4, time_left = 1.0
		WHERE game_id = 10 AND id = 93013
	`)
	if err != nil {
		t.Fatal(err)
	}
	// Give Carian healing skill level 5 so Treat_Wounds succeeds reliably.
	_, err = db.ExecContext(ctx, `
		INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
		VALUES (10, 93012, ?, 100, 5.0, 0)
	`, SkillHealingMedicine)
	if err != nil {
		t.Fatal(err)
	}

	// Schedule conditional REST (if HASA < 0.8 and HAST >= 0.5) and TRWO on day 172.
	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99001, 5, 'REST', 0, 0, 172, 0, 0, 0,
		 'HASA("c#93012") < 0.8 And HAST("c#93012") >= 0.5',
		 'REST(172,0,0,"c#93012",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99002, 5, 'TRWO', 0, 0, 172, 0, 0, 0,
		 '',
		 'TRWO(172,0,0,"c#93012","c#93013",0.5)', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	rng := random.NewSeeded(100)
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, rng)

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	if summary.Executed != 2 || summary.Results[99001].Status != orders.StatusSuccessful || summary.Results[99002].Status != orders.StatusSuccessful {
		t.Fatalf("summary = %+v, want Executed=2 and both StatusSuccessful", summary)
	}

	// Carian rested 0.5 days and spent 0.5 days healing: freshness near 1.0, time_left ~0.0.
	carian, err := LoadCharacterState(ctx, db, 10, 93012)
	if err != nil {
		t.Fatal(err)
	}
	if carian.CurrentFreshness <= 0.9 {
		t.Errorf("Carian freshness = %v, want > 0.9", carian.CurrentFreshness)
	}
	if math.Abs(carian.TimeLeft) > 1e-6 {
		t.Errorf("Carian time_left = %v, want 0", carian.TimeLeft)
	}

	// Gwynna was wounded at 0.4 and should now have higher health.
	gwynna, err := LoadCharacterState(ctx, db, 10, 93013)
	if err != nil {
		t.Fatal(err)
	}
	if gwynna.CurrentHealth <= 0.4 {
		t.Errorf("Gwynna health = %v, want > 0.4 after TRWO", gwynna.CurrentHealth)
	}
}

func TestCharacterOrdersTellMissingRowsFromDatabaseErrors(t *testing.T) {
	missing := runScheduledOrders(t, ``, `REST(172,0,0,"c#999999",0.5)`)
	if res := missing.Results[99600]; res.Status != orders.StatusUserError || res.Message != "executor does not belong to position" {
		t.Errorf("REST by a missing character = %+v, want StatusUserError \"executor does not belong to position\"", res)
	}

	for _, column := range []string{"ordering_game_position", "time_left"} {
		broken := runScheduledOrders(t, `ALTER TABLE characters RENAME COLUMN `+column+` TO `+column+`_old`,
			`REST(172,0,0,"c#93012",0.5)`)
		if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, column) {
			t.Errorf("REST when %s cannot be read = %+v, want StatusSystemError naming the column", column, res)
		}
	}
}

// A group's time is the least of its persons' time, counting dead
// characters, soldier units and direct subgroups, and an empty group has one
// second (Get_GOBs_Time_Left, Reduce_GOBs_Time_Left).
func TestGroupTimeCountsAllItsPersons(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	exec := func(q string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	groupTime := func(id int64) float64 {
		t.Helper()
		got, err := GetGOBTimeLeft(ctx, db, 10, int(objects.Group), id)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	check := func(what string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s = %v, want %v", what, got, want)
		}
	}

	exec(`UPDATE characters SET time_left = 0.3, current_health = 0 WHERE game_id = 10 AND id = 93012`)
	exec(`UPDATE characters SET time_left = 0.9 WHERE game_id = 10 AND id IN (93013, 93014)`)
	check("time with a dead member", groupTime(93003), 0.3)

	exec(`INSERT INTO soldier_units (game_id, id, group_id, time_left) VALUES (10, 99950, 93003, 0.2)`)
	check("time with a soldier unit", groupTime(93003), 0.2)

	exec(`INSERT INTO groups (game_id, id, parent_group_id) VALUES (10, 99901, 93003)`)
	exec(`UPDATE characters SET group_id = 99901, time_left = 0.1 WHERE game_id = 10 AND id = 93015`)
	check("time with a subgroup member", groupTime(93003), 0.1)

	exec(`INSERT INTO groups (game_id, id) VALUES (10, 99900)`)
	check("time of an empty group", groupTime(99900), 1.0/86400)

	if err := ReduceGOBTimeLeft(ctx, db, 10, int(objects.Group), 93003, 0.05); err != nil {
		t.Fatal(err)
	}
	for _, p := range []struct {
		table string
		id    int64
		want  float64
	}{
		{"characters", 93012, 0.25},
		{"characters", 93013, 0.85},
		{"characters", 93014, 0.85},
		{"soldier_units", 99950, 0.15},
		{"characters", 93015, 0.05},
	} {
		var got float64
		if err := db.QueryRowContext(ctx, `SELECT time_left FROM `+p.table+` WHERE game_id = 10 AND id = ?`, p.id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		check(fmt.Sprintf("%s %d after the group uses 0.05 days", p.table, p.id), got, p.want)
	}
}
