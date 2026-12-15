package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"

	"app/database/seeders"
	"app/game/calendar"
	"app/game/orders"
	"app/tests"
)

func TestReferenceSeederBuildsOrderCatalogFromAppDB(t *testing.T) {
	exportPath := filepath.Join("..", "..", "data", "myr_nm_2008.sqlite")
	if _, err := os.Stat(exportPath); os.IsNotExist(err) {
		t.Skip("data/myr_nm_2008.sqlite not present")
	}

	client := tests.New(t)
	ctx := client.Context()

	if err := seeders.SeedReferenceDataFrom(ctx, exportPath); err != nil {
		t.Fatalf("seed reference data: %v", err)
	}

	cat, err := orders.LoadCatalog(ctx, db.From(ctx))
	if err != nil {
		t.Fatalf("load order catalog from app db: %v", err)
	}
	if cat.Order("MOV") == nil || cat.Order("BUY") == nil {
		t.Fatalf("expected MOV and BUY orders in catalog")
	}

	months, err := calendar.LoadMonths(ctx, db.From(ctx))
	if err != nil {
		t.Fatalf("load months from app db: %v", err)
	}
	if len(months) == 0 {
		t.Fatalf("expected calendar months from app db")
	}

	cal := calendar.Calendar{Months: months, StartDay: 1, StartYear: 501}
	move, err := cat.ReadMove("begin_Mys(10, 5, \"Player\", 5, \"pw\")\nif has_item(\"c#123\", 124)=0 then buy(\"c#123\", 1, 124)\nend_Mys()\n")
	if err != nil {
		t.Fatalf("read move: %v", err)
	}
	res := (&orders.Compiler{Catalog: cat, Calendar: cal}).Compile(move, orders.Position{Today: 1})
	if len(res.Orders) != 1 {
		t.Fatalf("got %d compiled orders, want 1\n%s", len(res.Orders), res.ReportText(false))
	}
	if res.Orders[0].Order != `BUY("c#123", 1, 124)` {
		t.Errorf("order = %q, want BUY(\"c#123\", 1, 124)", res.Orders[0].Order)
	}
}
