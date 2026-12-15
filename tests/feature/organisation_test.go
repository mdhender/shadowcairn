package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"

	"app/database/seeders"
	"app/game/calendar"
	"app/tests"
)

func TestOrganisationSchemaAndCalendarForGame10(t *testing.T) {
	refPath := filepath.Join("..", "..", "data", "myr_nm_2008.sqlite")
	setupPath := filepath.Join("..", "..", "data", "myr_setup.sqlite")
	posDir := filepath.Join("..", "..", "channing", "mysproj", "Games", "Game010", "Positions")
	if _, err := os.Stat(refPath); os.IsNotExist(err) {
		t.Skip("data/myr_nm_2008.sqlite not present")
	}
	if _, err := os.Stat(setupPath); os.IsNotExist(err) {
		t.Skip("data/myr_setup.sqlite not present")
	}

	client := tests.New(t)
	ctx := client.Context()

	if err := seeders.SeedReferenceDataFrom(ctx, refPath); err != nil {
		t.Fatalf("seed reference: %v", err)
	}
	if err := seeders.SeedOrganisationFrom(ctx, setupPath, 10, posDir); err != nil {
		t.Fatalf("seed organisation: %v", err)
	}

	cal, err := calendar.LoadForGame(ctx, db.From(ctx), 10)
	if err != nil {
		t.Fatalf("LoadForGame(10): %v", err)
	}
	if cal.StartDay != 1 || cal.StartYear != 501 {
		t.Fatalf("game 10 start = (day=%d, year=%d), want (1, 501)", cal.StartDay, cal.StartYear)
	}
	if got := cal.Format(1, false); got != "01-Frost moon-501" {
		t.Errorf("cal.Format(1, false) = %q, want %q", got, "01-Frost moon-501")
	}

	// Verify key game-10 positions from setup and Pos* folders are present.
	for _, pid := range []int64{5, 91, 170, 196, 199} {
		var count int
		if err := db.From(ctx).QueryRowContext(ctx, `SELECT COUNT(*) FROM positions WHERE game_id = 10 AND id = ?`, pid).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("position %d missing for game 10", pid)
		}
	}
}
