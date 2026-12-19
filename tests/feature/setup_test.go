package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/game/setup"
	"app/models"
	"app/tests"
)

// seedSetupCatalog gives a game a small Setup System catalog priced like
// game 10: humans of one people, a warrior class, and a few skills, traits,
// languages, one spell symbol and shillings.
func seedSetupCatalog(t *testing.T, client *laraveltest.Client, gameID int64) {
	t.Helper()
	ctx := client.Context()
	statements := []string{
		`INSERT INTO races (game_id, id, race_name, size, charisma, intelligence, supernaturalism, willpower, morality, consistency,
		  agility, beauty, constitution, life, quickness, strength, perception, maturity_age, life_span, weight)
		 VALUES (?, 1, 'human', 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 15, 100, 75)`,
		`INSERT INTO setup_races (game_id, race_id, setup_cost) VALUES (?, 1, 0)`,
		`INSERT INTO setup_race_x_sexes (game_id, sex_id, race_id, setup_cost) VALUES (?, 1, 1, 0), (?, 2, 1, 0)`,
		`INSERT INTO peoples (game_id, id, people_name, language_id) VALUES (?, 1, 'Thelarian', 7)`,
		`INSERT INTO setup_peoples (game_id, people_id, setup_cost) VALUES (?, 1, 0)`,
		`INSERT INTO setup_race_x_peoples (game_id, people_id, race_id) VALUES (?, 1, 1)`,
		`INSERT INTO setup_age_phases (game_id, age_phase_id, setup_cost) VALUES (?, 3, 0), (?, 4, -5)`,
		`INSERT INTO setup_character_classes (game_id, character_class_id, setup_cost) VALUES (?, 6, 0)`,
		`INSERT INTO setup_social_classes (game_id, social_class_id, setup_cost) VALUES (?, 3, 0)`,
		`INSERT INTO setup_character_class_x_social_classes (game_id, character_class_id, social_class_id) VALUES (?, 6, 3)`,
		`INSERT INTO faiths (game_id, id, faith_name) VALUES (?, 1, 'the old gods')`,
		`INSERT INTO setup_faiths (game_id, faith_id, setup_cost) VALUES (?, 1, 0)`,
		`INSERT INTO setup_skills (game_id, skill_id) VALUES (?, 21), (?, 30), (?, 31)`,
		`INSERT INTO skill_x_character_classes (game_id, skill_id, character_class_id, skill_class_relation_id) VALUES (?, 31, 6, 2)`,
		`INSERT INTO setup_character_traits (game_id, character_trait_id, setup_cost) VALUES (?, 1, 7), (?, 2, -5)`,
		`INSERT INTO languages (game_id, id, language_name) VALUES (?, 7, 'Thelarian'), (?, 8, 'Hwordal')`,
		`INSERT INTO setup_languages (game_id, language_id) VALUES (?, 7), (?, 8)`,
		`INSERT INTO spell_symbols (game_id, id, skill_id, spell_symbol_name) VALUES (?, 9, 30, 'Ignis')`,
		`INSERT INTO setup_spell_symbols (game_id, spell_symbol_id, setup_cost) VALUES (?, 9, 1.5)`,
		`INSERT INTO items (game_id, id, item_name, price, money, money_value) VALUES (?, 1, 'shilling', 0.87, 1, 1)`,
		`INSERT INTO setup_items (game_id, item_id) VALUES (?, 1)`,
	}
	shared := []string{
		`INSERT OR IGNORE INTO sexes (id, sex) VALUES (1, 'male'), (2, 'female')`,
		`INSERT OR IGNORE INTO age_phases (id, age_phase_name) VALUES (3, 'middle-aged'), (4, 'old')`,
		`INSERT OR IGNORE INTO character_classes (id, character_class_name) VALUES (6, 'warrior')`,
		`INSERT OR IGNORE INTO social_classes (id, social_class_general_name) VALUES (3, 'middle class')`,
		`INSERT OR IGNORE INTO skills (id, skill_name, literacy_needed) VALUES (21, 'literacy', 0), (30, 'alchemy', 1), (31, 'swordsmanship', 0)`,
		`INSERT OR IGNORE INTO character_traits (id, opposite_trait_id, character_trait_name) VALUES (1, 2, 'ambitious'), (2, 1, 'lazy')`,
	}
	for _, s := range shared {
		if _, err := db.From(ctx).ExecContext(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	for _, s := range statements {
		args := make([]any, strings.Count(s, "?"))
		for i := range args {
			args[i] = gameID
		}
		if _, err := db.From(ctx).ExecContext(ctx, s, args...); err != nil {
			t.Fatalf("%v\n%s", err, s)
		}
	}
}

// characterForm is the descriptors and attributes form of a human warrior.
func characterForm(first, family string, charisma string) url.Values {
	v := url.Values{
		"first_name": {first}, "family_name": {family}, "use_first_name": {"1"}, "use_family_name": {"1"},
		"race_id": {"1"}, "sex_id": {"1"}, "age_phase_id": {"3"}, "people_id": {"1"}, "character_class_id": {"6"},
		"social_class_id": {"3"}, "faith_id": {"1"}, "class_level": {"2"}, "morality": {"5"},
	}
	for _, name := range []string{"size", "intelligence", "supernaturalism", "willpower", "consistency", "loyalty", "agility",
		"beauty", "constitution", "life", "quickness", "strength", "perception"} {
		v.Set(name, "3")
	}
	v.Set("charisma", charisma)
	return v
}

// class.myrCharacter.php::saveCharacterClass clears even previously valid grants.
func TestSetupClassChangeRepricesGrantedSkills(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conn := db.From(ctx)
	user := client.Create(factories.User)
	acct := models.Account{UserID: &user.ID, LoginName: "builder"}
	if err := model.Create(ctx, &acct); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Game{ID: 801, ScenarioID: 1, AcceptNewPositions: true, SetupPoints: 100}); err != nil {
		t.Fatal(err)
	}
	seedSetupCatalog(t, client, 801)
	for _, query := range []string{
		`INSERT INTO character_classes (id, character_class_name) VALUES (7, 'white mage')`,
		`INSERT INTO setup_character_classes (game_id, character_class_id, setup_cost) VALUES (801, 7, 0)`,
		`INSERT INTO setup_character_class_x_social_classes (game_id, character_class_id, social_class_id) VALUES (801, 7, 3)`,
		`INSERT INTO skill_x_character_classes (game_id, skill_id, character_class_id, skill_class_relation_id) VALUES (801, 21, 6, 2)`,
	} {
		if _, err := conn.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&user).Post("/setup", url.Values{"game_id": {"801"}, "name": {"Reed Company"}}).AssertOK()
	var id, charID int64
	if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_positions WHERE account_id = ?`, acct.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	show := fmt.Sprintf("/setup/%d", id)
	client.ActingAs(&user).Post(show+"/entities", url.Values{"kind": {"character"}, "first_name": {"Edric"}}).AssertRedirect(show)
	if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_characters WHERE setup_position_id = ?`, id).Scan(&charID); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("%s/characters/%d", show, charID)
	form := characterForm("Edric", "Vane", "3")
	form.Set("class_level", "4")
	form.Set("age_phase_id", "4")
	client.ActingAs(&user).Patch(path, form).AssertRedirect(show)
	for _, skill := range []string{"31", "21"} {
		client.ActingAs(&user).Post(path+"/choices", url.Values{"kind": {"skill"}, "choice_id": {skill}, "level": {"4"}, "granted_by_class_level": {"1"}}).AssertRedirect(show)
	}
	client.ActingAs(&user).Patch(path, form).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": id, "setup_points_used": 59.0})
	form.Set("character_class_id", "7")
	client.ActingAs(&user).Patch(path, form).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": id, "setup_points_used": 443.0})
	client.AssertDatabaseMissing("setup_character_x_skills", db.Values{"setup_character_id": charID, "granted_by_class_level": true})
	client.ActingAs(&user).Post(show+"/submission", nil).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": id, "submitted": false})

	// A stale grant must also fail when the full price fits the budget.
	if _, err := conn.ExecContext(ctx, `UPDATE setup_character_x_skills SET level=1, granted_by_class_level=1 WHERE setup_character_id=?`, charID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Post(show+"/submission", nil).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": id, "submitted": false, "setup_points_used": 83.0})
	if _, err := conn.ExecContext(ctx, `UPDATE setup_positions SET submitted=1 WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := setup.DownloadPosition(ctx, conn, id, time.Now()); err == nil || !strings.Contains(err.Error(), "failed validation") {
		t.Fatalf("stale grant import: %v", err)
	}
}

// SC-P2-11: class.myrCharacter.php::saveSkills adds literacy with the first
// skill that needs it. SC-P2-12: removing a character also removes its choices.
func TestSetupInterruptedEditsPreserveDraft(t *testing.T) {
	for _, failure := range []struct{ name, trigger string }{
		{"literacy", `BEFORE INSERT ON setup_character_x_skills WHEN NEW.skill_id = 21`},
		{"character", `BEFORE DELETE ON setup_characters`},
		{"draft", `BEFORE DELETE ON setup_positions`},
		{"recalculation", `BEFORE UPDATE OF setup_points_used ON setup_positions`},
	} {
		t.Run(failure.name, func(t *testing.T) {
			client := tests.New(t)
			ctx := client.Context()
			conn := db.From(ctx)
			user := client.Create(factories.User)
			acct := models.Account{UserID: &user.ID, LoginName: "builder"}
			if err := model.Create(ctx, &acct); err != nil {
				t.Fatal(err)
			}
			if err := model.Create(ctx, &models.Game{ID: 801, ScenarioID: 1, AcceptNewPositions: true, SetupPoints: 100}); err != nil {
				t.Fatal(err)
			}
			seedSetupCatalog(t, client, 801)
			client.ActingAs(&user).Post("/setup", url.Values{"game_id": {"801"}, "name": {"Reed Company"}}).AssertOK()
			var id, charID int64
			if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_positions WHERE account_id = ?`, acct.ID).Scan(&id); err != nil {
				t.Fatal(err)
			}
			show := fmt.Sprintf("/setup/%d", id)
			client.ActingAs(&user).Post(show+"/entities", url.Values{"kind": {"character"}, "first_name": {"Edric"}}).AssertRedirect(show)
			if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_characters WHERE setup_position_id = ?`, id).Scan(&charID); err != nil {
				t.Fatal(err)
			}
			path := fmt.Sprintf("%s/characters/%d", show, charID)
			client.ActingAs(&user).Patch(path, characterForm("Edric", "Vane", "3")).AssertRedirect(show)
			alchemy := url.Values{"kind": {"skill"}, "choice_id": {"30"}, "level": {"1"}}
			remove := fmt.Sprintf("%s/entities/character/%d", show, charID)
			destination := show
			if failure.name == "draft" {
				remove = show
				destination = "/setup"
			}
			if failure.name != "literacy" {
				client.ActingAs(&user).Post(path+"/choices", alchemy).AssertRedirect(show)
			}
			if _, err := conn.ExecContext(ctx, `CREATE TRIGGER interrupt `+failure.trigger+` BEGIN SELECT RAISE(ABORT, 'interrupted'); END`); err != nil {
				t.Fatal(err)
			}
			if failure.name == "literacy" {
				client.ActingAs(&user).Post(path+"/choices", alchemy).AssertServerError()
				client.AssertDatabaseCount("setup_character_x_skills", 0)
				client.AssertDatabaseHas("setup_positions", db.Values{"id": id, "setup_points_used": 16.0})
			} else {
				client.ActingAs(&user).Delete(remove).AssertServerError()
			}
			if _, err := conn.ExecContext(ctx, `DROP TRIGGER interrupt`); err != nil {
				t.Fatal(err)
			}
			if failure.name == "literacy" {
				client.ActingAs(&user).Post(path+"/choices", alchemy).AssertRedirect(show)
			}
			client.AssertDatabaseHas("setup_positions", db.Values{"id": id, "setup_points_used": 28.0})
			client.AssertDatabaseHas("setup_characters", db.Values{"id": charID, "setup_cost": 28.0})
			client.AssertDatabaseCount("setup_character_x_skills", 2)
			client.ActingAs(&user).Delete(remove).AssertRedirect(destination)
			client.AssertDatabaseCount("setup_character_x_skills", 0)
			client.AssertDatabaseCount("setup_characters", 0)
			if failure.name == "draft" {
				client.AssertDatabaseCount("setup_positions", 0)
			} else {
				client.AssertDatabaseHas("setup_positions", db.Values{"id": id, "setup_points_used": 0.0})
			}
		})
	}
}

func TestPlayerCanBuildValidateAndSubmitSetupPosition(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	acct := models.Account{UserID: &user.ID, LoginName: "builder1"}
	if err := model.Create(ctx, &acct); err != nil {
		t.Fatal(err)
	}

	other := client.Create(factories.User)
	otherAcct := models.Account{UserID: &other.ID, LoginName: "otherbuilder"}
	if err := model.Create(ctx, &otherAcct); err != nil {
		t.Fatal(err)
	}

	game := models.Game{ID: 801, ScenarioID: 1, AcceptNewPositions: true, SetupPoints: 100}
	if err := model.Create(ctx, &game); err != nil {
		t.Fatal(err)
	}
	seedSetupCatalog(t, client, 801)

	client.ActingAs(&user).
		Get("/setup").
		AssertOK().
		AssertInertia("Setup/Index")

	client.ActingAs(&user).
		Post("/setup", url.Values{
			"game_id": {"801"},
			"name":    {"Silver Company"},
		}).
		AssertOK().
		AssertInertia("Setup/Show")

	var setupID int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT id FROM setup_positions WHERE account_id = ? ORDER BY id DESC LIMIT 1`, acct.ID).Scan(&setupID); err != nil {
		t.Fatal(err)
	}
	show := fmt.Sprintf("/setup/%d", setupID)

	// Cross-player access is forbidden.
	client.ActingAs(&other).
		Get(show).
		AssertStatus(http.StatusForbidden)

	// Cannot submit before adding a main character.
	client.ActingAs(&user).
		Post(show+"/submission", url.Values{}).
		AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": false})

	// A new character starts with the race's standard attributes.
	client.ActingAs(&user).
		Post(show+"/entities", url.Values{"kind": {"character"}, "is_main": {"1"}, "first_name": {"Aldric"}}).
		AssertRedirect(show)
	var charID int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT id FROM setup_characters WHERE setup_position_id = ?`, setupID).Scan(&charID); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("setup_characters", db.Values{"id": charID, "race_id": int64(1), "charisma": 3.0, "morality": 3.0})

	character := fmt.Sprintf("%s/characters/%d", show, charID)
	invalid := characterForm("Aldric", "Vane", "4")
	invalid.Set("class_level", "0.5")
	client.ActingAs(&user).Patch(character, invalid).AssertInvalid("class_level")

	// SC-P2-13: class.myrCharacter.php fixes main loyalty. Level 5 costs
	// 100 and charisma 5 costs 20, even if the player requests loyalty 1.
	over := characterForm("Aldric", "Vane", "5")
	over.Set("class_level", "5")
	over.Set("loyalty", "1")
	client.ActingAs(&user).Patch(character, over).AssertRedirect(show)
	client.AssertDatabaseHas("setup_characters", db.Values{"id": charID, "loyalty": 3, "setup_cost": 120})
	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE setup_characters SET loyalty=1 WHERE id=?`, charID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get(show).AssertProp("draft.setup_points_used", 120).AssertProp("has_errors", true)
	client.ActingAs(&user).Post(show+"/submission", nil).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": false})

	client.ActingAs(&user).Patch(character, characterForm("Aldric", "Vane", "4")).AssertRedirect(show)

	choices := character + "/choices"
	post := func(values url.Values) {
		t.Helper()
		client.ActingAs(&user).Post(choices, values).AssertRedirect(show)
	}
	// Alchemy needs literacy, which comes along at level 1.
	post(url.Values{"kind": {"skill"}, "choice_id": {"30"}, "level": {"2"}})
	client.AssertDatabaseHas("setup_character_x_skills", db.Values{"setup_character_id": charID, "skill_id": int64(21), "level": 1.0})
	// Lazy replaces its opposite, ambitious.
	post(url.Values{"kind": {"trait"}, "choice_id": {"1"}})
	post(url.Values{"kind": {"trait"}, "choice_id": {"2"}})
	client.AssertDatabaseMissing("setup_character_x_traits", db.Values{"setup_character_id": charID, "character_trait_id": int64(1)})
	// The people's own language is native and never stored.
	post(url.Values{"kind": {"language"}, "choice_id": {"7"}})
	post(url.Values{"kind": {"language"}, "choice_id": {"8"}, "fluent": {"1"}})
	client.AssertDatabaseMissing("setup_character_x_languages", db.Values{"setup_character_id": charID, "language_id": int64(7)})
	post(url.Values{"kind": {"spell_symbol"}, "choice_id": {"9"}})
	// Shillings cannot be divided.
	post(url.Values{"kind": {"item"}, "choice_id": {"1"}, "amount": {"400.4"}})
	client.AssertDatabaseHas("setup_character_x_items", db.Values{"setup_character_id": charID, "item_id": int64(1), "amount": 400.0})

	// Class level 2: 16; charisma +1: 5; fluent Hwordal: 6; unrelated alchemy
	// 2: 48 with literacy 1 free; Ignis: 1.5; lazy: -5; 400 shillings: 2.
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "setup_points_used": 73.5})

	// Literacy stays while alchemy needs it.
	var literacyID int64
	if err := db.From(ctx).QueryRowContext(ctx,
		`SELECT id FROM setup_character_x_skills WHERE setup_character_id = ? AND skill_id = 21`, charID).Scan(&literacyID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Delete(fmt.Sprintf("%s/skill/%d", choices, literacyID)).AssertRedirect(show)
	client.AssertDatabaseHas("setup_character_x_skills", db.Values{"id": literacyID})

	// SC-P2-11: an interrupted saveSkills in an older draft left alchemy alone.
	if _, err := db.From(ctx).ExecContext(ctx, `DELETE FROM setup_character_x_skills WHERE id = ?`, literacyID); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Post(show+"/submission", nil).AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": false})
	client.ActingAs(&user).Get(show).AssertProp("has_errors", true)
	post(url.Values{"kind": {"skill"}, "choice_id": {"21"}, "level": {"1"}})

	client.ActingAs(&user).
		Post(show+"/submission", url.Values{}).
		AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": true})
	client.ActingAs(&user).Post("/setup", url.Values{"game_id": {"801"}, "name": {"Second"}}).AssertInvalid("game_id")

	// ../mysticora/web/setup/class.myrPosition.php::unsubmit reserves withdrawal for admins.
	client.ActingAs(&user).Delete(show + "/submission").AssertForbidden()
	client.ActingAs(&other).Delete(show + "/submission").AssertForbidden()
	client.ActingAs(&user).Get(show).AssertProp("is_admin", false).AssertProp("draft.submitted", true)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": true})

	admin := client.Create(factories.User)
	if err := model.Create(ctx, &models.Account{UserID: &admin.ID, LoginName: "setupgm", IsAdmin: true}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get(show).AssertProp("is_admin", true).AssertProp("draft.submitted", true)
	client.ActingAs(&admin).Delete(show + "/submission").AssertRedirect(show)
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": false, "setup_points_used": 73.5})
	client.ActingAs(&user).Get(show).AssertProp("draft.submitted", false)
}

func TestPlayersStartPositionsOnlyInGamesAcceptingThem(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	player := client.Create(factories.User)
	if err := model.Create(ctx, &models.Account{UserID: &player.ID, LoginName: "newcomer"}); err != nil {
		t.Fatal(err)
	}
	admin := client.Create(factories.User)
	if err := model.Create(ctx, &models.Account{UserID: &admin.ID, LoginName: "setupgm", IsAdmin: true}); err != nil {
		t.Fatal(err)
	}
	for _, g := range []models.Game{
		{ID: 1, ScenarioID: 1},
		{ID: 10, ScenarioID: 1, AcceptNewPositions: true},
	} {
		if err := model.Create(ctx, &g); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&player).
		Get("/setup").
		AssertPropCount("games", 1).
		AssertProp("games.0.id", 10)
	client.ActingAs(&admin).
		Get("/setup").
		AssertPropCount("games", 2)

	client.ActingAs(&player).
		Post("/setup", url.Values{"game_id": {"1"}, "name": {"Closed Company"}}).
		AssertInvalid("game_id")
	client.AssertDatabaseMissing("setup_positions", db.Values{"name": "Closed Company"})

	client.ActingAs(&admin).
		Post("/setup", url.Values{"game_id": {"1"}, "name": {"GM Company"}}).
		AssertOK()
	client.AssertDatabaseHas("setup_positions", db.Values{"game_id": 1, "name": "GM Company"})
}

// Game 10's dl_max_positions_per_player is 1. class.myrGame.php:593 counts
// drafts as well as submitted positions and exempts administrators (#122).
func TestSetupReservesOnePositionPerPlayerAndGame(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	for _, id := range []int64{10, 11} {
		if err := model.Create(ctx, &models.Game{ID: id, ScenarioID: 1, AcceptNewPositions: true}); err != nil {
			t.Fatal(err)
		}
	}
	player := client.Create(factories.User)
	admin := client.Create(factories.User)
	if err := model.Create(ctx, &models.Account{UserID: &player.ID, LoginName: "willow"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Account{UserID: &admin.ID, LoginName: "warden", IsAdmin: true}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&player).Post("/setup", url.Values{"game_id": {"10"}, "name": {"Reed"}}).AssertOK()
	client.ActingAs(&player).Post("/setup", url.Values{"game_id": {"10"}, "name": {"Second"}}).AssertInvalid("game_id")
	client.AssertDatabaseMissing("setup_positions", db.Values{"name": "Second"})
	client.ActingAs(&player).Get("/setup").AssertPropCount("games", 1).AssertProp("games.0.id", 11).AssertProp("positions.0.name", "Reed")
	client.ActingAs(&player).Post("/setup", url.Values{"game_id": {"11"}, "name": {"Willow"}}).AssertOK()
	for _, name := range []string{"North", "South"} {
		client.ActingAs(&admin).Post("/setup", url.Values{"game_id": {"10"}, "name": {name}}).AssertOK()
		client.AssertDatabaseHas("setup_positions", db.Values{"name": name})
	}
}

// SC-P2-08 and SC-P2-09: a position has one main character
// (tkey_stp_play_position.fi_main_character), and class.myrCharacter.php
// offers deletion only for the other characters.
func TestSetupKeepsOneMainCharacter(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	conn := db.From(ctx)
	user := client.Create(factories.User)
	acct := models.Account{UserID: &user.ID, LoginName: "builder"}
	if err := model.Create(ctx, &acct); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Game{ID: 801, ScenarioID: 1, AcceptNewPositions: true, SetupPoints: 100}); err != nil {
		t.Fatal(err)
	}
	seedSetupCatalog(t, client, 801)
	client.ActingAs(&user).Post("/setup", url.Values{"game_id": {"801"}, "name": {"Reed Company"}}).AssertOK()
	var id int64
	if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_positions WHERE account_id = ?`, acct.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	show := fmt.Sprintf("/setup/%d", id)
	for _, name := range []string{"Edric", "Bram"} {
		client.ActingAs(&user).Post(show+"/entities", url.Values{"kind": {"character"}, "first_name": {name}, "is_main": {"1"}}).AssertRedirect(show)
	}
	client.AssertDatabaseHas("setup_characters", db.Values{"first_name": "Edric", "is_main": true})
	client.AssertDatabaseHas("setup_characters", db.Values{"first_name": "Bram", "is_main": false})

	ids := map[string]int64{}
	for _, name := range []string{"Edric", "Bram"} {
		var cid int64
		if err := conn.QueryRowContext(ctx, `SELECT id FROM setup_characters WHERE first_name = ?`, name).Scan(&cid); err != nil {
			t.Fatal(err)
		}
		ids[name] = cid
	}
	client.ActingAs(&user).Delete(fmt.Sprintf("%s/entities/character/%d", show, ids["Edric"])).AssertRedirect(show)
	client.AssertDatabaseHas("setup_characters", db.Values{"id": ids["Edric"], "is_main": true})
	client.ActingAs(&user).Delete(fmt.Sprintf("%s/entities/character/%d", show, ids["Bram"])).AssertRedirect(show)
	client.ActingAs(&user).Delete(fmt.Sprintf("%s/entities/character/%d", show, ids["Edric"])).AssertRedirect(show)
	client.AssertDatabaseCount("setup_characters", 0)
}

// SC-P2-10: the legacy Setup System checked positions in German too
// (tfix_setup_text 223–262), so the checklist carries both languages.
func TestSetupChecklistSpeaksGerman(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	if err := model.Create(ctx, &models.Account{UserID: &user.ID, LoginName: "builder"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Game{ID: 801, ScenarioID: 1, AcceptNewPositions: true, SetupPoints: 100}); err != nil {
		t.Fatal(err)
	}
	seedSetupCatalog(t, client, 801)
	client.ActingAs(&user).Post("/setup", url.Values{"game_id": {"801"}, "name": {"Reed Company"}}).AssertOK().
		AssertProp("checks.0.message", "Position must have a main character.").
		AssertProp("checks.0.message_german", "Die Position braucht einen Hauptcharakter.").
		AssertProp("checks.1.message", "100.0 setup points remain unspent.").
		AssertProp("checks.1.message_german", "100,0 Aufstellungspunkte sind noch frei.")
	client.ActingAs(&user).Post("/setup/1/entities", url.Values{"kind": {"character"}, "first_name": {"Edric"}}).AssertRedirect("/setup/1")
	client.ActingAs(&user).Get("/setup/1").
		AssertProp("checks.0.message", "Edric: Character age phase is required.").
		AssertProp("checks.0.message_german", "Edric: Der Charakter braucht ein Alter.")
}
