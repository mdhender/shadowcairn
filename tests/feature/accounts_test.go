package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/game/orders"
	"app/models"
	"app/tests"
)

func TestGuestsCanRegisterAnAccount(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").
		AssertOK().
		AssertInertia("Auth/Register")

	client.Post("/register", url.Values{
		"name":              {"Arwen Evenstar"},
		"login_name":        {"arwen"},
		"email":             {"arwen@example.com"},
		"first_name":        {"Arwen"},
		"last_name":         {"Evenstar"},
		"setup_language_id": {"2"},
		"password":          {"secret12345"},
	}).AssertRedirect("/account")

	client.AssertDatabaseHas("users", db.Values{
		"email": "arwen@example.com",
		"name":  "Arwen Evenstar",
	})
	client.AssertDatabaseHas("accounts", db.Values{
		"login_name":        "arwen",
		"setup_language_id": int64(2),
	})
}

func TestPlayerCanViewAccountAndUpdateHolidaySubstitute(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	client.Get("/account").AssertRedirect("/login")

	user := client.Create(factories.User)
	acct := models.Account{
		UserID:      &user.ID,
		LoginName:   "player1",
		Balance:     12.50,
		CreditLimit: -5.00,
	}
	if err := model.Create(ctx, &acct); err != nil {
		t.Fatal(err)
	}
	subAcct := models.Account{
		LoginName: "substitute1",
	}
	if err := model.Create(ctx, &subAcct); err != nil {
		t.Fatal(err)
	}

	game := models.Game{ID: 701, ScenarioID: 1, SimulationCycle: 1, ReportCycle: 1, MoveCycle: 1}
	if err := model.Create(ctx, &game); err != nil {
		t.Fatal(err)
	}
	posName := "Carian's Company"
	pos := models.Position{
		ID:        5,
		GameID:    game.ID,
		AccountID: &acct.ID,
		Name:      &posName,
	}
	if err := model.Create(ctx, &pos); err != nil {
		t.Fatal(err)
	}

	if _, err := orders.ChangeAccount(ctx, db.From(ctx), acct.ID, orders.TxPayment, 10.00, "Initial deposit", game.ID, pos.ID); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Get("/account").
		AssertOK().
		AssertInertia("Account/Show")

	client.ActingAs(&user).
		Patch("/account", url.Values{
			"first_name":                    {"Carian"},
			"last_name":                     {"Oakbridge"},
			"setup_language_id":             {"1"},
			"allow_holiday_substitute":      {"1"},
			"holiday_start":                 {"2026-07-01"},
			"holiday_end":                   {"2026-07-15"},
			"position_id":                   {fmt.Sprintf("%d", pos.ID)},
			"position_game_id":              {fmt.Sprintf("%d", game.ID)},
			"holiday_substitute_account_id": {fmt.Sprintf("%d", subAcct.ID)},
		}).
		AssertRedirect("/account")

	updated, err := model.Find[models.Account](ctx, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.AllowHolidaySubstitute {
		t.Fatalf("expected allow_holiday_substitute = true")
	}
	if updated.HolidayStart == nil || *updated.HolidayStart != "2026-07-01" {
		t.Fatalf("expected holiday_start 2026-07-01, got %v", updated.HolidayStart)
	}

	updatedPos, err := model.Query[models.Position]().
		WhereEq("game_id", game.ID).
		WhereEq("id", pos.ID).
		First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if updatedPos.HolidaySubstituteAccountID == nil || *updatedPos.HolidaySubstituteAccountID != subAcct.ID {
		t.Fatalf("expected holiday_substitute_account_id = %d, got %v", subAcct.ID, updatedPos.HolidaySubstituteAccountID)
	}

	reportText, err := orders.AccountReportText(
		ctx,
		db.From(ctx),
		orders.AccountInfo{ID: updated.ID, Balance: updated.Balance, CreditLimit: updated.CreditLimit},
		orders.PositionInfo{ID: pos.ID, GameID: game.ID},
		false,
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reportText, "Initial deposit") || !strings.Contains(reportText, "22.50") {
		t.Fatalf("unexpected account report text: %s", reportText)
	}
	// Calling again after markReported=true should report no unreported transactions.
	reportText2, err := orders.AccountReportText(
		ctx,
		db.From(ctx),
		orders.AccountInfo{ID: updated.ID, Balance: updated.Balance, CreditLimit: updated.CreditLimit},
		orders.PositionInfo{ID: pos.ID, GameID: game.ID},
		true,
		false,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reportText2, "keine Umsätze") {
		t.Fatalf("expected German empty transactions text, got: %s", reportText2)
	}
}

func TestAdminCanRecordBillingLedgerEntries(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	playerUser := client.Create(factories.User)
	playerAcct := models.Account{
		UserID:      &playerUser.ID,
		LoginName:   "regular",
		Balance:     5.00,
		CreditLimit: 0,
	}
	if err := model.Create(ctx, &playerAcct); err != nil {
		t.Fatal(err)
	}

	adminUser := client.Create(factories.User)
	adminAcct := models.Account{
		UserID:    &adminUser.ID,
		LoginName: "gm_admin",
		IsAdmin:   true,
	}
	if err := model.Create(ctx, &adminAcct); err != nil {
		t.Fatal(err)
	}

	endpoint := fmt.Sprintf("/accounts/%d/transactions", playerAcct.ID)

	// Regular players cannot post ledger adjustments.
	client.ActingAs(&playerUser).
		Post(endpoint, url.Values{
			"transaction_type": {"1"},
			"amount":           {"25.00"},
			"remark":           {"Unauthorized self credit"},
		}).
		AssertStatus(http.StatusForbidden)

	// Admins can credit payments and debit GM charges.
	client.ActingAs(&adminUser).
		Post(endpoint, url.Values{
			"transaction_type": {"1"},
			"amount":           {"25.00"},
			"remark":           {"Bank transfer"},
		}).
		AssertRedirect("/account")

	client.ActingAs(&adminUser).
		Post(endpoint, url.Values{
			"transaction_type": {"4"},
			"amount":           {"3.50"},
			"remark":           {"Manual GM correction"},
		}).
		AssertRedirect("/account")

	updated, err := model.Find[models.Account](ctx, playerAcct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Balance != 26.50 {
		t.Fatalf("expected balance 26.50, got %.2f", updated.Balance)
	}

	client.AssertDatabaseHas("account_transactions", db.Values{
		"account_id":       playerAcct.ID,
		"transaction_type": int64(orders.TxPayment),
		"amount":           25.00,
		"remark":           "Bank transfer",
	})
	client.AssertDatabaseHas("account_transactions", db.Values{
		"account_id":       playerAcct.ID,
		"transaction_type": int64(orders.TxGamemasterAction),
		"amount":           -3.50,
		"remark":           "Manual GM correction",
	})
}
