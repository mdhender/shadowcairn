package calendar

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"app/game/text"
	_ "modernc.org/sqlite"
)

// mysticora has the shape of the legacy calendar: twelve 30-day moons and a
// single Darkday, with day 1 on 1 Frost moon 501.
var mysticora = Calendar{
	Months: []Month{
		{Name: "Frost moon", NameDE: "Frostmond", Days: 30}, {Name: "Snow moon", NameDE: "Schneemond", Days: 30}, {Name: "Ice moon", NameDE: "Eismond", Days: 30},
		{Name: "Seed moon", NameDE: "Saatmond", Days: 30}, {Name: "Flower moon", NameDE: "Blütenmond", Days: 30}, {Name: "Tree moon", NameDE: "Baummond", Days: 30},
		{Name: "Unicorn moon", NameDE: "Einhornmond", Days: 30}, {Name: "Lion moon", NameDE: "Löwenmond", Days: 30}, {Name: "Dragon moon", NameDE: "Drachenmond", Days: 30},
		{Name: "Harvest moon", NameDE: "Erntemond", Days: 30}, {Name: "Redleaf moon", NameDE: "Rotblattmond", Days: 30}, {Name: "Storm moon", NameDE: "Sturmmond", Days: 30},
		{Name: "Darkday", NameDE: "Dunkeltag", Days: 1},
	},
	StartDay:  1,
	StartYear: 501,
}

func TestParse(t *testing.T) {
	for s, want := range map[string]int{
		"1-Frost moon-501": 1,
		"2-Frost-501":      2,
		"2-Ice-501":        62,
		"3.Eis.501":        63,
		"2:3:501":          62,
		"1-Darkday-501":    361,
		"1-Frost-502":      362,
		"1-Blü-01":         121,
		"30-storm-501":     360,
	} {
		got, err := mysticora.Parse(s)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", s, got, err, want)
		}
	}
	for _, s := range []string{"", "2", "2-Frost", "31-Frost-501", "2-Mud-501", "x-Frost-501", "2-Frost-x"} {
		if _, err := mysticora.Parse(s); !errors.Is(err, ErrDate) {
			t.Errorf("Parse(%q) error = %v, want ErrDate", s, err)
		}
	}
}

func TestFormat(t *testing.T) {
	for n, want := range map[int]string{
		1:   "01-Frost moon-501",
		62:  "02-Ice moon-501",
		360: "30-Storm moon-501",
		361: "01-Darkday-501",
		362: "01-Frost moon-502",
		0:   "01-Darkday-500",
	} {
		if got := mysticora.Format(n, false); got != want {
			t.Errorf("Format(%d) = %q, want %q", n, got, want)
		}
	}
	if got := mysticora.Format(2, true); got != "02-Frostmond-501" {
		t.Errorf("Format(2, german) = %q", got)
	}
}

func TestStartDayOffset(t *testing.T) {
	c := mysticora
	c.StartDay = 31 // day 1 is 1 Snow moon
	n, err := c.Parse("1-Snow-501")
	if err != nil || n != 1 {
		t.Fatalf("Parse = %d, %v; want 1", n, err)
	}
	if got := c.Format(331, false); got != "01-Darkday-501" {
		t.Errorf("Format(331) = %q", got)
	}
}

func TestLooksLikeDate(t *testing.T) {
	for s, want := range map[string]bool{
		"2-Frost-501": true, " 3.4.501": true, "c#93011": false, "93011": false, "Frost-2": false, "": false,
	} {
		if got := LooksLikeDate(s); got != want {
			t.Errorf("LooksLikeDate(%q) = %v", s, got)
		}
	}
}

func TestFancyDatesAndSeasons(t *testing.T) {
	c := mysticora
	c.YearName = "A.R."
	c.YearNameDE = "n.E."
	c.CurrentDate = 171

	// Day 76 = 16th of Ice moon 501 A.R. / 16. Eismond 501 n.E. (matches archived tdta_report!)
	if got := c.FormatFancy(76, text.English, true); got != "16th of Ice moon 501 A.R." {
		t.Errorf("FormatFancy(76, EN) = %q", got)
	}
	if got := c.FormatFancy(76, text.German, true); got != "16. Eismond 501 n.E." {
		t.Errorf("FormatFancy(76, DE) = %q", got)
	}
	if got := c.FormatFancy(76, text.English, false); got != "16th of Ice moon" {
		t.Errorf("FormatFancy(76, EN, no year) = %q", got)
	}

	// DateText(-1) uses CurrentDate (171 = 21st of Tree moon 501 A.R.).
	dt := c.DateText(-1)
	if dt.EN != "21st of Tree moon 501 A.R." || dt.DE != "21. Baummond 501 n.E." {
		t.Errorf("DateText(-1) = %+v", dt)
	}

	// Seasons: 361 days / 12 seasons ≈ 30.0833 days per season.
	if got := c.SeasonOf(1); got != 1 {
		t.Errorf("SeasonOf(1) = %d, want 1", got)
	}
	if got := c.SeasonOf(31); got != 1 { // day 31 -> (30 / 30.0833) = 0 -> season 1
		t.Errorf("SeasonOf(31) = %d, want 1", got)
	}
	if got := c.SeasonOf(32); got != 2 {
		t.Errorf("SeasonOf(32) = %d, want 2", got)
	}
	if got := c.SeasonOf(361); got != 12 {
		t.Errorf("SeasonOf(361) = %d, want 12", got)
	}
	if got := c.OppositeHemisphereSeason(1); got != 7 {
		t.Errorf("OppositeHemisphereSeason(1) = %d, want 7", got)
	}
	if got := c.OppositeHemisphereSeason(10); got != 4 {
		t.Errorf("OppositeHemisphereSeason(10) = %d, want 4", got)
	}
}

func TestLoadForGame10(t *testing.T) {
	dbPath := filepath.Join("..", "..", "storage", "database.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("application database not present")
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	c, err := LoadForGame(ctx, db, 10)
	if err != nil {
		t.Fatalf("LoadForGame(10): %v", err)
	}
	if len(c.Months) != 13 || c.DaysPerYear() != 361 {
		t.Fatalf("unexpected months: len=%d days=%d", len(c.Months), c.DaysPerYear())
	}
	if len(c.Seasons) != 12 {
		t.Fatalf("expected 12 seasons, got %d", len(c.Seasons))
	}
	if c.CurrentDate != 171 {
		t.Fatalf("expected CurrentDate=171, got %d", c.CurrentDate)
	}
	if c.YearName != "A.R." || c.YearNameDE != "n.E." {
		t.Fatalf("unexpected year names: %q / %q", c.YearName, c.YearNameDE)
	}

	seasonID := c.SeasonOf(c.CurrentDate)
	s, ok := c.SeasonInfo(seasonID)
	if !ok || s.Name == "" || s.NameDE == "" {
		t.Fatalf("SeasonInfo(%d) = %+v, %v", seasonID, s, ok)
	}

	daytimes, err := LoadDaytimes(ctx, db)
	if err != nil {
		t.Fatalf("LoadDaytimes: %v", err)
	}
	if len(daytimes) != 2 || daytimes[0].ID != DaytimeDay || daytimes[1].ID != DaytimeNight {
		t.Fatalf("unexpected daytimes: %+v", daytimes)
	}
}
