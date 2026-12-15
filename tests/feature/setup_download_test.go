package feature_test

import (
	"fmt"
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

func TestSubmittedSetupPositionImportsIntoLiveGame(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	sqlDB := db.From(ctx)

	// Seed minimal scenario + calendar + orders reference tables.
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO scenarios (id, name, starting_year, starting_day, days_per_year) VALUES (4, 'Dawn', 501, 1, 360)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO months (id, month_name, month_name_german, number_of_days) VALUES (1, 'Frost moon', 'Frostmond', 30)`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO seasons (id, season_name, season_name_german) VALUES (1, 'early winter', 'Frühwinter')`); err != nil {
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

	if _, err := setup.InitializeGame(ctx, sqlDB, setup.InitGameOptions{
		GameID:      30,
		ScenarioID:  4,
		SetupPoints: 200,
	}); err != nil {
		t.Fatal(err)
	}

	player := client.Create(factories.User)
	playerAcct := models.Account{UserID: &player.ID, LoginName: "founder"}
	if err := model.Create(ctx, &playerAcct); err != nil {
		t.Fatal(err)
	}
	admin := client.Create(factories.User)
	adminAcct := models.Account{UserID: &admin.ID, LoginName: "gm_importer", IsAdmin: true}
	if err := model.Create(ctx, &adminAcct); err != nil {
		t.Fatal(err)
	}

	// Player creates and populates a setup draft.
	client.ActingAs(&player).Post("/setup", url.Values{
		"game_id": {"30"},
		"name":    {"Ironclad Vanguard"},
	}).AssertOK()

	var setupID int64
	if err := sqlDB.QueryRowContext(ctx, `SELECT id FROM setup_positions WHERE account_id = ? LIMIT 1`, playerAcct.ID).Scan(&setupID); err != nil {
		t.Fatal(err)
	}

	entitiesURL := fmt.Sprintf("/setup/%d/entities", setupID)
	client.ActingAs(&player).Post(entitiesURL, url.Values{
		"kind": {"character"}, "is_main": {"1"}, "first_name": {"Bram"}, "family_name": {"Ironclad"},
	}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.ActingAs(&player).Post(entitiesURL, url.Values{
		"kind": {"character"}, "first_name": {"Lyra"}, "family_name": {"Swift"},
	}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.ActingAs(&player).Post(entitiesURL, url.Values{
		"kind": {"group"}, "name": {"Iron Host"},
	}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	var groupID int64
	if err := sqlDB.QueryRowContext(ctx, `SELECT id FROM setup_groups WHERE setup_position_id = ? LIMIT 1`, setupID).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&player).Post(entitiesURL, url.Values{
		"kind": {"soldier_unit"}, "setup_group_id": {fmt.Sprintf("%d", groupID)}, "amount": {"12"},
	}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.ActingAs(&player).Post(entitiesURL, url.Values{
		"kind": {"habitation"}, "name": {"Ironhold"}, "inhabitants": {"250"}, "has_wall": {"1"},
	}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.ActingAs(&player).Post(entitiesURL, url.Values{
		"kind": {"building"}, "name": {"Iron Forge"}, "building_type_id": {"3"}, "setup_cost": {"12"},
	}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	// Submit position.
	client.ActingAs(&player).Post(fmt.Sprintf("/setup/%d/submission", setupID), url.Values{}).
		AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	// Non-admin cannot trigger setup download.
	client.ActingAs(&player).Post(fmt.Sprintf("/gm/setup/%d/download", setupID), url.Values{}).
		AssertStatus(http.StatusForbidden)

	// Admin imports setup into live game 30.
	client.ActingAs(&admin).Post(fmt.Sprintf("/gm/setup/%d/download", setupID), url.Values{}).
		AssertRedirect("/gm")

	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "downloaded": true})
	client.AssertDatabaseHas("positions", db.Values{"game_id": int64(30), "name": "Ironclad Vanguard"})
	client.AssertDatabaseHas("characters", db.Values{"game_id": int64(30), "first_name": "Bram"})
	client.AssertDatabaseHas("characters", db.Values{"game_id": int64(30), "first_name": "Lyra"})
	client.AssertDatabaseHas("groups", db.Values{"game_id": int64(30), "group_name": "Iron Host"})
	client.AssertDatabaseHas("soldier_units", db.Values{"game_id": int64(30), "amount": int64(12)})
	client.AssertDatabaseHas("habitations", db.Values{"game_id": int64(30), "habitation_name": "Ironhold"})
	client.AssertDatabaseHas("buildings", db.Values{"game_id": int64(30), "building_name": "Iron Forge"})

	// Verify the live game with the imported position passes a SimulateDay tick cleanly.
	run := workflowtest.Start(client, workflows.SimulateDay{
		GameID:       30,
		SeedOverride: 77,
		SkipBackup:   true,
		SkipReports:  true,
	})
	run.AssertCompleted()
}
