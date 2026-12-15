package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/game/calendar"
	"app/game/orders"
	"app/models"
	"app/tests"
)

func TestOrdersAccountingHeaderBillingAndPostponement(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	cal := calendar.Calendar{
		Months: []calendar.Month{
			{Name: "Frost moon", NameDE: "Frostmond", Days: 30},
			{Name: "Snow moon", NameDE: "Schneemond", Days: 30},
		},
		StartDay:  1,
		StartYear: 501,
	}

	game := orders.GameInfo{
		ID:                  10,
		CurrentModuleDate:   20,
		ScenarioDateStart:   1,
		MoveCycle:           5,
		FreeBeginningMoves:  2,
		MoveLineCost:        0.06,
		SyntaxErrorLineSize: 0.1,
		MinimumMoveCost:     3.0,
	}
	owner := orders.AccountInfo{
		ID:             5,
		LoginName:      "carian",
		FirstName:      "Kai",
		LastName:       "Rosenthal",
		HeaderPassword: "secret",
		Balance:        10.0,
		CreditLimit:    -5.0,
		HolidayStart:   "2026-12-10",
		HolidayEnd:     "2026-12-20",
	}
	sub := orders.AccountInfo{
		ID:             9,
		LoginName:      "friend",
		FirstName:      "Anna",
		LastName:       "Muster",
		HeaderPassword: "subpw",
		Balance:        1.0,
		CreditLimit:    0.0,
	}
	pos := orders.PositionInfo{
		ID:                         5,
		GameID:                     10,
		AccountID:                  5,
		HolidaySubstituteAccountID: 9,
		MovesSentIn:                3,
		LastMoveGameDate:           10,
	}
	now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

	// Valid legacy header.
	h := orders.Header{Game: 10, Position: 5, Name: "Kai Rosenthal", Account: 5, Password: "SECRET"}
	res := orders.VerifyHeader(h, orders.VerifyLegacyHeader, game, pos, owner, owner, cal, now)
	if !res.Allowed || res.CompileLater || res.BilledAccountID != 5 {
		t.Fatalf("valid legacy header = %+v", res)
	}

	// Wrong legacy password rejected.
	badPw := h
	badPw.Password = "wrong"
	if r := orders.VerifyHeader(badPw, orders.VerifyLegacyHeader, game, pos, owner, owner, cal, now); r.Allowed {
		t.Fatalf("expected wrong password to be rejected: %+v", r)
	}

	// Wrong legacy name rejected.
	badName := h
	badName.Name = "Someone Else"
	if r := orders.VerifyHeader(badName, orders.VerifyLegacyHeader, game, pos, owner, owner, cal, now); r.Allowed {
		t.Fatalf("expected wrong name to be rejected: %+v", r)
	}

	// Web-authenticated mode bypasses plaintext header password & name.
	webHdr := orders.Header{Game: 10, Position: 5, Account: 5}
	if r := orders.VerifyHeader(webHdr, orders.VerifyWebAuthenticated, game, pos, owner, owner, cal, now); !r.Allowed || r.CompileLater {
		t.Fatalf("web-authenticated header = %+v", r)
	}

	// Holiday substitute allowed inside holiday window and bills owner account.
	subHdr := orders.Header{Game: 10, Position: 5, Name: "friend", Account: 9, Password: "subpw"}
	subRes := orders.VerifyHeader(subHdr, orders.VerifyLegacyHeader, game, pos, sub, owner, cal, now)
	if !subRes.Allowed || !subRes.HolidaySubstitute || subRes.BilledAccountID != owner.ID {
		t.Fatalf("active holiday substitute = %+v", subRes)
	}

	// Holiday substitute rejected outside holiday window.
	outside := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	if r := orders.VerifyHeader(subHdr, orders.VerifyLegacyHeader, game, pos, sub, owner, cal, outside); r.Allowed {
		t.Fatalf("expected inactive holiday substitute to be rejected: %+v", r)
	}

	// Postponed compilation via CompileOn date.
	laterHdr := h
	laterHdr.CompileOn = "25-Frost moon-501"
	laterRes := orders.VerifyHeader(laterHdr, orders.VerifyLegacyHeader, game, pos, owner, owner, cal, now)
	if !laterRes.Allowed || !laterRes.CompileLater || laterRes.PostponeUntilDay != 25 {
		t.Fatalf("postponed CompileOn = %+v", laterRes)
	}

	// Postponed compilation via low balance (when move is not free).
	brokeOwner := owner
	brokeOwner.Balance = -6.0
	lowRes := orders.VerifyHeader(h, orders.VerifyLegacyHeader, game, pos, brokeOwner, brokeOwner, cal, now)
	if !lowRes.Allowed || !lowRes.CompileLater || !lowRes.LowBalance || lowRes.PostponeUntilDay != 21 {
		t.Fatalf("low balance postponement = %+v", lowRes)
	}

	// Free vs. billed moves persisted against migrated SQLite tables.
	acctModel := &models.Account{ID: 5, LoginName: "carian", Balance: 10.0, CreditLimit: -5.0}
	if err := model.Create(ctx, acctModel); err != nil {
		t.Fatalf("create account: %v", err)
	}
	sqlDB := db.From(ctx)

	// Free beginning move (MovesSentIn=1 < FreeBeginningMoves=2) does not charge.
	freePos := pos
	freePos.MovesSentIn = 1
	billed, bal, err := orders.BillPosition(ctx, sqlDB, orders.TxMoveCost, game, owner, freePos, orders.MoveBillAmount(game, 10), "Move #2")
	if err != nil || billed || bal != 10.0 {
		t.Fatalf("free beginning move: billed=%v bal=%v err=%v", billed, bal, err)
	}

	// Paid move (MovesSentIn=3 >= FreeBeginningMoves=2) charges max(60*0.06=3.60, 3.00) = 3.60.
	cost := orders.MoveBillAmount(game, 60)
	if cost != 3.60 {
		t.Fatalf("MoveBillAmount(60) = %v, want 3.60", cost)
	}
	billed, bal, err = orders.BillPosition(ctx, sqlDB, orders.TxMoveCost, game, owner, pos, cost, "Move #4")
	if err != nil || !billed || bal != 6.40 {
		t.Fatalf("billed move: billed=%v bal=%v err=%v", billed, bal, err)
	}

	txs, err := model.Query[models.AccountTransaction]().WhereEq("account_id", 5).Get(ctx)
	if err != nil || len(txs) != 1 || txs[0].Amount != -3.60 || txs[0].NewBalance != 6.40 {
		t.Fatalf("account_transactions = %+v, err=%v", txs, err)
	}
	reloaded, err := model.Find[models.Account](ctx, 5)
	if err != nil || reloaded.Balance != 6.40 {
		t.Fatalf("reloaded account balance = %v, err=%v", reloaded.Balance, err)
	}
}
