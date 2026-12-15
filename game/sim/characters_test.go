package sim

import (
	"context"
	"math"
	"strings"
	"testing"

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
