package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/game/setup"
	"app/models"
	"app/tests"
	"app/workflows"
)

func TestInitializeNewGameFromScenarioPassesDayOneTick(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	sqlDB := db.From(ctx)

	// Seed scenario + calendar reference tables.
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO scenarios (id, name, starting_year, starting_day, days_per_year)
		VALUES (2, 'New Frontier', 510, 1, 360)
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO months (id, month_name, month_name_german, number_of_days)
		VALUES (1, 'Frost moon', 'Frostmond', 30)
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO seasons (id, season_name, season_name_german)
		VALUES (1, 'early winter', 'Frühwinter')
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO orders (id, order_code_german_id, order_name, order_name_german, order_type_id, basic_routine, line_cost, date_parameter, retry_parameter, repeat_parameter, executor_parameter)
		VALUES ('BMYS', 'BMYS', 'begin_Mys', 'beginne_Mys', 1, 'Get_Compiling_Player', 0, 0, 0, 0, 0),
		       ('EMYS', 'EMYS', 'end_Mys', 'beende_Mys', 1, '', 0, 0, 0, 0, 0),
		       ('IF', 'WENN', 'if', 'wenn', 1, 'If', 0, 0, 0, 0, 0),
		       ('THEN', 'DANN', 'then', 'dann', 1, 'Then', 0, 0, 0, 0, 0)
	`); err != nil {
		t.Fatal(err)
	}

	res, err := setup.InitializeGame(ctx, sqlDB, setup.InitGameOptions{
		GameID:          20,
		ScenarioID:      2,
		GamemasterName:  "Channing",
		SetupPoints:     120,
		MapWidth:        4,
		MapHeight:       4,
		StarterTownName: "Haven",
		StarterEstate:   "Haven Fields",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.AreasCreated != 16 {
		t.Fatalf("AreasCreated = %d, want 16", res.AreasCreated)
	}

	client.AssertDatabaseHas("games", db.Values{"id": int64(20), "scenario_id": int64(2), "current_module_date": int64(1)})
	client.AssertDatabaseHas("habitations", db.Values{"game_id": int64(20), "habitation_name": "Haven"})
	client.AssertDatabaseHas("estates", db.Values{"game_id": int64(20), "estate_name": "Haven Fields"})

	// Run a full day-1 SimulateDay workflow tick on the freshly initialized game.
	run := workflowtest.Start(client, workflows.SimulateDay{
		GameID:       20,
		SeedOverride: 101,
		SkipBackup:   true,
		SkipReports:  true,
	})
	run.AssertCompleted().
		AssertStepRan("prepare").
		AssertStepRan("day-begin").
		AssertStepRan("day-end").
		AssertStepRan("finalize")

	game, err := model.Find[models.Game](ctx, 20)
	if err != nil {
		t.Fatal(err)
	}
	if game.CurrentModuleDate != 2 {
		t.Fatalf("CurrentModuleDate after day-1 tick = %d, want 2", game.CurrentModuleDate)
	}
}

func TestAdminCanInitializeGameViaEndpoint(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	if _, err := db.From(ctx).ExecContext(ctx, `
		INSERT INTO scenarios (id, name, starting_year, starting_day, days_per_year)
		VALUES (3, 'Archipelago', 520, 1, 360)
	`); err != nil {
		t.Fatal(err)
	}

	player := client.Create(factories.User)
	playerAcct := models.Account{UserID: &player.ID, LoginName: "nonadmin2", IsAdmin: false}
	if err := model.Create(ctx, &playerAcct); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&player).Post("/gm/games", url.Values{
		"game_id":     {"21"},
		"scenario_id": {"3"},
	}).AssertStatus(http.StatusForbidden)

	admin := client.Create(factories.User)
	adminAcct := models.Account{UserID: &admin.ID, LoginName: "admin2", IsAdmin: true}
	if err := model.Create(ctx, &adminAcct); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Post("/gm/games", url.Values{
		"game_id":           {"21"},
		"scenario_id":       {"3"},
		"starter_town_name": {"Port Royal"},
	}).AssertRedirect("/gm")

	client.AssertDatabaseHas("games", db.Values{"id": int64(21), "scenario_id": int64(3)})
	client.AssertDatabaseHas("habitations", db.Values{"game_id": int64(21), "habitation_name": "Port Royal"})
}
