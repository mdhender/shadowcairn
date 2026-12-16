package reports

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/game/objects"
	"app/game/text"
	_ "modernc.org/sqlite"
)

func openAppDB(t *testing.T) *sql.DB {
	t.Helper()
	dbPath := filepath.Join("..", "..", "storage", "database.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("application database not present")
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestFormatHelpers(t *testing.T) {
	for _, tc := range []struct{ val, digits, want float64 }{
		{2.9466667, AttributeExactness, 2.95}, // Gwynna's loyalty in Runde039.mdb
		{2.209072, AttributeExactness, 2.2},   // her class level
		{2.2888093, AttributeExactness, 2.3},  // Hawk's class level
		{-2.9466667, AttributeExactness, -2.95},
		{2.5466667, 2.7, 2.54}, // a fraction near .7 adds a digit in steps of 2
		{3.668506, 2, 3.7},     // two leading digits, not two decimals
		{1.4, 0, 1},            // never below the leading power of ten
		{0, AttributeExactness, 0},
	} {
		if got := ReportRound(tc.val, tc.digits); got != tc.want {
			t.Errorf("ReportRound(%v, %v) = %v, want %v", tc.val, tc.digits, got, tc.want)
		}
	}
	if got := FormatPercent(0.973775676697201, text.German); got != "97,38%" {
		t.Errorf("FormatPercent German = %q, want 97,38%%", got)
	}
	if got := HorizontalRule(10); got != "----------" {
		t.Errorf("HorizontalRule(10) = %q", got)
	}
	if got := CentrifyText("TEST", 10); got != "   TEST" {
		t.Errorf("CentrifyText = %q", got)
	}
	if got := FormatOrderExecutionStatus("waiting (first try)", ""); got != "waiting" {
		t.Errorf("FormatOrderExecutionStatus = %q", got)
	}
	if got := FormatOrderExecutionStatus("waiting", "syntax error"); got != "syntax error" {
		t.Errorf("FormatOrderExecutionStatus error = %q", got)
	}
	if got := IntroductoryReportLine("Jurg", "worked", "16th of Ice moon 501 A.R.", text.English); got != "On 16th of Ice moon 501 A.R. Jurg worked." {
		t.Errorf("IntroductoryReportLine EN = %q", got)
	}
	if got := ReportTypeForObject(objects.Character); got != 1 {
		t.Errorf("ReportTypeForObject(Character) = %d", got)
	}
}

func TestGeneratePos0005MatchesRunde039Oracle(t *testing.T) {
	db := openAppDB(t)
	ctx := context.Background()

	// Generate German report (matching Pos0005's Runde039.mdb language).
	rptDE, err := Generate(ctx, db, 10, 5, GenerateOptions{Lang: text.German})
	if err != nil {
		t.Fatalf("Generate DE: %v", err)
	}

	// 1. Summary & entity counts match Runde039.mdb: 6 characters + 3 groups = 9 summary rows.
	if len(rptDE.Characters) != 6 {
		t.Fatalf("Characters len = %d, want 6", len(rptDE.Characters))
	}
	if len(rptDE.Groups) != 3 {
		t.Fatalf("Groups len = %d, want 3", len(rptDE.Groups))
	}
	if len(rptDE.Buildings) != 0 || len(rptDE.Habitations) != 0 || len(rptDE.Estates) != 0 {
		t.Fatalf("expected 0 buildings/habitations/estates, got %d/%d/%d",
			len(rptDE.Buildings), len(rptDE.Habitations), len(rptDE.Estates))
	}
	if len(rptDE.Summary) != 9 {
		t.Fatalf("Summary len = %d, want 9", len(rptDE.Summary))
	}
	if rptDE.ReportDate != 171 || rptDE.ReportDateFancy != "21. Baummond 501 n.E." {
		t.Fatalf("ReportDate = %d (%q), want 171 ('21. Baummond 501 n.E.')", rptDE.ReportDate, rptDE.ReportDateFancy)
	}

	// 2. Verify all 6 character IDs, names, and locations against Runde039.mdb tbl_game_object_summary.
	wantChars := []struct {
		id       int64
		name     string
		location string
	}{
		{93012, "Sir Carian of Oakbridge", "Carian of Oakbridge und Freunde (Nr. 93003)"},
		{93013, "Gwynna 'the Magpie'", "Carian of Oakbridge und Freunde (Nr. 93003)"},
		{93014, "Lucandir Brownleaf", "Carian of Oakbridge und Freunde (Nr. 93003)"},
		{93015, "'Hawk' Wilkens", "Perditia (22/17)"},
		{93016, "Ron", "Ron & Rory expedition (Nr. 90000)"},
		{93017, "Rory", "Ron & Rory expedition (Nr. 90000)"},
	}
	for i, w := range wantChars {
		c := rptDE.Characters[i]
		if c.ID != w.id || c.NamePresented != w.name || c.BodyLocation != w.location {
			t.Errorf("char[%d] = (%d, %q, %q), want (%d, %q, %q)",
				i, c.ID, c.NamePresented, c.BodyLocation, w.id, w.name, w.location)
		}
	}

	// 3. Verify Carian (#93012) detailed German fields against Runde039.mdb tbl_character.
	carian := rptDE.Characters[0]
	if carian.CharacterClass != "Adliger" {
		t.Errorf("Carian CharacterClass = %q, want Adliger", carian.CharacterClass)
	}
	if carian.Sex != "männlich" {
		t.Errorf("Carian Sex = %q, want männlich", carian.Sex)
	}
	if carian.Race != "Mensch (Nr. 1)" {
		t.Errorf("Carian Race = %q, want 'Mensch (Nr. 1)'", carian.Race)
	}
	if carian.SocialClass != "privilegierter Stand" {
		t.Errorf("Carian SocialClass = %q", carian.SocialClass)
	}
	if carian.CelestialRank != "Sterblicher" {
		t.Errorf("Carian CelestialRank = %q, want Sterblicher", carian.CelestialRank)
	}
	if !strings.Contains(carian.AppearanceText, "schlanker Mann") {
		t.Errorf("Carian AppearanceText missing expected German text: %q", carian.AppearanceText)
	}

	// Attributes and skill levels are rounded as Runde039.mdb's tbl_character
	// shows them, and health and freshness are percentages.
	gwynna, hawk := rptDE.Characters[1], rptDE.Characters[3]
	if gwynna.ClassLevel != 2.2 || gwynna.Attributes.Loyalty != 2.95 || gwynna.Attributes.Consistency != 2.6 {
		t.Errorf("Gwynna class level %v, loyalty %v, consistency %v; want 2.2, 2.95, 2.6",
			gwynna.ClassLevel, gwynna.Attributes.Loyalty, gwynna.Attributes.Consistency)
	}
	if carian.DivineGrace != 1 || carian.Attributes.Morality != 6 || carian.Attributes.Strength != 2.2 {
		t.Errorf("Carian divine grace %v, morality %v, strength %v; want 1, 6, 2.2",
			carian.DivineGrace, carian.Attributes.Morality, carian.Attributes.Strength)
	}
	hawkSkills := map[int64]float64{}
	for _, sk := range hawk.Skills {
		hawkSkills[sk.SkillID] = sk.EffectiveLevel
	}
	if hawkSkills[13] != 1.1 || hawkSkills[37] != 1.25 || hawkSkills[48] != 2.6 {
		t.Errorf("Hawk skill levels = %v, want 13: 1.1, 37: 1.25, 48: 2.6", hawkSkills)
	}
	if !strings.Contains(hawk.SummaryDescription, "Gesundheit 89,73%, Frische 97,38%") {
		t.Errorf("Hawk summary = %q, want health and freshness as percentages", hawk.SummaryDescription)
	}

	// 4. Verify all 3 groups and member counts against Runde039.mdb tbl_group / tbl_group_member_character.
	// Note: myr_nm_2008.sqlite is frozen at day 171 (when group 90000 is at dungeon 91086 on Perditia 23/17),
	// whereas Runde039.mdb was generated on day 172 after group 90000 stepped to Perditia (24/18).
	wantGroups := []struct {
		id       int64
		name     string
		location string
		members  int
	}{
		{3767, "", "Perditia (23/17)", 0},
		{90000, "Ron & Rory expedition", "Perditia (23/17)", 2},
		{93003, "Carian of Oakbridge und Freunde", "Perditia (22/16)", 3},
	}
	for i, w := range wantGroups {
		g := rptDE.Groups[i]
		if g.ID != w.id || g.Name != w.name || g.Location != w.location || len(g.Members) != w.members {
			t.Errorf("group[%d] = (%d, %q, %q, %d members), want (%d, %q, %q, %d)",
				i, g.ID, g.Name, g.Location, len(g.Members), w.id, w.name, w.location, w.members)
		}
	}

	// 5. Generate English report for the exact same position and verify bilingual output.
	rptEN, err := Generate(ctx, db, 10, 5, GenerateOptions{Lang: text.English})
	if err != nil {
		t.Fatalf("Generate EN: %v", err)
	}
	if len(rptEN.Characters) != 6 || len(rptEN.Groups) != 3 {
		t.Fatalf("EN counts mismatch: %d chars, %d groups", len(rptEN.Characters), len(rptEN.Groups))
	}
	if rptEN.ReportDateFancy != "21st of Tree moon 501 A.R." {
		t.Errorf("EN ReportDateFancy = %q", rptEN.ReportDateFancy)
	}
	if rptEN.Characters[0].BodyLocation != "Carian of Oakbridge and friends (#93003)" {
		t.Errorf("EN Carian BodyLocation = %q", rptEN.Characters[0].BodyLocation)
	}
	if rptEN.Characters[0].Race != "human (#1)" {
		t.Errorf("EN Carian Race = %q", rptEN.Characters[0].Race)
	}

	// 6. Verify plain-text rendering in both languages.
	txtDE := rptDE.RenderText()
	txtEN := rptEN.RenderText()
	if !strings.Contains(txtDE, "MYSTICORA AUSWERTUNG") || !strings.Contains(txtDE, "Sir Carian of Oakbridge") {
		t.Errorf("unexpected German RenderText:\n%s", txtDE)
	}
	if !strings.Contains(txtDE, "Loyalität 2,95") || !strings.Contains(txtEN, "Divine grace 1.00, prestige 0, power 0, authority 0") {
		t.Errorf("RenderText lacks the rounded attributes or standing:\n%s\n%s", txtDE, txtEN)
	}
	if !strings.Contains(txtEN, "MYSTICORA TURN REPORT") || !strings.Contains(txtEN, "Carian of Oakbridge and friends") {
		t.Errorf("unexpected English RenderText:\n%s", txtEN)
	}
}
