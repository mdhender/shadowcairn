package setup_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"app/game/setup"
)

func TestSetupCostAndValidationRules(t *testing.T) {
	pricing := setup.DefaultPricing(100)

	pos := &setup.PositionDraft{
		ID:             1,
		GameID:         10,
		Name:           "Oakbridge Company",
		MaxSetupPoints: 100,
		ReportFormats:  []string{"html"},
		Characters: []setup.CharacterDraft{
			{
				ID:               1,
				IsMain:           true,
				FirstName:        "Carian",
				UseFirstName:     true,
				RaceID:           1,
				SexID:            1,
				AgePhaseID:       3,
				PeopleID:         1,
				CharacterClassID: 2,
				SocialClassID:    2,
				ClassLevel:       2,
				Strength:         12,
				Dexterity:        10,
				Constitution:     10,
				Intelligence:     10,
				Charisma:         10,
				Willpower:        10,
				Perception:       10,
			},
		},
		Groups: []setup.GroupDraft{
			{
				ID:   1,
				Name: "Vanguard",
				SoldierUnits: []setup.SoldierUnitDraft{
					{ID: 1, SoldierTypeID: 1, ExperienceLevelID: 1, Amount: 10, TypeCost: 0.5, LevelCost: 0.5},
				},
			},
		},
		Buildings: []setup.BuildingDraft{
			{ID: 1, Name: "Oakbridge Manor", BuildingTypeID: 5, SetupCost: 15},
		},
	}

	total := setup.RecalculatePositionCost(pos, pricing)
	// Main char: 10 (base) + 5 (level 2) + 3 (str 12 -> 2*1.5) = 18
	// Group: 15 + 10*(0.5+0.5) = 25
	// Building: 15
	// Total: 58
	if total != 58 {
		t.Fatalf("RecalculatePositionCost = %.2f, want 58.00", total)
	}

	msgs := setup.CheckPosition(pos, pricing)
	if setup.HasErrors(msgs) {
		t.Fatalf("expected valid position, got errors: %+v", msgs)
	}

	// Exceed budget -> should produce an error.
	pos.Habitations = append(pos.Habitations, setup.HabitationDraft{
		ID: 1, Name: "Highport", Inhabitants: 400, IsFreeTown: true, HasWall: true, HasHarbor: true,
	})
	setup.RecalculatePositionCost(pos, pricing)
	msgs = setup.CheckPosition(pos, pricing)
	if !setup.HasErrors(msgs) {
		t.Fatalf("expected budget error when setup_points_used=%.2f > 100", pos.SetupPointsUsed)
	}
}

func TestSubmittedLegacyPositionsFromMyrSetupSQLitePassChecks(t *testing.T) {
	dbPath := filepath.Join("..", "..", "data", "myr_setup.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("data/myr_setup.sqlite not present")
	}

	legacyDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer legacyDB.Close()

	ctx := context.Background()
	rows, err := legacyDB.QueryContext(ctx,
		`SELECT id_position FROM tkey_stp_play_position
		 WHERE db_submitted != 0 AND fi_main_character IS NOT NULL AND fi_main_character > 0
		 ORDER BY id_position ASC LIMIT 25`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	checked := 0
	passed := 0
	for rows.Next() {
		var posID int64
		if err := rows.Scan(&posID); err != nil {
			t.Fatal(err)
		}
		draft, err := setup.LoadFromLegacySetupSQLite(ctx, legacyDB, posID)
		if err != nil {
			t.Fatalf("load legacy position %d: %v", posID, err)
		}
		checked++
		msgs := setup.CheckPosition(draft, setup.DefaultPricing(draft.MaxSetupPoints))
		if !setup.HasErrors(msgs) {
			passed++
		} else if checked <= 5 {
			t.Logf("pos %d (%q) used=%.2f max=%.2f msgs=%+v", posID, draft.Name, draft.SetupPointsUsed, draft.MaxSetupPoints, msgs)
		}
	}
	if checked == 0 {
		t.Fatal("expected at least one submitted legacy setup position in myr_setup.sqlite")
	}
	if passed == 0 {
		t.Fatalf("expected submitted legacy setup positions to pass CheckPosition (0/%d passed)", checked)
	}
	t.Logf("verified %d/%d submitted legacy positions from myr_setup.sqlite passed CheckPosition", passed, checked)
}
