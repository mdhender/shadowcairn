package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

func TestTrainingTeachOddJobsAndForage(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Ensure Carian (#93012), Gwynna (#93013), Hawk (#93015) have full time_left.
	_, err := db.ExecContext(ctx, `
		UPDATE characters SET time_left = 1.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id IN (93012, 93013, 93015);
		UPDATE characters SET group_id = 0, soul_in_group_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93013;
	`)
	if err != nil {
		t.Fatal(err)
	}
	// Give Carian skill #13 (foraging) level 4 so he can teach it.
	_, err = db.ExecContext(ctx, `
		INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
		VALUES (10, 93012, ?, 160, 4.0, 0)
	`, SkillForaging)
	if err != nil {
		t.Fatal(err)
	}

	// Capture baseline shilling & food counts.
	var shillingsBefore, foodBefore float64
	_ = db.QueryRowContext(ctx, `SELECT COALESCE(amount,0)+COALESCE(fraction,0) FROM character_x_items WHERE game_id=10 AND character_id=93013 AND item_id=?`, ItemShilling).Scan(&shillingsBefore)
	_ = db.QueryRowContext(ctx, `SELECT COALESCE(amount,0)+COALESCE(fraction,0) FROM character_x_items WHERE game_id=10 AND character_id=93015 AND item_id=?`, ItemFood).Scan(&foodBefore)
	forageExp := func() float64 {
		var exp float64
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(experience_points), 0) FROM character_x_skills WHERE game_id = 10 AND character_id = 93013 AND skill_id = ?`, SkillForaging).Scan(&exp); err != nil {
			t.Fatal(err)
		}
		return exp
	}
	gwynnaForageBefore := forageExp()

	// Schedule TEAC (Carian teaches foraging), TRN (Gwynna trains foraging with Carian),
	// ODDJ (Gwynna works odd jobs), and FOR (Hawk forages).
	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99101, 5, 'TEAC', 0, 0, 172, 0, 0, 0, '', 'TEAC(172,0,0,"c#93012","sk#13",0.5,0,5)', 0, 3, 0, 0, 0, 0),
		(10, 99102, 5, 'TRN',  0, 0, 172, 0, 0, 0, '', 'TRN(172,0,0,"c#93013","sk#13","c#93012",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99103, 5, 'ODDJ', 0, 0, 172, 0, 0, 0, '', 'ODDJ(172,0,0,"c#93013",0.5,0,0)', 0, 3, 0, 0, 0, 0),
		(10, 99104, 5, 'FOR',  0, 0, 172, 0, 0, 0, '', 'FOR(172,0,0,"c#93015",1.0,0,0,1)', 0, 3, 0, 0, 0, 0)
	`)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	rng := random.NewSeeded(202)
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, rng)

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	for _, oid := range []int64{99101, 99102, 99103, 99104} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}

	// Verify TEAC persisted in teaches.
	var teachObj int64
	if err := db.QueryRowContext(ctx, `SELECT object_id FROM teaches WHERE game_id = 10 AND teacher_id = 93012`).Scan(&teachObj); err != nil || teachObj != SkillForaging {
		t.Errorf("teaches row = (%d, %v), want (%d, nil)", teachObj, err, SkillForaging)
	}

	// Verify TRN gave Gwynna foraging experience. Below 100 points it gives
	// no skill level yet.
	if after := forageExp(); after <= gwynnaForageBefore {
		t.Errorf("Gwynna foraging experience = %v, want > %v", after, gwynnaForageBefore)
	}

	// Verify ODDJ earned shillings for Gwynna.
	var shillingsAfter float64
	_ = db.QueryRowContext(ctx, `SELECT COALESCE(amount,0)+COALESCE(fraction,0) FROM character_x_items WHERE game_id=10 AND character_id=93013 AND item_id=?`, ItemShilling).Scan(&shillingsAfter)
	if shillingsAfter <= shillingsBefore {
		t.Errorf("Gwynna shillings = %v, want > %v", shillingsAfter, shillingsBefore)
	}

	// Verify FOR gathered food for Hawk.
	var foodAfter float64
	_ = db.QueryRowContext(ctx, `SELECT COALESCE(amount,0)+COALESCE(fraction,0) FROM character_x_items WHERE game_id=10 AND character_id=93015 AND item_id=?`, ItemFood).Scan(&foodAfter)
	if foodAfter <= foodBefore {
		t.Errorf("Hawk food = %v, want > %v", foodAfter, foodBefore)
	}

	// Verify HasAdvancement checks cleanly against game 10.
	if _, err := HasAdvancement(ctx, db, 10, int(objects.Character), 93012, AdvancementIronWorking); err != nil {
		t.Error(err)
	}
}

func TestTrainingOrdersReportDatabaseErrors(t *testing.T) {
	ready := `
		UPDATE characters SET time_left = 3.0, current_health = 1.0, current_freshness = 1.0
		WHERE game_id = 10 AND id IN (93012, 93013, 93015);
		UPDATE characters SET group_id = 0, soul_in_group_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93013;
		INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
		VALUES (10, 93012, 13, 160, 4.0, 0);
	`
	summary := runScheduledOrders(t, ready+`
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`,
		`TEAC(172,0,0,"c#93012","sk#13",0.5,0,5)`,
		`TRN(172,0,0,"c#93013","sk#13","c#93012",0.5)`,
		`ODDJ(172,0,0,"c#93013",0.5,0,0)`,
		`FOR(172,0,0,"c#93015",1.0,0,0,1)`,
	)
	for _, id := range []int64{99600, 99601, 99602, 99603} {
		if res := summary.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}

	broken := runScheduledOrders(t, ready+`ALTER TABLE teaches RENAME COLUMN salary TO salary_old;`,
		`TRN(172,0,0,"c#93013","sk#13","c#93012",0.5)`,
		`TRN(172,0,0,"c#93013","sk#13","b#90028",0.5)`,
	)
	if res := broken.Results[99600]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "salary") {
		t.Errorf("TRN when the salary lookup fails = %+v, want StatusSystemError naming the missing column", res)
	}
	if res := broken.Results[99601]; res.Status != orders.StatusSuccessful {
		t.Errorf("TRN at a teaching building = %+v, want StatusSuccessful", res)
	}
}
