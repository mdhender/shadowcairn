package sim

import (
	"context"
	"strings"
	"testing"

	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

func TestEconomyTradingAndInventoryActions(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Find a habitation with a market_x_items entry that has stock and valid buy/sale prices.
	var habID, itemID int64
	if err := db.QueryRowContext(ctx, `
		SELECT market_id, item_id FROM market_x_items
		WHERE game_id = 10 AND market_id > 0 AND COALESCE(amount_stored, 0) >= 5
		  AND COALESCE(sale_price, 0) > 0 AND COALESCE(buy_price, 0) > 0
		ORDER BY market_id, item_id LIMIT 1
	`).Scan(&habID, &itemID); err != nil {
		t.Fatal(err)
	}

	// Put Carian (#93012) in that habitation with plenty of shillings and time_left.
	_, err := db.ExecContext(ctx, `
		UPDATE characters SET group_id = 0, habitation_id = ?, time_left = 3.0, current_health = 1.0
		WHERE game_id = 10 AND id IN (93012, 93013)
	`, habID)
	if err != nil {
		t.Fatal(err)
	}
	_ = AddItemToCharacter(ctx, db, 10, 93012, ItemShilling, 5000)

	_, err = db.ExecContext(ctx, `
		INSERT INTO scheduled_orders (
			game_id, id, position_id, order_id, order_execution_status_id, user_error_type_id,
			module_day, retries_left, repeats_left, default_urgency,
			condition_line, order_line, no_of_preparation_days, first_runtime_param_index,
			failures_no_time, execution_report_id, executing_game_object_type_id, executing_game_object_id
		) VALUES
		(10, 99801, 5, 'MARK', 0, 0, 172, 0, 0, 0, '', 'MARK(172,0,0,"c#93012")', 0, 3, 0, 0, 0, 0),
		(10, 99802, 5, 'BUY',  0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99803, 5, 'TRIT', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99804, 5, 'SELL', 0, 0, 172, 0, 0, 0, '', ?, 0, 3, 0, 0, 0, 0),
		(10, 99805, 5, 'CRIT', 0, 0, 172, 0, 0, 0, '', 'CRIT(172,0,0,"c#93012",2,"i#2",0.5)', 0, 3, 0, 0, 0, 0),
		(10, 99806, 5, 'DITM', 0, 0, 172, 0, 0, 0, '', 'DITM(172,0,0,"c#93012",1,"i#2")', 0, 3, 0, 0, 0, 0),
		(10, 99807, 5, 'EQUP', 0, 0, 172, 0, 0, 0, '', 'EQUP(172,0,0,"c#93012",1)', 0, 3, 0, 0, 0, 0)
	`,
		`BUY(172,0,0,"c#93012",3,"i#`+itoa64(itemID)+`",10000)`,
		`TRIT(172,0,0,"c#93012","c#93013",0,1,"i#`+itoa64(itemID)+`")`,
		`SELL(172,0,0,"c#93012",1,"i#`+itoa64(itemID)+`",0.01)`,
	)
	if err != nil {
		t.Fatal(err)
	}

	cat, err := orders.LoadCatalog(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	exec := orders.NewExecutor(cat, db, 10, 172)
	RegisterAllActions(exec, random.NewSeeded(909))

	summary, err := exec.ExecuteDay(ctx)
	if err != nil {
		t.Fatalf("ExecuteDay: %v", err)
	}
	for _, oid := range []int64{99801, 99802, 99803, 99804, 99805, 99806, 99807} {
		if res := summary.Results[oid]; res.Status != orders.StatusSuccessful {
			t.Errorf("order %d result = %+v, want StatusSuccessful", oid, res)
		}
	}

	if qty, err := GetItemQuantity(ctx, db, 10, int(objects.Character), 93013, itemID); err != nil || qty < 1 {
		t.Errorf("Gwynna qty of item %d = %v, %v, want >= 1 after TRIT", itemID, qty, err)
	}
}

func TestEconomyProductionCycle(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	// Set last_production_module_date = 169 with production_cycle = 3 so day 172 triggers 1 cycle.
	if _, err := db.ExecContext(ctx, `UPDATE games SET last_production_module_date = 169, production_cycle = 3 WHERE id = 10`); err != nil {
		t.Fatal(err)
	}
	summary, err := RunEconomyCycle(ctx, db, 10, 172)
	if err != nil {
		t.Fatalf("RunEconomyCycle: %v", err)
	}
	if summary.CyclesRun != 1 {
		t.Errorf("CyclesRun = %d, want 1", summary.CyclesRun)
	}
	st, err := LoadGameStatus(ctx, db, 10)
	if err != nil || st.LastProductionModuleDate != 172 {
		t.Errorf("LastProductionModuleDate = %d (err=%v), want 172", st.LastProductionModuleDate, err)
	}
}

func TestEconomyOrdersReportDatabaseErrors(t *testing.T) {
	ready := `
		UPDATE characters SET group_id = 0, habitation_id = 1, time_left = 3.0, current_health = 1.0
		WHERE game_id = 10 AND id = 93012;
		INSERT OR REPLACE INTO market_x_items (game_id, market_id, item_id, amount_stored, sale_price, buy_price)
		VALUES (10, 1, 3, 10, 1, 1);
		INSERT OR REPLACE INTO character_x_items (game_id, character_id, item_id, amount, fraction, item_condition)
		VALUES (10, 93012, 1, 5000, 0, 1), (10, 93012, 3, 5, 0, 1);
	`
	reports := runScheduledOrders(t, ready+`
		CREATE TRIGGER fail_reports BEFORE INSERT ON reports
		BEGIN SELECT RAISE(ABORT, 'reports are read-only'); END;
	`,
		`MARK(172,0,0,"c#93012")`,
		`CRIT(172,0,0,"c#93012",2,"i#2",0.5)`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := reports.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "reports are read-only") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}

	market := runScheduledOrders(t, ready+`
		CREATE TRIGGER fail_market BEFORE UPDATE ON market_x_items
		BEGIN SELECT RAISE(ABORT, 'market is closed'); END;
	`,
		`BUY(172,0,0,"c#93012",1,"i#3",100)`,
		`SELL(172,0,0,"c#93012",1,"i#3",0.01)`,
		`BUY(172,0,0,"c#93012",1,"i#999999",100)`,
	)
	for _, id := range []int64{99600, 99601} {
		if res := market.Results[id]; res.Status != orders.StatusSystemError || !strings.Contains(res.Message, "market is closed") {
			t.Errorf("order %d result = %+v, want StatusSystemError mentioning the trigger", id, res)
		}
	}
	if res := market.Results[99602]; res.Status != orders.StatusUnsuccessful {
		t.Errorf("BUY of an item the market does not stock = %+v, want StatusUnsuccessful", res)
	}
}
