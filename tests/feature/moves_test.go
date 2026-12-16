package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func seedMovesFixture(t *testing.T, client *laraveltest.Client) (owner, other models.User) {
	t.Helper()
	ctx := client.Context()

	pwHash, err := hash.Make(ctx, "secret123")
	if err != nil {
		t.Fatal(err)
	}
	owner, err = factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Carian Player"
		u.Email = "carian@example.com"
		u.Password = pwHash
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err = factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Other Player"
		u.Email = "other@example.com"
		u.Password = pwHash
	})
	if err != nil {
		t.Fatal(err)
	}

	raw := db.From(ctx)
	for _, stmt := range []string{
		`INSERT INTO months (id, month_name, month_name_german, number_of_days) VALUES (1, 'Frost moon', 'Frostmond', 30)`,
		`INSERT INTO game_objects (id, game_object_name, game_object_name_german, input_letters, input_letters_german, simple_input_format) VALUES (6, 'character', 'Charakter', 'c', 'c', 1)`,
		`INSERT INTO orders (id, order_code_german_id, order_name, order_name_german, order_type_id, basic_routine, line_cost, date_parameter, retry_parameter, repeat_parameter, executor_parameter) VALUES
			('BMYS', 'BMYS', 'begin_Mys', 'beginne_Mys', 1, 'Get_Compiling_Player', 0, 0, 0, 0, 0),
			('EMYS', 'EMYS', 'end_Mys', 'beende_Mys', 1, '', 0, 0, 0, 0, 0),
			('IF', 'WENN', 'if', 'wenn', 1, 'If', 0, 0, 0, 0, 0),
			('THEN', 'DANN', 'then', 'dann', 1, 'Then', 0, 0, 0, 0, 0),
			('REST', 'RUHE', 'rest', 'ruhe', 4, 'myr_REST', 1, 1, 1, 1, 1),
			('MOV', 'BEW', 'move', 'bewege', 4, 'myr_MOVe', 1, 1, 1, 0, 1)`,
		`INSERT INTO order_additional_parameters (id, order_additional_parameter_german, order_additional_parameter_type_id, default_value) VALUES
			('days', 'Tage', 2, '1'),
			('direction', 'Richtung', 1, '')`,
		`INSERT INTO order_x_order_parameters (game_id, order_code_id, order_additional_parameter_id, sequence, optional) VALUES
			(10, 'REST', 'days', 1, 1),
			(10, 'MOV', 'direction', 1, 0)`,
	} {
		if _, err := raw.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("seed %s: %v", stmt[:30], err)
		}
	}

	scen := &models.Scenario{ID: 1, Name: "Nolya Maeg", StartingDay: 1, StartingYear: 501, DaysPerYear: 30}
	if err := model.Create(ctx, scen); err != nil {
		t.Fatal(err)
	}
	game := &models.Game{ID: 10, ScenarioID: scen.ID, CurrentModuleDate: 15, MoveCycle: 0, FreeBeginningMoves: 5}
	if err := model.Create(ctx, game); err != nil {
		t.Fatal(err)
	}
	acct := &models.Account{ID: 5, UserID: &owner.ID, LoginName: "carian", Balance: 25.0}
	if err := model.Create(ctx, acct); err != nil {
		t.Fatal(err)
	}
	posName := "Sir Carian of Oakbridge und Freunde"
	pos := &models.Position{ID: 5, GameID: 10, AccountID: &acct.ID, Name: &posName, NameGerman: &posName, DefaultRetries: 1}
	if err := model.Create(ctx, pos); err != nil {
		t.Fatal(err)
	}
	return owner, other
}

func TestMoveSubmissionRefusedWhileSimulationRuns(t *testing.T) {
	client := tests.New(t)
	owner, _ := seedMovesFixture(t, client)
	ctx := client.Context()
	if _, err := db.From(ctx).ExecContext(ctx, `UPDATE games SET simulation_status_id = 3 WHERE id = 10`); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Post("/games/10/positions/5/moves", url.Values{
		"raw_move": {"rest(,,,\"c#93012\",1)"},
		"lang":     {"en"},
	}).AssertInvalid("raw_move")

	for _, table := range []string{"move_submissions", "scheduled_orders", "reports"} {
		var n int
		if err := db.From(ctx).QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Errorf("%s rows = %d, want 0", table, n)
		}
	}
}

func TestLoginLogoutAndMoveSubmissionEndToEnd(t *testing.T) {
	client := tests.New(t)
	owner, other := seedMovesFixture(t, client)

	// Guest visiting /moves is redirected to /login.
	client.Get("/moves").AssertRedirect("/login")

	// Login page renders Inertia Auth/Login.
	client.Get("/login").AssertStatus(http.StatusOK).AssertInertia("Auth/Login")

	// Wrong password fails with validation error on email.
	client.Post("/login", url.Values{
		"email":    {owner.Email},
		"password": {"wrongpassword"},
	}).AssertRedirect("/login")

	// Valid login succeeds and redirects to intended /moves page.
	client.Post("/login", url.Values{
		"email":    {owner.Email},
		"password": {"secret123"},
	}).AssertRedirect("/moves").AssertInertia("Moves/Index")

	// Authenticated owner can view /games/10/positions/5/moves.
	showResp := client.Get("/games/10/positions/5/moves?lang=en").
		AssertStatus(http.StatusOK).
		AssertInertia("Moves/Show")
	if !strings.Contains(showResp.Body, "Sir Carian of Oakbridge") || !strings.Contains(showResp.Body, "direction") {
		t.Errorf("expected position and parameter names in Moves/Show response")
	}

	// Submit a move in English (without explicit begin_Mys framing).
	client.Post("/games/10/positions/5/moves", url.Values{
		"raw_move": {"rest(,,,\"c#93012\",1)\nmove(,,\"c#93012\",2)"},
		"lang":     {"en"},
	}).AssertRedirect("/games/10/positions/5/moves?lang=en")

	// Advance game day past MoveCycle (5 days) and submit a move in German.
	if _, err := db.From(client.Context()).ExecContext(client.Context(), `UPDATE games SET current_module_date = 20 WHERE id = 10`); err != nil {
		t.Fatal(err)
	}
	client.Post("/games/10/positions/5/moves", url.Values{
		"raw_move": {"ruhe(,,,\"c#93012\",1)"},
		"lang":     {"de"},
	}).AssertRedirect("/games/10/positions/5/moves?lang=de")

	// Verify scheduled orders and compilation reports persisted.
	sched, err := model.Query[models.ScheduledOrder]().WhereEq("game_id", 10).WhereEq("position_id", 5).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(sched) != 3 {
		t.Fatalf("scheduled_orders count = %d, want 3", len(sched))
	}

	// Verify latest compilation report is shown on Moves/Show.
	afterShow := client.Get("/games/10/positions/5/moves?lang=de").AssertStatus(http.StatusOK)
	if !strings.Contains(afterShow.Body, "Resultate der Befehlskompilierung") {
		t.Errorf("expected German compilation report in Moves/Show response")
	}

	// Logout clears session.
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/moves").AssertRedirect("/login")

	// Other user cannot view or submit moves for position 5.
	client.ActingAs(&other).Get("/games/10/positions/5/moves").AssertStatus(http.StatusForbidden)
	client.ActingAs(&other).Post("/games/10/positions/5/moves", url.Values{
		"raw_move": {"rest(,,,\"c#93012\",1)"},
		"lang":     {"en"},
	}).AssertStatus(http.StatusForbidden)
}
