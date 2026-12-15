package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/workflows"
)

func TestGMDashboardRequiresAdminAuthorization(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/gm").AssertRedirect("/login")

	player := client.Create(factories.User)
	playerAcct := models.Account{UserID: &player.ID, LoginName: "nonadmin", IsAdmin: false}
	if err := model.Create(ctx, &playerAcct); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&player).Get("/gm").AssertStatus(http.StatusForbidden)
	client.ActingAs(&player).Post("/gm/tasks", url.Values{
		"game_id":   {"10"},
		"task_text": {"Unauthorized task"},
	}).AssertStatus(http.StatusForbidden)
	client.ActingAs(&player).Post("/gm/games/10/simulate", url.Values{}).AssertStatus(http.StatusForbidden)
}

func TestAdminCanManageGMTasksAndTriggerSimulation(t *testing.T) {
	client := tests.New(t)
	seedMinimalSimWorld(t, client)
	ctx := client.Context()

	admin := client.Create(factories.User)
	adminAcct := models.Account{UserID: &admin.ID, LoginName: "gamemaster", IsAdmin: true}
	if err := model.Create(ctx, &adminAcct); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).
		Get("/gm").
		AssertOK().
		AssertInertia("GM/Dashboard")

	// Create a GM task.
	client.ActingAs(&admin).
		Post("/gm/tasks", url.Values{
			"game_id":   {"10"},
			"task_text": {"Adjudicate dragon truce"},
		}).
		AssertRedirect("/gm")

	client.AssertDatabaseHas("gamemaster_tasks", db.Values{
		"game_id":        int64(10),
		"task_text":      "Adjudicate dragon truce",
		"task_completed": false,
	})

	// Complete the GM task.
	client.ActingAs(&admin).
		Patch("/gm/games/10/tasks/1", url.Values{
			"minutes_spent": {"12"},
		}).
		AssertRedirect("/gm")

	client.AssertDatabaseHas("gamemaster_tasks", db.Values{
		"game_id":        int64(10),
		"id":             int64(1),
		"task_completed": true,
		"minutes_spent":  12.0,
	})

	// Trigger a synchronous simulation tick from the GM tools.
	client.ActingAs(&admin).
		Post("/gm/games/10/simulate", url.Values{
			"sync":         {"1"},
			"skip_backup":  {"1"},
			"skip_reports": {"1"},
			"seed":         {"99"},
		}).
		AssertRedirect("/gm")

	game, err := model.Find[models.Game](ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if game.CurrentModuleDate != 11 {
		t.Fatalf("expected CurrentModuleDate = 11 after GM sync tick, got %d", game.CurrentModuleDate)
	}

	// Trigger an asynchronous workflow tick (workflows.SimulateDay).
	wf := workflowtest.New(client)
	client.ActingAs(&admin).
		Post("/gm/games/10/simulate", url.Values{
			"skip_backup":  {"1"},
			"skip_reports": {"1"},
		}).
		AssertRedirect("/gm")

	wf.AssertStarted(func(w workflows.SimulateDay) bool {
		return w.GameID == 10 && w.SkipBackup && w.SkipReports
	})
}
