package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func seedReportFixture(t *testing.T, client *laraveltest.Client) (owner, other, admin models.User, pos models.Position) {
	t.Helper()
	ctx := client.Context()

	var err error
	owner, err = factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Carian Player"
		u.Email = "carian@example.com"
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err = factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Other Player"
		u.Email = "other@example.com"
	})
	if err != nil {
		t.Fatal(err)
	}
	admin, err = factories.User.Create(ctx, func(u *models.User) {
		u.Name = "GM"
		u.Email = "gm@example.com"
	})
	if err != nil {
		t.Fatal(err)
	}

	// Minimal reference rows needed by calendar + object resolver + report generator.
	raw := db.From(ctx)
	for _, stmt := range []string{
		`INSERT INTO months (id, month_name, month_name_german, number_of_days) VALUES (1, 'Frost moon', 'Frostmond', 30)`,
		`INSERT INTO seasons (id, season_name, season_name_german) VALUES (1, 'early spring', 'Frühlingsanfang')`,
		`INSERT INTO game_object_tables (id, game_object_id, table_name) VALUES (1, 6, 'tkey_character'), (2, 12, 'tkey_group')`,
		`INSERT INTO game_objects (id, main_table_id, game_object_name, game_object_name_german, game_object_name_plural, game_object_name_plural_german, input_letters, input_letters_german, simple_input_format) VALUES
			(6, 1, 'character', 'Charakter', 'characters', 'Charaktere', 'c', 'c', 1),
			(12, 2, 'group', 'Gruppe', 'groups', 'Gruppen', 'g', 'g', 1)`,
		`INSERT INTO maps (game_id, id, map_name, map_name_german) VALUES (10, 1, 'Perditia', 'Perditia')`,
	} {
		if _, err := raw.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("seed %s: %v", stmt[:30], err)
		}
	}

	eraEN, eraDE := "A.R.", "n.E."
	scen := &models.Scenario{
		ID:             1,
		Name:           "Nolya Maeg",
		StartingDay:    1,
		StartingYear:   501,
		DaysPerYear:    30,
		YearName:       &eraEN,
		YearNameGerman: &eraDE,
	}
	if err := model.Create(ctx, scen); err != nil {
		t.Fatal(err)
	}
	game := &models.Game{ID: 10, ScenarioID: scen.ID, CurrentModuleDate: 15}
	if err := model.Create(ctx, game); err != nil {
		t.Fatal(err)
	}

	acctEmail := "carian-pos@example.com"
	acct := &models.Account{ID: 16, UserID: &owner.ID, LoginName: "carian", Email: &acctEmail}
	if err := model.Create(ctx, acct); err != nil {
		t.Fatal(err)
	}
	adminAcct := &models.Account{ID: 1, UserID: &admin.ID, LoginName: "gm", IsAdmin: true}
	if err := model.Create(ctx, adminAcct); err != nil {
		t.Fatal(err)
	}

	posName := "Sir Carian and Friends"
	posNameDE := "Sir Carian und Freunde"
	mainChar := int64(93012)
	pos = models.Position{
		ID:                 5,
		GameID:             10,
		AccountID:          &acct.ID,
		Name:               &posName,
		NameGerman:         &posNameDE,
		MainCharacterID:    &mainChar,
		ShowCharacterData:  true,
		ShowGroupData:      true,
		ShowBuildingData:   true,
		ShowHabitationData: true,
		ShowEstateData:     true,
	}
	if err := model.Create(ctx, &pos); err != nil {
		t.Fatal(err)
	}

	first, family, pres := "Carian", "of Oakbridge", "Sir Carian of Oakbridge"
	mapID, x, y := int64(1), int64(22), int64(16)
	ch := &models.Character{
		GameID:               10,
		ID:                   93012,
		FirstName:            &first,
		FamilyName:           &family,
		NamePresented:        &pres,
		NamePresentedGerman:  &pres,
		BodyMapID:            &mapID,
		BodyXCoordID:         &x,
		BodyYCoordID:         &y,
		OrderingGamePosition: &pos.ID,
	}
	if err := model.Create(ctx, ch); err != nil {
		t.Fatal(err)
	}

	return owner, other, admin, pos
}

