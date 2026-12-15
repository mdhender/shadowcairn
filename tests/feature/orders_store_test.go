package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/game/calendar"
	"app/game/orders"
	"app/models"
	"app/tests"
)

func TestCompileAndStorePersistsScheduledOrdersAndReport(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	scen := &models.Scenario{ID: 1, Name: "Nolya Maeg"}
	if err := model.Create(ctx, scen); err != nil {
		t.Fatal(err)
	}
	gameModel := &models.Game{
		ID:                  10,
		ScenarioID:          1,
		CurrentModuleDate:   171,
		ScenarioDateStart:   1,
		MoveCycle:           5,
		MoveLineCost:        0.06,
		SyntaxErrorLineSize: 0.1,
		MinimumMoveCost:     3.0,
	}
	if err := model.Create(ctx, gameModel); err != nil {
		t.Fatal(err)
	}
	pw := "geheim"
	acctModel := &models.Account{
		ID:             5,
		LoginName:      "carian",
		HeaderPassword: &pw,
		Balance:        20.0,
		CreditLimit:    0.0,
	}
	if err := model.Create(ctx, acctModel); err != nil {
		t.Fatal(err)
	}
	posName := "Sir Carian"
	posModel := &models.Position{
		ID:                  5,
		GameID:              10,
		AccountID:           &acctModel.ID,
		Name:                &posName,
		AlternativeLanguage: true,
		DefaultRetries:      2,
	}
	if err := model.Create(ctx, posModel); err != nil {
		t.Fatal(err)
	}

	cat, err := orders.NewCatalog(orders.Definitions{
		Orders: []orders.Order{
			{Code: "BMYS", CodeDE: "BMYS", Name: "begin_Mys", NameDE: "beginne_Mys", Kind: orders.CompilerControl, Routine: "Get_Compiling_Player"},
			{Code: "EMYS", CodeDE: "EMYS", Name: "end_Mys", NameDE: "beende_Mys", Kind: orders.CompilerControl},
			{Code: "IF", CodeDE: "WENN", Name: "if", NameDE: "wenn", Kind: orders.CompilerControl, Routine: "If"},
			{Code: "THEN", CodeDE: "DANN", Name: "then", NameDE: "dann", Kind: orders.CompilerControl, Routine: "Then"},
			{Code: "REST", CodeDE: "RUHE", Name: "rest", NameDE: "ruhe", Kind: orders.CharacterAction, Routine: "myr_REST", LineCost: 1, HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true},
			{Code: "MOV", CodeDE: "BEW", Name: "move", NameDE: "bewege", Kind: orders.CharacterAction, Routine: "myr_MOVe", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		},
		ObjectTypes: []orders.ObjectType{{ID: 6, Letters: "c", LettersDE: "c"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cal := calendar.Calendar{
		Months: []calendar.Month{
			{Name: "Frost moon", NameDE: "Frostmond", Days: 30},
			{Name: "Snow moon", NameDE: "Schneemond", Days: 30},
			{Name: "Ice moon", NameDE: "Eismond", Days: 30},
			{Name: "Seed moon", NameDE: "Saatmond", Days: 30},
			{Name: "Flower moon", NameDE: "Blütenmond", Days: 30},
			{Name: "Tree moon", NameDE: "Baummond", Days: 30},
		},
		StartDay:  1,
		StartYear: 501,
	}
	comp := &orders.Compiler{Catalog: cat, Calendar: cal}

	rawMove := `beginne_Mys(10,5,"carian",5,"geheim")
ruhe(,,,"c#93012",1)
bewege(,,"c#93012",2,7)
beende_Mys()
`
	gameInfo := orders.GameInfo{
		ID:                  10,
		CurrentModuleDate:   171,
		ScenarioDateStart:   1,
		MoveCycle:           5,
		MoveLineCost:        0.06,
		SyntaxErrorLineSize: 0.1,
		MinimumMoveCost:     3.0,
	}
	posInfo := orders.PositionInfo{
		ID:                  5,
		GameID:              10,
		AccountID:           5,
		AlternativeLanguage: true,
		DefaultRetries:      2,
	}
	acctInfo := orders.AccountInfo{
		ID:             5,
		LoginName:      "carian",
		HeaderPassword: "geheim",
		Balance:        20.0,
		CreditLimit:    0.0,
	}

	out, err := orders.CompileAndStore(ctx, db.From(ctx), comp, rawMove, orders.VerifyLegacyHeader, gameInfo, posInfo, acctInfo, acctInfo, time.Now())
	if err != nil {
		t.Fatalf("CompileAndStore: %v", err)
	}
	if out.Status != "compiled" || !out.Billed || out.BilledAmount != 3.0 || out.NewBalance != 17.0 {
		t.Fatalf("outcome = %+v", out)
	}
	if len(out.Compiled.Orders) != 2 {
		t.Fatalf("compiled orders = %d, want 2", len(out.Compiled.Orders))
	}

	// Verify scheduled_orders rows.
	sched, err := model.Query[models.ScheduledOrder]().WhereEq("game_id", 10).WhereEq("position_id", 5).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(sched) != 2 {
		t.Fatalf("scheduled_orders rows = %d, want 2", len(sched))
	}
	if *sched[0].OrderID != "REST" || *sched[0].OrderLine != `REST(Null, Null, Null, "c#93012", 1)` || *sched[0].ModuleDay != 171 || *sched[0].RetriesLeft != 2 {
		t.Errorf("sched[0] = %+v", sched[0])
	}
	if *sched[1].OrderID != "MOV" || *sched[1].OrderLine != `MOV(Null, Null, "c#93012", 2, 7)` {
		t.Errorf("sched[1] = %+v", sched[1])
	}

	// Verify compilation report persisted in reports.
	rpts, err := model.Query[models.Report]().WhereEq("game_id", 10).WhereEq("player_position_id", 5).Get(ctx)
	if err != nil || len(rpts) != 1 {
		t.Fatalf("reports = %+v, err=%v", rpts, err)
	}
	if *rpts[0].ReportTypeID != orders.ReportTypeOrderCompilation {
		t.Errorf("report_type_id = %d, want %d", *rpts[0].ReportTypeID, orders.ReportTypeOrderCompilation)
	}
	if !strings.Contains(*rpts[0].Text, "Results of Orders Compiled") || !strings.Contains(*rpts[0].TextGerman, "Resultate der Befehlskompilierung") {
		t.Errorf("unexpected report texts: en=%q de=%q", *rpts[0].Text, *rpts[0].TextGerman)
	}

	// Verify move_submissions persisted.
	subs, err := model.Query[models.MoveSubmission]().WhereEq("game_id", 10).WhereEq("position_id", 5).Get(ctx)
	if err != nil || len(subs) != 1 || subs[0].Status != "compiled" || subs[0].BilledAmount != 3.0 {
		t.Fatalf("move_submissions = %+v, err=%v", subs, err)
	}

	// Verify position counters updated.
	posAfter, err := model.Query[models.Position]().WhereEq("game_id", 10).WhereEq("id", 5).First(ctx)
	if err != nil || posAfter.MovesSentIn != 1 || posAfter.LastMoveGameDate != 171 {
		t.Fatalf("position after compile = %+v, err=%v", posAfter, err)
	}
}
