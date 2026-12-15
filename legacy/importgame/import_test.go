package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	_ "modernc.org/sqlite"

	"app/game/schema"
	"app/tests"
)

func TestImportGame10MatchesExportCounts(t *testing.T) {
	exportPath := filepath.Join("..", "..", "data", "myr_nm_2008.sqlite")
	if _, err := os.Stat(exportPath); os.IsNotExist(err) {
		t.Skip("data/myr_nm_2008.sqlite not present")
	}

	src, err := sql.Open("sqlite", "file:"+exportPath+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()

	client := tests.New(t)
	ctx := client.Context()

	// Seed a games row at day 70 (as in myr_setup.sql) to verify -sync-date updates it to day 171.
	if _, err := db.From(ctx).ExecContext(ctx, `INSERT INTO games (id, scenario_id, current_module_date) VALUES (10, 1, 70)`); err != nil {
		t.Fatalf("seed game 10: %v", err)
	}

	stats, err := importGameTx(ctx, src, db.From(ctx), 10, true)
	if err != nil {
		t.Fatalf("importGameTx: %v", err)
	}
	if stats.Tables != 216 {
		t.Errorf("imported %d tables, want 216", stats.Tables)
	}
	if stats.Rows == 0 {
		t.Fatal("expected non-zero imported rows")
	}
	if stats.SyncedModuleDay != 171 {
		t.Errorf("SyncedModuleDay = %d, want 171", stats.SyncedModuleDay)
	}
	var curDay int64
	if err := db.From(ctx).QueryRowContext(ctx, `SELECT current_module_date FROM games WHERE id = 10`).Scan(&curDay); err != nil {
		t.Fatal(err)
	}
	if curDay != 171 {
		t.Errorf("games.current_module_date = %d, want 171", curDay)
	}

	// Verify row counts in the app DB match the export for key tables.
	mapping := schema.Load()
	for _, legacy := range []string{"tkey_character", "tkey_habitation", "tdta_report", "tdta_simulation_log"} {
		tbl, ok := mapping.ByLegacy(legacy)
		if !ok {
			t.Fatalf("missing mapping for %s", legacy)
		}
		var want int64
		if tbl.AddedGameID {
			if err := src.QueryRow("SELECT COUNT(*) FROM " + quoteIdent(legacy)).Scan(&want); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := src.QueryRow("SELECT COUNT(*) FROM "+quoteIdent(legacy)+" WHERE fi_game = ?", 10).Scan(&want); err != nil {
				t.Fatal(err)
			}
		}
		var got int64
		if err := db.From(ctx).QueryRowContext(ctx, "SELECT COUNT(*) FROM "+quoteIdent(tbl.Name)+" WHERE game_id = ?", 10).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s (%s): got %d rows, want %d", tbl.Name, legacy, got, want)
		}
	}
}
