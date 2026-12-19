package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/game/setup"
	"app/models"
	"app/tests"
	"app/workflows"
)

func TestSetupImportFailureLeavesSubmissionRetryable(t *testing.T) {
	for _, failure := range []struct{ name, inject, restore, message string }{
		{"empty group", `INSERT INTO setup_groups (setup_position_id, name) SELECT id, 'Guard' FROM setup_positions`, `DELETE FROM setup_groups`, "failed validation"},
		{"main wage", `UPDATE setup_characters SET monthly_pay=10`, `UPDATE setup_characters SET monthly_pay=0`, "failed validation"},
		{"main loyalty", `UPDATE setup_characters SET loyalty=1, class_level=3`, `UPDATE setup_characters SET loyalty=3`, "failed validation"},
		{"missing literacy", `INSERT INTO setup_character_x_skills (setup_character_id, skill_id, level) SELECT id, 30, 1 FROM setup_characters`, `DELETE FROM setup_character_x_skills WHERE skill_id=30`, "failed validation"},
		{"second main", `INSERT INTO setup_characters (setup_position_id, is_main, first_name, character_class_id, social_class_id, faith_id, strength, constitution, intelligence, charisma, willpower, perception)
		 SELECT setup_position_id, 1, 'Bram', 6, 3, 1, 3, 3, 3, 3, 3, 3 FROM setup_characters`, `DELETE FROM setup_characters WHERE first_name='Bram'`, "failed validation"},
		{"skill", `CREATE TRIGGER interrupt BEFORE INSERT ON character_x_skills BEGIN SELECT RAISE(ABORT, 'skill interrupted'); END`, `DROP TRIGGER interrupt`, "skill interrupted"},
		{"location", `ALTER TABLE habitations RENAME TO unavailable`, `ALTER TABLE unavailable RENAME TO habitations`, "habitations"},
	} {
		t.Run(failure.name, func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			conn := db.From(ctx)
			if err := model.Create(ctx, &models.Game{ID: 30, ScenarioID: 4, SetupPoints: 100}); err != nil {
				t.Fatal(err)
			}
			seedSetupCatalog(t, client, 30)
			for _, query := range []string{
				`INSERT INTO setup_positions (game_id, account_id, name, submitted) VALUES (30, 42, 'Reed Company', 1)`,
				`INSERT INTO setup_characters (setup_position_id, is_main, first_name, character_class_id, social_class_id, faith_id, strength, constitution, intelligence, charisma, willpower, perception)
				 SELECT id, 1, 'Edric', 6, 3, 1, 3, 3, 3, 3, 3, 3 FROM setup_positions WHERE game_id=30`,
				`INSERT INTO setup_character_x_skills (setup_character_id, skill_id, level) SELECT id, 31, 1 FROM setup_characters`,
				failure.inject,
			} {
				if _, err := conn.ExecContext(ctx, query); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := setup.DownloadSubmittedForGame(ctx, conn, 30, time.Now()); err == nil || !strings.Contains(err.Error(), failure.message) {
				t.Fatalf("import error = %v, want %s", err, failure.message)
			}
			client.AssertDatabaseHas("setup_positions", db.Values{"game_id": 30, "submitted": true, "downloaded": false})
			client.AssertDatabaseCount("positions", 0)
			client.AssertDatabaseCount("characters", 0)
			if _, err := conn.ExecContext(ctx, failure.restore); err != nil {
				t.Fatal(err)
			}
			results, err := setup.DownloadSubmittedForGame(ctx, conn, 30, time.Now())
			if err != nil || len(results) != 1 {
				t.Fatalf("retry = %v, %v", results, err)
			}
			client.AssertDatabaseCount("positions", 1)
			client.AssertDatabaseCount("characters", 1)
			client.AssertDatabaseHas("positions", db.Values{"main_character_id": results[0].MainCharacterID})
			client.AssertDatabaseHas("character_x_skills", db.Values{"character_id": results[0].MainCharacterID, "skill_id": 31})
			client.AssertDatabaseHas("character_x_languages", db.Values{"character_id": results[0].MainCharacterID, "language_id": 7, "fluent": true, "literate": false})
			client.AssertDatabaseHas("characters", db.Values{"id": results[0].MainCharacterID, "body_map_id": 1, "body_x_coord_id": 1, "body_y_coord_id": 1})
			client.AssertDatabaseHas("setup_positions", db.Values{"downloaded": true, "imported_position_id": results[0].PositionID})
		})
	}
}