func TestReportPagesAuthorizationAndDelivery(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	owner, other, admin, _ := seedReportFixture(t, client)

	// 1. Unauthenticated guests are redirected to /login.
	client.Get("/reports").AssertRedirect("/login")
	client.Get("/games/10/positions/5/report").AssertRedirect("/login")

	// 2. Owner can view their positions index and render both EN and DE reports.
	client.ActingAs(&owner).
		Get("/reports").
		AssertStatus(http.StatusOK).
		AssertInertia("Reports/Index")

	client.ActingAs(&owner).
		Get("/games/10/positions/5/report?lang=en").
		AssertStatus(http.StatusOK).
		AssertInertia("Reports/Show")

	client.ActingAs(&owner).
		Get("/games/10/positions/5/report?lang=de").
		AssertStatus(http.StatusOK).
		AssertInertia("Reports/Show")

	// 3. Another authenticated user is forbidden from viewing or emailing the position.
	client.ActingAs(&other).
		Get("/games/10/positions/5/report").
		AssertStatus(http.StatusForbidden)

	client.ActingAs(&other).
		Post("/games/10/positions/5/report/deliveries", nil).
		AssertStatus(http.StatusForbidden)

	emails.AssertNothingSent()

	// 4. Admin can view another player's position report.
	client.ActingAs(&admin).
		Get("/games/10/positions/5/report").
		AssertStatus(http.StatusOK).
		AssertInertia("Reports/Show")

	// 5. Owner can queue a turn report email delivery; verified via mailtest.
	client.ActingAs(&owner).
		Post("/games/10/positions/5/report/deliveries?lang=de", nil).
		AssertRedirect("/games/10/positions/5/report")

	emails.AssertQueued(func(m mails.PositionReport, email mail.QueuedEmail) bool {
		return m.Report != nil &&
			m.Report.GameID == 10 &&
			m.Report.PositionID == 5 &&
			email.HasTo("carian-pos@example.com") &&
			strings.Contains(email.Subject, "Mysticora Auswertung") &&
			strings.Contains(email.Text, "Sir Carian of Oakbridge")
	})
}

func TestReportPageShowsCharacterFields(t *testing.T) {
	client := tests.New(t)
	owner, _, _, _ := seedReportFixture(t, client)

	// Gwynna's raw values in Runde039.mdb; the report rounds them as the legacy report did.
	if _, err := db.From(client.Context()).ExecContext(client.Context(), `
		UPDATE characters SET class_level = 2.209072, loyalty = 2.9466667, beauty = 2.9466667,
			current_health = 0.8973, current_freshness = 0.9738,
			divine_grace = 1, prestige = 37, power = 31, authority = 4, wealth = 949
		WHERE game_id = 10 AND id = 93012`); err != nil {
		t.Fatal(err)
	}

	for _, lang := range []string{"en", "de"} {
		client.ActingAs(&owner).
			Get("/games/10/positions/5/report?lang="+lang).
			AssertInertia("Reports/Show").
			AssertProp("report.characters.0.class_level", 2.2).
			AssertProp("report.characters.0.attributes.loyalty", 2.95).
			AssertProp("report.characters.0.attributes.beauty", 2.9466667).
			AssertProp("report.characters.0.health", 0.8973).
			AssertProp("report.characters.0.freshness", 0.9738).
			AssertProp("report.characters.0.divine_grace", 1).
			AssertProp("report.characters.0.prestige", 37).
			AssertProp("report.characters.0.power", 31).
			AssertProp("report.characters.0.authority", 4).
			AssertProp("report.characters.0.wealth", 949)
	}
}
