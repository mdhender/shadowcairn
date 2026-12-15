package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/game/sim"
	"app/models"
	"app/tests"
	"app/workflows"
)

func seedMinimalSimWorld(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	ctx := client.Context()
	sqlDB := db.From(ctx)

	_, err := sqlDB.ExecContext(ctx, `
		INSERT INTO scenarios (id, name, starting_year, starting_day, days_per_year)
		VALUES (1, 'Perditia', 501, 1, 360)
	`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.ExecContext(ctx, `
		INSERT INTO months (id, month_name, month_name_german, number_of_days)
		VALUES (1, 'Frost moon', 'Frostmond', 30),
		       (2, 'Ice moon', 'Eismond', 30)
	`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.ExecContext(ctx, `
		INSERT INTO seasons (id, season_name, season_name_german)
		VALUES (1, 'early winter', 'Frühwinter')
	`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.ExecContext(ctx, `
		INSERT INTO games (id, scenario_id, simulation_status_id, current_module_date, current_module_date_updated, scenario_date_start)
		VALUES (10, 1, 0, 10, 1, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.ExecContext(ctx, `
		INSERT INTO orders (id, order_code_german_id, order_name, order_name_german, order_type_id, basic_routine, line_cost, date_parameter, retry_parameter, repeat_parameter, executor_parameter)
		VALUES ('BMYS', 'BMYS', 'begin_Mys', 'beginne_Mys', 1, 'Get_Compiling_Player', 0, 0, 0, 0, 0),
		       ('EMYS', 'EMYS', 'end_Mys', 'beende_Mys', 1, '', 0, 0, 0, 0, 0),
		       ('IF', 'WENN', 'if', 'wenn', 1, 'If', 0, 0, 0, 0, 0),
		       ('THEN', 'DANN', 'then', 'dann', 1, 'Then', 0, 0, 0, 0, 0),
		       ('REST', 'RUHE', 'rest', 'ruhe', 4, 'myr_REST', 1, 1, 1, 1, 1)
	`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = sqlDB.ExecContext(ctx, `
		INSERT INTO characters (game_id, id, first_name, name_presented, name_presented_german, current_health, current_freshness, time_left, age, constitution, monthly_pay, payments_made)
		VALUES (10, 100, 'Carian', 'Carian', 'Carian', 0.8, 0.5, 0.5, 20.0, 3.0, 30.0, 0.0)
	`)
	if err != nil {
		t.Fatal(err)
	}
}

func TestSimulateDayWorkflowRunsAllStages(t *testing.T) {
	client := tests.New(t)
	seedMinimalSimWorld(t, client)

	run := workflowtest.Start(client, workflows.SimulateDay{
		GameID:       10,
		SeedOverride: 42,
		SkipBackup:   true,
		SkipReports:  true,
	})

	run.AssertCompleted().
		AssertStepRan("prepare").
		AssertStepRan("compile-moves").
		AssertStepRan("day-begin").
		AssertStepRan("execute-orders").
		AssertStepRan("day-end").
		AssertStepRan("finalize")

	game, err := model.Find[models.Game](client.Context(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if game.CurrentModuleDate != 11 {
		t.Errorf("CurrentModuleDate = %d, want 11", game.CurrentModuleDate)
	}
	if game.SimulationStatusID != sim.StatusIdle {
		t.Errorf("SimulationStatusID = %d, want StatusIdle", game.SimulationStatusID)
	}
}

func TestMoveSubmissionBlockedWhileGameLocked(t *testing.T) {
	client := tests.New(t)
	seedMinimalSimWorld(t, client)

	user, err := factories.User.Create(client.Context(), func(u *models.User) {
		u.Name = "Player"
		u.Email = "player@example.com"
	})
	if err != nil {
		t.Fatal(err)
	}
	acct := &models.Account{ID: 1, UserID: &user.ID, LoginName: "player"}
	if err := model.Create(client.Context(), acct); err != nil {
		t.Fatal(err)
	}
	pos := &models.Position{ID: 5, GameID: 10, AccountID: &acct.ID}
	if err := model.Create(client.Context(), pos); err != nil {
		t.Fatal(err)
	}

	// Lock the game as if a simulation tick is running.
	_, err = db.From(client.Context()).ExecContext(client.Context(), `UPDATE games SET simulation_status_id = ? WHERE id = 10`, sim.StatusRunning)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Post("/games/10/positions/5/moves", url.Values{
			"raw_move": {"REST(c#100)"},
			"lang":     {"en"},
		}).
		AssertInvalid("raw_move")
}
