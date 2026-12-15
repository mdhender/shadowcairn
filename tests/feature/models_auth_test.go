package feature_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPositionAuthorizationAndCoreModelsCRUD(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	owner, err := factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Alice"
		u.Email = "alice@example.com"
	})
	if err != nil {
		t.Fatal(err)
	}
	other, err := factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Bob"
		u.Email = "bob@example.com"
	})
	if err != nil {
		t.Fatal(err)
	}
	adminUser, err := factories.User.Create(ctx, func(u *models.User) {
		u.Name = "GM"
		u.Email = "gm@example.com"
	})
	if err != nil {
		t.Fatal(err)
	}

	scen := &models.Scenario{ID: 1, Name: "Nolya Maeg"}
	if err := model.Create(ctx, scen); err != nil {
		t.Fatalf("create scenario: %v", err)
	}
	game := &models.Game{ID: 10, ScenarioID: scen.ID}
	if err := model.Create(ctx, game); err != nil {
		t.Fatalf("create game: %v", err)
	}

	acct := &models.Account{ID: 42, UserID: &owner.ID, LoginName: "alice"}
	if err := model.Create(ctx, acct); err != nil {
		t.Fatalf("create account: %v", err)
	}
	adminAcct := &models.Account{ID: 99, UserID: &adminUser.ID, LoginName: "gm", IsAdmin: true}
	if err := model.Create(ctx, adminAcct); err != nil {
		t.Fatalf("create admin account: %v", err)
	}

	posName := "House of Alice"
	pos := &models.Position{ID: 5, GameID: 10, AccountID: &acct.ID, Name: &posName}
	if err := model.Create(ctx, pos); err != nil {
		t.Fatalf("create position: %v", err)
	}

	// Owner can view and submit orders for their own position.
	ownerCtx := auth.WithUser(ctx, &owner)
	if ok, err := auth.Can(ownerCtx, models.ViewPosition(pos)); err != nil || !ok {
		t.Errorf("owner ViewPosition = (%v, %v), want (true, nil)", ok, err)
	}
	if ok, err := auth.Can(ownerCtx, models.SubmitPositionOrders(pos)); err != nil || !ok {
		t.Errorf("owner SubmitPositionOrders = (%v, %v), want (true, nil)", ok, err)
	}

	// Another user is denied.
	otherCtx := auth.WithUser(ctx, &other)
	if ok, err := auth.Can(otherCtx, models.ViewPosition(pos)); err != nil || ok {
		t.Errorf("other ViewPosition = (%v, %v), want (false, nil)", ok, err)
	}
	if ok, err := auth.Can(otherCtx, models.SubmitPositionOrders(pos)); err != nil || ok {
		t.Errorf("other SubmitPositionOrders = (%v, %v), want (false, nil)", ok, err)
	}

	// Admin user is allowed.
	adminCtx := auth.WithUser(ctx, &adminUser)
	if ok, err := auth.Can(adminCtx, models.ViewPosition(pos)); err != nil || !ok {
		t.Errorf("admin ViewPosition = (%v, %v), want (true, nil)", ok, err)
	}

	// Guest (nil user in context) is denied.
	guestCtx := auth.WithUser(ctx, (*models.User)(nil))
	if ok, err := auth.Can(guestCtx, models.ViewPosition(pos)); err != nil || ok {
		t.Errorf("guest ViewPosition = (%v, %v), want (false, nil)", ok, err)
	}

	// Core world/runtime models CRUD against migrated tables.
	charName := "Jurg"
	ch := &models.Character{GameID: 10, ID: 93011, FirstName: &charName, OrderingGamePosition: &pos.ID}
	if err := model.Create(ctx, ch); err != nil {
		t.Fatalf("create character: %v", err)
	}
	gotChar, err := model.Query[models.Character]().WhereEq("game_id", 10).WhereEq("id", 93011).First(ctx)
	if err != nil {
		t.Fatalf("query character: %v", err)
	}
	if gotChar.FirstName == nil || *gotChar.FirstName != "Jurg" {
		t.Errorf("character name = %v, want Jurg", gotChar.FirstName)
	}

	repText := "Report text"
	rep := &models.Report{ID: 1001, GameID: 10, PlayerPositionID: &pos.ID, Text: &repText}
	if err := model.Create(ctx, rep); err != nil {
		t.Fatalf("create report: %v", err)
	}
	orderCode := "MOV"
	orderLine := `MOV("c#93011", 1, 2)`
	ord := &models.ScheduledOrder{ID: 500, GameID: 10, PositionID: &pos.ID, OrderID: &orderCode, OrderLine: &orderLine}
	if err := model.Create(ctx, ord); err != nil {
		t.Fatalf("create scheduled order: %v", err)
	}
	ordersFound, err := model.Query[models.ScheduledOrder]().WhereEq("game_id", 10).WhereEq("position_id", pos.ID).Get(ctx)
	if err != nil {
		t.Fatalf("query scheduled orders: %v", err)
	}
	if len(ordersFound) != 1 || *ordersFound[0].OrderID != "MOV" {
		t.Errorf("scheduled orders = %+v, want 1 MOV order", ordersFound)
	}
}
