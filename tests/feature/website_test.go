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

func TestPublicNewsRSSAndFAQPagesRender(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	post := models.NewsPost{
		Title:       "Game 10 Relaunch",
		TitleGerman: "Spiel 10 Neustart",
		Body:        "The realms of Perditia are open for new positions.",
		Category:    "news",
	}
	if err := model.Create(ctx, &post); err != nil {
		t.Fatal(err)
	}
	if _, err := db.From(ctx).ExecContext(ctx, `INSERT INTO game_move_logs (game_id, game_date, moves_sent_out) VALUES (10, 172, 14)`); err != nil {
		t.Fatal(err)
	}

	client.Get("/news").
		AssertOK().
		AssertInertia("News/Index")

	client.Get("/faq").
		AssertOK().
		AssertInertia("Faq/Index")

	client.Get("/feed.xml").
		AssertOK().
		AssertSee(`<rss version="2.0">`).
		AssertSee("Game 10 Relaunch").
		AssertSee("Game #10 — Day 172 simulated")
}

func TestAuthenticatedBugTrackerWorkflow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/bugs").AssertRedirect("/login")

	reporter := client.Create(factories.User)
	other := client.Create(factories.User)
	admin := client.Create(factories.User)
	adminAcct := models.Account{UserID: &admin.ID, LoginName: "bug_admin", IsAdmin: true}
	if err := model.Create(ctx, &adminAcct); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&reporter).
		Get("/bugs").
		AssertOK().
		AssertInertia("Bugs/Index")

	client.ActingAs(&reporter).
		Post("/bugs", url.Values{
			"title":       {"MOVT river crossing cost"},
			"description": {"Ferry crossing deducted too much time."},
			"severity":    {"high"},
		}).
		AssertRedirect("/bugs")

	client.AssertDatabaseHas("bug_reports", db.Values{
		"user_id":  reporter.ID,
		"title":    "MOVT river crossing cost",
		"severity": "high",
		"status":   "open",
	})

	var bugID int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT id FROM bug_reports WHERE user_id = ? LIMIT 1`, reporter.ID).Scan(&bugID); err != nil {
		t.Fatal(err)
	}

	// Another non-admin user cannot update someone else's bug report.
	client.ActingAs(&other).
		Patch(fmt.Sprintf("/bugs/%d", bugID), url.Values{
			"status": {"closed"},
		}).
		AssertStatus(http.StatusForbidden)

	// Admin can resolve the bug report.
	client.ActingAs(&admin).
		Patch(fmt.Sprintf("/bugs/%d", bugID), url.Values{
			"status":           {"resolved"},
			"resolution_notes": {"Fixed river cost formula in game/sim/movement.go."},
		}).
		AssertRedirect("/bugs")

	client.AssertDatabaseHas("bug_reports", db.Values{
		"id":               bugID,
		"status":           "resolved",
		"resolution_notes": "Fixed river cost formula in game/sim/movement.go.",
	})
}
