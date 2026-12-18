package feature_test

import (
	"archive/zip"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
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
		AssertInertia("News/Index").
		AssertProp("auth.user", nil).
		AssertProp("locale", "en")

	client.Get("/faq").
		AssertRedirect("/docs/")

	client.Get("/feed.xml").
		AssertOK().
		AssertSee(`<rss version="2.0">`).
		AssertSee("Game 10 Relaunch").
		AssertSee("Game #10 — Day 172 simulated")
}

func TestHomePageShowsActiveGamesAndLatestNews(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	for _, stmt := range []string{
		`INSERT INTO months (id, month_name, month_name_german, number_of_days) VALUES
			(1, 'Frost moon', 'Frostmond', 30), (2, 'Ice moon', 'Eismond', 30)`,
		`INSERT INTO scenarios (id, name, name_german, starting_year, starting_day, days_per_year, year_name, year_name_german)
			VALUES (1, 'Nolya Maeg', 'Nolya Maeg', 501, 1, 60, 'A.R.', 'n.E.')`,
		`INSERT INTO games (id, scenario_id, current_module_date, test_mode) VALUES (10, 1, 46, 1), (11, 1, 0, 0)`,
		`INSERT INTO game_move_logs (game_id, game_date, moves_sent_out) VALUES (10, 45, 14), (99, 3, 2)`,
	} {
		if _, err := db.From(ctx).ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	for _, title := range []string{"Oldest", "Middle", "Newest"} {
		if err := model.Create(ctx, &models.NewsPost{Title: title, Body: title + " body"}); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/").
		AssertOK().
		AssertInertia("Home").
		AssertDontSee("Laravel Go").
		AssertPropCount("active_games", 1).
		AssertProp("active_games.0.id", 10).
		AssertProp("active_games.0.name", "Nolya Maeg").
		AssertProp("active_games.0.trial", true).
		AssertProp("active_games.0.date.en", "16th of Ice moon 501 A.R.").
		AssertProp("active_games.0.date.de", "16. Eismond 501 n.E.").
		AssertPropCount("news", 2).
		AssertProp("news.0.title", "Newest").
		AssertProp("news.1.title", "Middle").
		AssertPropCount("move_news", 2).
		AssertProp("move_news.0.game_id", 99).
		AssertProp("move_news.0.date.en", "").
		AssertProp("move_news.1.date.en", "15th of Ice moon 501 A.R.")
}

func TestSharedAuthPropsAndLocaleSwitching(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	// Guest sees null auth.user and defaults to English.
	client.Get("/news").
		AssertOK().
		AssertProp("auth.user", nil).
		AssertProp("locale", "en")

	// Switching locale via PUT /locale redirects back and persists in the session.
	client.From("/news").Put("/locale", url.Values{"locale": {"de"}}).
		AssertRedirect("/news")
	client.Get("/news").
		AssertOK().
		AssertProp("locale", "de")

	// Invalid locale values fail validation without altering the session locale.
	client.From("/news").Put("/locale", url.Values{"locale": {"fr"}}).
		AssertInvalid("locale")
	client.Get("/news").
		AssertOK().
		AssertProp("locale", "de")

	// Switching back to English works.
	client.From("/news").Put("/locale", url.Values{"locale": {"en"}}).
		AssertRedirect("/news")
	client.Get("/news").
		AssertOK().
		AssertProp("locale", "en")

	// Player with German setup language defaults to "de" on a fresh session, with is_admin=false.
	germanClient := tests.New(t)
	germanCtx := germanClient.Context()
	player := germanClient.Create(factories.User)
	playerAcct := models.Account{UserID: &player.ID, LoginName: "spieler_de", SetupLanguageID: 2}
	if err := model.Create(germanCtx, &playerAcct); err != nil {
		t.Fatal(err)
	}
	germanClient.ActingAs(&player).
		Get("/news").
		AssertOK().
		AssertProp("auth.user.id", player.ID).
		AssertProp("auth.user.name", player.Name).
		AssertProp("auth.user.is_admin", false).
		AssertProp("locale", "de")

	// Server messages follow the same locale.
	germanClient.ActingAs(&player).
		Post("/bugs", url.Values{"title": {"Fähre"}, "description": {"Zu teuer."}, "severity": {"low"}}).
		AssertRedirect("/bugs").
		AssertSessionHas("inertia.flash_data.toast", `"Fehlerbericht eingereicht."`)

	// Admin user receives auth.user.is_admin=true.
	admin := client.Create(factories.User)
	adminAcct := models.Account{UserID: &admin.ID, LoginName: "site_gm", IsAdmin: true}
	if err := model.Create(ctx, &adminAcct); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).
		Get("/gm").
		AssertOK().
		AssertInertia("GM/Dashboard").
		AssertProp("auth.user.is_admin", true)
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

const websiteDumpFixture = `-- phpMyAdmin SQL Dump
CREATE TABLE ` + "`tdta_news`" + ` (
  ` + "`id_news`" + ` int(11) NOT NULL AUTO_INCREMENT,
  PRIMARY KEY (` + "`id_news`" + `)
) ENGINE=MyISAM;

INSERT INTO ` + "`tdta_news`" + ` VALUES (3, '2002-02-02 00:00:00', 'The <a href="https://www.cjgames.com/setup/" target="_top">setup system</a> is now online.', 'Das <a href="https://www.cjgames.com/setup/" target="_top">Anmeldesystem</a> ist nun in Betrieb.');
INSERT INTO ` + "`tdta_news`" + ` VALUES (24, '2004-10-20 00:00:00', 'We are now simulating a turn almost daily!', 'Ab sofort wird fast täglich ein Spieltag simuliert!');
INSERT INTO ` + "`tdta_news`" + ` VALUES (23, '2004-04-05 00:00:00', 'Here an <a href="x">idea</a> on what we''ll change', 'Hier eine <a href="x">Idee</a>');
INSERT INTO ` + "`tdta_news`" + ` VALUES (15, '2003-04-03 00:00:00', 'Phase 2 begins on April 27th. <br><a href="https://www.cjgames.com/setup/">Join Now!</a>', '\r\nPhase 2 beginnt am 27. April <br><a href="x">Jetzt Einsteigen!</a>');
INSERT INTO ` + "`tdta_news`" + ` VALUES (34, '2012-04-13 01:20:00', '(advertising space)', 'Jetzt Midgard-Abenteuer hier.');

INSERT INTO ` + "`tdta_move_news`" + ` VALUES (17, '2008-01-28 02:10:03', 'Perditia (trial game)', 'Perditia (Probespiel)', 10, 224, '14-Lion moon-501', '14-Löwenmond-501', 0);
INSERT INTO ` + "`tdta_move_news`" + ` VALUES (18, '2008-02-06 00:19:28', 'Perditia (trial game)', 'Perditia (Probespiel)', 10, 225, '15-Lion moon-501', '15-Löwenmond-501', 19);
INSERT INTO ` + "`tdta_guestbook`" + ` VALUES (1, 'channing', 'someone@example.com', '', 'Welcome!', '', '2002-02-19 14:25:12');
`

func TestWebsiteSeederImportsLegacyNewsAndMoveNews(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	zipPath := filepath.Join(t.TempDir(), "myr_website.sql.zip")
	out, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(out)
	w, err := zw.Create("myr_website.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(websiteDumpFixture)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	out.Close()

	// The simulation has already logged day 225 again in the restarted game.
	if _, err := db.From(ctx).ExecContext(ctx, `INSERT INTO game_move_logs (game_id, game_date, moves_sent_out) VALUES (10, 225, 7)`); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := seeders.SeedWebsiteFrom(ctx, zipPath); err != nil {
			t.Fatalf("SeedWebsiteFrom: %v", err)
		}
	}

	client.AssertDatabaseCount("news_posts", 4)
	client.AssertDatabaseMissing("news_posts", db.Values{"body": "(advertising space)"})
	client.AssertDatabaseCount("game_move_logs", 2)
	client.AssertDatabaseHas("game_move_logs", db.Values{"game_id": 10, "game_date": 225, "moves_sent_out": 7})
	client.AssertDatabaseHas("game_move_logs", db.Values{"game_id": 10, "game_date": 224, "moves_sent_out": 0, "created_at": "2008-01-28 02:10:03"})

	client.Get("/news").
		AssertOK().
		AssertPropCount("posts", 4).
		AssertProp("posts.0.body", "We are now simulating a turn almost daily!").
		AssertProp("posts.0.body_german", "Ab sofort wird fast täglich ein Spieltag simuliert!").
		AssertProp("posts.1.body", "Here an idea on what we'll change").
		AssertProp("posts.2.body", "Phase 2 begins on April 27th.\nJoin Now!").
		AssertProp("posts.2.body_german", "Phase 2 beginnt am 27. April\nJetzt Einsteigen!").
		AssertProp("posts.3.body", "The setup system is now online.").
		AssertProp("posts.3.body_german", "Das Anmeldesystem ist nun in Betrieb.").
		AssertProp("posts.3.title", "").
		AssertPropCount("move_news", 2).
		AssertProp("move_news.1.game_date", 224)

	var newestID int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT MAX(id) FROM news_posts`).Scan(&newestID); err != nil {
		t.Fatal(err)
	}
	client.Get("/feed.xml").
		AssertOK().
		AssertSee(fmt.Sprintf("<title>Mysticora news #%d</title>", newestID))
}
