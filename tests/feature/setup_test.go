package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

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

	// Cross-player access is forbidden.
	client.ActingAs(&other).
		Get(fmt.Sprintf("/setup/%d", setupID)).
		AssertStatus(http.StatusForbidden)

	// Cannot submit before adding a main character.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/setup/%d/submission", setupID), url.Values{}).
		AssertRedirect(fmt.Sprintf("/setup/%d", setupID))
	client.AssertDatabaseHas("setup_positions", db.Values{"id": setupID, "submitted": false})

	// Add main character, group, soldier unit, and building.
	client.ActingAs(&user).
		Post(fmt.Sprintf("/setup/%d/entities", setupID), url.Values{
			"kind":        {"character"},
			"is_main":     {"1"},
			"first_name":  {"Aldric"},
			"family_name": {"Vane"},
			"class_level": {"2"},
		}).
		AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	client.ActingAs(&user).
		Post(fmt.Sprintf("/setup/%d/entities", setupID), url.Values{
			"kind": {"group"},
			"name": {"Silver Guard"},
		}).
		AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	var groupID int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT id FROM setup_groups WHERE setup_position_id = ? LIMIT 1`, setupID).Scan(&groupID); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Post(fmt.Sprintf("/setup/%d/entities", setupID), url.Values{
			"kind":           {"soldier_unit"},
			"setup_group_id": {fmt.Sprintf("%d", groupID)},
			"amount":         {"10"},
		}).
		AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	client.ActingAs(&user).
		Post(fmt.Sprintf("/setup/%d/entities", setupID), url.Values{
			"kind":             {"building"},
			"name":             {"Silver Hall"},
			"building_type_id": {"2"},
			"setup_cost":       {"15"},
		}).
		AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	// Now submit should succeed!
	client.ActingAs(&user).
		Post(fmt.Sprintf("/setup/%d/submission", setupID), url.Values{}).
		AssertRedirect(fmt.Sprintf("/setup/%d", setupID))

	client.AssertDatabaseHas("setup_positions", db.Values{
		"id":        setupID,
		"submitted": true,
	})
}
