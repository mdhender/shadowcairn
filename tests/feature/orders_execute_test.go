package feature_test

import (
	"context"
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

func TestOrderExecutionConditionsRetriesRepeatsAndUnported(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	raw := db.From(ctx)

	// Seed minimal reference + world rows for expression evaluation.
	for _, stmt := range []string{
		`INSERT INTO orders (id, order_code_german_id, order_name, order_name_german, order_type_id, basic_routine, line_cost, date_parameter, retry_parameter, repeat_parameter, executor_parameter, execution_priority) VALUES
			('BMYS', 'BMYS', 'begin_Mys', 'beginne_Mys', 1, 'Get_Compiling_Player', 0, 0, 0, 0, 0, 0),
			('EMYS', 'EMYS', 'end_Mys', 'beende_Mys', 1, '', 0, 0, 0, 0, 0, 0),
			('IF', 'WENN', 'if', 'wenn', 1, 'If', 0, 0, 0, 0, 0, 0),
			('THEN', 'DANN', 'then', 'dann', 1, 'Then', 0, 0, 0, 0, 0, 0),
			('AND', 'UND', 'and', 'und', 1, 'And', 0, 0, 0, 0, 0, 0),
			('ORSU', 'BEER', 'order_successful', 'Befehl_erfolgreich', 3, 'myr_ORder_SUccessful', 0, 0, 0, 0, 0, 0),
			('HASI', 'HATG', 'has_item', 'hat_Gegenstand', 3, 'myr_HAS_Item', 1, 0, 0, 0, 1, 0),
			('HAST', 'HATZ', 'has_time_left', 'hat_Zeit', 3, 'myr_HaS_Time_left', 1, 0, 0, 0, 1, 0),
			('INHA', 'INST', 'inside_habitation', 'in_Stadt', 3, 'myr_INside_HAbitation', 1, 0, 0, 0, 1, 0),
			('REST', 'RUHE', 'rest', 'ruhe', 4, 'myr_REST', 1, 1, 1, 1, 1, 1),
			('MOV', 'BEW', 'move', 'bewege', 4, 'myr_MOVe', 1, 1, 1, 0, 1, 2),
			('BUY', 'KAUF', 'buy', 'kaufe', 4, 'myr_BUY', 1, 1, 1, 1, 1, 3),
			('ODDJ', 'ARBT', 'odd_jobs', 'Gelegenheitsarbeiten', 4, 'myr_ODD_Jobs', 1, 1, 1, 1, 1, 4)`,
		`INSERT INTO game_objects (id, game_object_name, game_object_name_german, input_letters, input_letters_german, simple_input_format) VALUES
			(6, 'character', 'Charakter', 'c', 'c', 1),
			(13, 'habitation', 'Stadt', 'h', 's', 1),
			(15, 'item', 'Gegenstand', 'i', 'g', 1)`,
		`INSERT INTO months (id, month_name, month_name_german, number_of_days) VALUES (1, 'Frost moon', 'Frostmond', 30)`,
		`INSERT INTO characters (game_id, id, first_name, ordering_game_position, habitation_id, time_left) VALUES (10, 93012, 'Carian', 5, 50, 0.2)`,
	} {
		if _, err := raw.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	scen := &models.Scenario{ID: 1, Name: "Nolya Maeg", StartingDay: 1, StartingYear: 501, DaysPerYear: 30}
	if err := model.Create(ctx, scen); err != nil {
		t.Fatal(err)
	}
	gameModel := &models.Game{ID: 10, ScenarioID: 1, CurrentModuleDate: 15, TestMode: true}
	if err := model.Create(ctx, gameModel); err != nil {
		t.Fatal(err)
	}
	acctModel := &models.Account{ID: 5, LoginName: "carian"}
	if err := model.Create(ctx, acctModel); err != nil {
		t.Fatal(err)
	}
	posModel := &models.Position{ID: 5, GameID: 10, AccountID: &acctModel.ID}
	if err := model.Create(ctx, posModel); err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	months, err := calendar.LoadMonths(ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	comp := &orders.Compiler{
		Catalog:  cat,
		Calendar: calendar.Calendar{Months: months, StartDay: 1, StartYear: 501},
	}

	rawMove := `begin_Mys(10,5,"carian",5,"web")
tag1: rest(,2,1,"c#93012",1)
if order_successful("tag1") and has_item("c#93012", 124) = 0 then move(,,"c#93012",2,7)
if inside_habitation("c#93012", "h#50") then buy(,,,"c#93012",1,"i#124")
if has_time_left("c#93012") > 0.5 then odd_jobs(,,,"c#93012",1)
end_Mys()
`
	gameInfo := orders.GameInfo{ID: 10, CurrentModuleDate: 15, TestMode: true}
	posInfo := orders.PositionInfo{ID: 5, GameID: 10, AccountID: 5}
	acctInfo := orders.AccountInfo{ID: 5, LoginName: "carian"}

	out, err := orders.CompileAndStore(ctx, raw, comp, rawMove, orders.VerifyWebAuthenticated, gameInfo, posInfo, acctInfo, acctInfo, time.Now())
	if err != nil {
		t.Fatalf("CompileAndStore: %v", err)
	}
	if out.Compiled.SyntaxErrors != 0 || len(out.Compiled.Orders) != 4 {
		t.Fatalf("compiled orders=%d errors=%d\n%s", len(out.Compiled.Orders), out.Compiled.SyntaxErrors, out.Compiled.ReportText(false))
	}

	exec := orders.NewExecutor(cat, raw, 10, 15)

	// Pass 1: REST fails with UserErrNotEnoughTime -> retries decrements (2 -> 1), failures_no_time increments, MOV skipped.
	restCalls := 0
	movCalls := 0
	oddjCalls := 0
	exec.Register("REST", func(_ context.Context, _ *orders.ExecEnv, _ []orders.Value) orders.ActionResult {
		restCalls++
		if restCalls == 1 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime}
		}
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: 6, ExecutorID: 93012}
	})
	exec.Register("MOV", func(_ context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		movCalls++
		// Verify canonical args: MOV(Null, Null, "c#93012", 2, 7)
		if args[env.Order.FirstRuntimeParamIndex].String() != "c#93012" {
			t.Errorf("MOV executor arg = %q, want c#93012", args[env.Order.FirstRuntimeParamIndex].String())
		}
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: 6, ExecutorID: 93012}
	})
	exec.Register("ODDJ", func(_ context.Context, _ *orders.ExecEnv, _ []orders.Value) orders.ActionResult {
		oddjCalls++
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: 6, ExecutorID: 93012}
	})
	// Note: BUY is intentionally NOT registered to test unported-order reporting.

	sum1, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay pass 1: %v", err)
	}
	if restCalls != 1 || movCalls != 0 || oddjCalls != 0 {
		t.Fatalf("pass 1 calls: rest=%d mov=%d oddj=%d", restCalls, movCalls, oddjCalls)
	}
	if len(sum1.Unported) != 1 || sum1.Unported[0].Code != "BUY" || !strings.Contains(sum1.Unported[0].Message, "not yet available") {
		t.Fatalf("pass 1 unported = %+v, want BUY not yet available", sum1.Unported)
	}

	// Verify REST retries_left=1, failures_no_time=1 after not-enough-time error.
	var status, retries, failures int
	if err := raw.QueryRowContext(ctx, `SELECT order_execution_status_id, retries_left, failures_no_time FROM scheduled_orders WHERE game_id = 10 AND id = 1`).Scan(&status, &retries, &failures); err != nil {
		t.Fatal(err)
	}
	if status != orders.StatusUserError || retries != 1 || failures != 1 {
		t.Errorf("REST after pass 1: status=%d retries=%d failures=%d", status, retries, failures)
	}

	// Pass 2 (day 16): REST retries and succeeds -> MOV condition (ORSU(1) And HASI=0) now true and executes!
	// Set time_left = 1.0 so ODDJ condition (HAST > 0.5) also passes!
	if _, err := raw.ExecContext(ctx, `UPDATE characters SET time_left = 1.0 WHERE game_id = 10 AND id = 93012`); err != nil {
		t.Fatal(err)
	}
	exec.Day = 16
	sum2, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay pass 2: %v", err)
	}
	if restCalls != 2 || movCalls != 1 || oddjCalls != 1 {
		t.Fatalf("pass 2 calls: rest=%d mov=%d oddj=%d (summary=%+v)", restCalls, movCalls, oddjCalls, sum2)
	}

	// Verify REST repeats_left decremented from 1 to 0, and BUY was NOT retried (StatusSystemError).
	var repeats int
	if err := raw.QueryRowContext(ctx, `SELECT order_execution_status_id, repeats_left FROM scheduled_orders WHERE game_id = 10 AND id = 1`).Scan(&status, &repeats); err != nil {
		t.Fatal(err)
	}
	if status != orders.StatusSuccessful || repeats != 0 {
		t.Errorf("REST after pass 2: status=%d repeats=%d, want (7, 0)", status, repeats)
	}
	if len(sum2.Unported) != 0 {
		t.Errorf("pass 2 should not re-run system-error BUY, got unported=%+v", sum2.Unported)
	}
}