// SC-P2-15: morg_download_setups.bas uses Setup_Language for the new position.
func TestSetupReportLanguageFollowsRegistration(t *testing.T) {
	for _, tc := range []struct{ languageID, want string }{{"1", "ENGLISH"}, {"2", "GERMAN"}} {
		t.Run(tc.want, func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			conn := db.From(ctx)
			seedReportFixture(t, client)
			seedSetupCatalog(t, client, 10)
			if _, err := conn.ExecContext(ctx, `UPDATE games SET accept_new_positions=1 WHERE id=10`); err != nil {
				t.Fatal(err)
			}
			client.Post("/register", url.Values{
				"name": {"Reed"}, "login_name": {"reed"}, "email": {"reed@example.com"},
				"setup_language_id": {tc.languageID}, "password": {"secret12345"},
			}).AssertRedirect("/account")
			player, err := model.Query[models.User]().WhereEq("email", "reed@example.com").First(ctx)
			if err != nil {
				t.Fatal(err)
			}
			client.ActingAs(&player).Post("/setup", url.Values{"game_id": {"10"}, "name": {"Reed Company"}}).
				AssertProp("draft.alternative_language", tc.want == "GERMAN")
			var id int64
			if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_positions WHERE name='Reed Company'`).Scan(&id); err != nil {
				t.Fatal(err)
			}
			show := fmt.Sprintf("/setup/%d", id)
			client.ActingAs(&player).Patch(show, url.Values{"name": {"Reed Guard"}}).AssertRedirect(show)
			client.ActingAs(&player).Post(show+"/entities", url.Values{"kind": {"character"}, "first_name": {"Edric"}}).AssertRedirect(show)
			var charID int64
			if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_characters WHERE setup_position_id=?`, id).Scan(&charID); err != nil {
				t.Fatal(err)
			}
			client.ActingAs(&player).Patch(fmt.Sprintf("%s/characters/%d", show, charID), characterForm("Edric", "Vane", "3")).AssertRedirect(show)
			client.ActingAs(&player).Post(show+"/submission", nil).AssertRedirect(show)
			result, err := setup.DownloadPosition(ctx, conn, id, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			path := fmt.Sprintf("/games/10/positions/%d/report", result.PositionID)
			client.ActingAs(&player).Get(path).AssertProp("report.lang", tc.want)
			client.ActingAs(&player).Get(path+"?lang=de").AssertProp("report.lang", "GERMAN")
			client.ActingAs(&player).Get(path+"?lang=en").AssertProp("report.lang", "ENGLISH")
		})
	}
}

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

	seedSetupCatalog(t, client, 30)
	for _, query := range []string{
		`INSERT INTO soldier_types (game_id, id, soldier_type_name, race_id) VALUES (30,16,'archers',1),(30,14,'swordsmen',1),(30,3001,'orc-warriors',4)`,
		`INSERT INTO setup_soldier_types (game_id, soldier_type_id, setup_cost) VALUES (30,16,0),(30,14,1),(30,3001,0)`,
		`INSERT OR IGNORE INTO setup_soldier_experience_levels (id, soldier_experience_level_name) VALUES (1,'standard'),(2,'veteran')`,
		`INSERT INTO setup_soldier_experience_level_rules (game_id, soldier_experience_level_id, setup_cost) VALUES (30,1,0.25),(30,2,1)`,
		`INSERT INTO races (game_id, id, race_name, maturity_age, life_span, size, charisma, intelligence, supernaturalism, willpower, morality, consistency, agility, beauty, constitution, life, quickness, strength, perception, weight)
		 VALUES (30, 2, 'dwarf', 60, 500, 2, 2.5, 3, 2, 4, 3, 3.5, 3, 2, 4.5, 3, 2, 4, 4, 80)`,
		`INSERT INTO setup_races (game_id, race_id, setup_cost) VALUES (30, 2, 0)`,
		`INSERT INTO setup_race_x_sexes (game_id, sex_id, race_id, setup_cost) VALUES (30, 1, 2, 0)`,
		`INSERT INTO peoples (game_id, id, people_name, language_id) VALUES (30, 2, 'Hwordal', 8)`,
		`INSERT INTO setup_peoples (game_id, people_id, setup_cost) VALUES (30, 2, 0)`,
		`INSERT INTO setup_race_x_peoples (game_id, people_id, race_id) VALUES (30, 2, 2)`,
	} {
		if _, err := sqlDB.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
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
	charIDs := map[string]int64{}
	for _, name := range []string{"Bram", "Lyra"} {
		var id int64
		if err := sqlDB.QueryRowContext(ctx, `SELECT id FROM setup_characters WHERE setup_position_id = ? AND first_name = ?`, setupID, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		charIDs[name] = id
	}
	bram := fmt.Sprintf("/setup/%d/characters/%d", setupID, charIDs["Bram"])
	// SC-P2-07: class.myrCharacter.php shows monthly pay only for controlled characters.
	main := characterForm("Bram", "Ironclad", "3")
	main.Set("monthly_pay", "200")
	client.ActingAs(&player).Patch(bram, main).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.AssertDatabaseHas("setup_characters", db.Values{"id": charIDs["Bram"], "monthly_pay": 0, "setup_cost": 16.0})
	lyra := characterForm("Lyra", "Swift", "3")
	lyra.Set("loyalty", "4.5") // the free bonus of half Bram's charisma
	lyra.Set("monthly_pay", "10")
	lyraPath := fmt.Sprintf("/setup/%d/characters/%d", setupID, charIDs["Lyra"])
	client.ActingAs(&player).Patch(lyraPath, lyra).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.AssertDatabaseHas("setup_characters", db.Values{"id": charIDs["Lyra"], "setup_cost": 15.0})
	lyra.Del("monthly_pay")
	// class.myrCharacter.php::savePeople promotes a basic purchase to native fluency.
	client.ActingAs(&player).Post(lyraPath+"/choices", url.Values{"kind": {"language"}, "choice_id": {"8"}}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.AssertDatabaseHas("setup_character_x_languages", db.Values{"setup_character_id": charIDs["Lyra"], "language_id": 8, "fluent": false})
	lyra.Set("race_id", "2")
	lyra.Set("people_id", "2")
	lyra.Set("age_phase_id", "4")
	client.ActingAs(&player).Patch(lyraPath, lyra).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.AssertDatabaseHas("setup_characters", db.Values{"id": charIDs["Lyra"], "setup_cost": 11.0})
	client.AssertDatabaseMissing("setup_character_x_languages", db.Values{"setup_character_id": charIDs["Lyra"], "language_id": 8})
	for _, choice := range []url.Values{
		{"kind": {"skill"}, "choice_id": {"30"}, "level": {"2"}},
		{"kind": {"trait"}, "choice_id": {"2"}},
		{"kind": {"language"}, "choice_id": {"8"}, "fluent": {"1"}},
		{"kind": {"spell_symbol"}, "choice_id": {"9"}},
		{"kind": {"item"}, "choice_id": {"1"}, "amount": {"100"}},
	} {
		client.ActingAs(&player).Post(bram+"/choices", choice).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	}

	client.ActingAs(&player).Post(entitiesURL, url.Values{
		"kind": {"group"}, "name": {"Iron Host"},
	}).AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	var groupID int64
	if err := sqlDB.QueryRowContext(ctx, `SELECT id FROM setup_groups WHERE setup_position_id = ? LIMIT 1`, setupID).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	// SC-P2-06: class.myrGroup.php::check sums all units in each group (game 10 minimum 5).
	show := fmt.Sprintf("/setup/%d", setupID)
	unit := url.Values{"kind": {"soldier_unit"}, "setup_group_id": {fmt.Sprint(groupID)}, "amount": {"4"}, "soldier_type_id": {"16"}, "experience_level_id": {"1"}}
	client.ActingAs(&player).Post(show+"/submission", nil).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": false})
	client.ActingAs(&player).Post(entitiesURL, unit).AssertRedirect(show)
	client.ActingAs(&player).Post(show+"/submission", nil).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": false})
	unit.Set("amount", "1")
	unit.Set("experience_level_id", "2")
	unit.Set("soldier_type_id", "3001")
	client.ActingAs(&player).Post(entitiesURL, unit).AssertStatus(422)
	unit.Set("soldier_type_id", "14")
	client.ActingAs(&player).Post(entitiesURL, unit).AssertRedirect(show)
	client.AssertDatabaseHas("setup_groups", db.Values{"id": groupID, "setup_cost": 18.0})
	client.ActingAs(&player).Get(show).AssertProp("has_errors", false)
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

	// Import consumes the pending submission, even for the administrator.
	client.ActingAs(&admin).Delete(fmt.Sprintf("/setup/%d/submission", setupID)).AssertNotFound()
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "downloaded": true, "submitted": true})
	client.AssertDatabaseHas("positions", db.Values{"game_id": int64(30), "name": "Ironclad Vanguard"})
	client.ActingAs(&player).Post("/setup", url.Values{"game_id": {"30"}, "name": {"Second"}}).AssertInvalid("game_id")

	// A submission saved before #122 must not give the player a second live position.
	var extraID int64
	if err := sqlDB.QueryRowContext(ctx, `INSERT INTO setup_positions (game_id, account_id, name, submitted)
		VALUES (30, ?, 'Excess', 1) RETURNING id`, playerAcct.ID).Scan(&extraID); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO setup_characters (setup_position_id, is_main, first_name,
		character_class_id, social_class_id, faith_id, strength, constitution, intelligence, charisma, willpower, perception)
		VALUES (?, 1, 'Orin', 6, 3, 1, 3, 3, 3, 3, 3, 3)`, extraID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Post(fmt.Sprintf("/gm/setup/%d/download", extraID), url.Values{}).AssertStatus(http.StatusConflict)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": extraID, "downloaded": false})
	client.AssertDatabaseMissing("positions", db.Values{"game_id": 30, "name": "Excess"})
	client.AssertDatabaseMissing("characters", db.Values{"game_id": 30, "first_name": "Orin"})

	// Download_Character copies the racial weight saved by class.myrCharacter.php::saveRace.
	client.AssertDatabaseHas("characters", db.Values{"game_id": int64(30), "first_name": "Bram", "weight": 75.0})
	client.AssertDatabaseHas("characters", db.Values{"game_id": int64(30), "first_name": "Lyra", "weight": 80.0, "loyalty": 4.5, "class_level": 2.0})
	var liveBram int64
	if err := sqlDB.QueryRowContext(ctx, `SELECT id FROM characters WHERE game_id = 30 AND first_name = 'Bram'`).Scan(&liveBram); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("character_x_skills", db.Values{"game_id": int64(30), "character_id": liveBram, "skill_id": int64(30), "effective_skill_level": 2.0, "experience_points": 400.0})
	client.AssertDatabaseHas("character_x_skills", db.Values{"game_id": int64(30), "character_id": liveBram, "skill_id": int64(21)})
	client.AssertDatabaseHas("character_x_character_traits", db.Values{"game_id": int64(30), "character_id": liveBram, "character_trait_id": int64(2)})
	client.AssertDatabaseHas("character_x_languages", db.Values{"game_id": int64(30), "character_id": liveBram, "language_id": int64(8), "fluent": true, "literate": true})
	client.AssertDatabaseHas("character_x_languages", db.Values{"game_id": 30, "character_id": liveBram, "language_id": 7, "fluent": true, "literate": true})
	client.AssertDatabaseCount("character_x_languages", 3)
	// morg_download_setups.Download_Character and mstd_character.Age_Phase_Boundaries:
	// human middle age covers 1/7 to 3/7 of adult life; dwarf old age covers the remaining 4/7.
	for _, tc := range []struct {
		name      string
		low, high float64
	}{{"Bram", 27.143, 51.429}, {"Lyra", 248.571, 500}} {
		var id int64
		var age, body float64
		if err := sqlDB.QueryRowContext(ctx, `SELECT id, age, COALESCE(body_age, -1) FROM characters WHERE game_id=30 AND first_name=?`, tc.name).Scan(&id, &age, &body); err != nil {
			t.Fatal(err)
		}
		if age < tc.low || age > tc.high || body != age {
			t.Errorf("%s age/body %v/%v, want both in [%v, %v]", tc.name, age, body, tc.low, tc.high)
		}
		if tc.name == "Lyra" {
			client.AssertDatabaseHas("character_x_languages", db.Values{"character_id": id, "language_id": 8, "fluent": true, "literate": false})
		}
	}
	client.AssertDatabaseHas("character_x_spell_symbols", db.Values{"game_id": int64(30), "character_id": liveBram, "spell_symbol_id": int64(9)})
	client.AssertDatabaseHas("character_x_items", db.Values{"game_id": int64(30), "character_id": liveBram, "item_id": int64(1), "amount": int64(100)})
	client.AssertDatabaseHas("groups", db.Values{"game_id": int64(30), "group_name": "Iron Host"})
	client.AssertDatabaseHas("soldier_units", db.Values{"game_id": 30, "amount": 4, "soldier_type_id": 16, "experience_level": 1})
	client.AssertDatabaseHas("soldier_units", db.Values{"game_id": 30, "amount": 1, "soldier_type_id": 14, "experience_level": 2})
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
