package objects

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

func TestParseCoordinateAndList(t *testing.T) {
	a, ok := ParseCoordinate("(1/12/34)", 0)
	if !ok || !a.Equal(NewArea(1, 12, 34)) {
		t.Fatalf("ParseCoordinate(1/12/34) = %+v, %v", a, ok)
	}
	b, ok := ParseCoordinate("12/34", 2)
	if !ok || !b.Equal(NewArea(2, 12, 34)) {
		t.Fatalf("ParseCoordinate(12/34, default=2) = %+v, %v", b, ok)
	}
	if _, ok := ParseCoordinate("12/34", 0); ok {
		t.Fatalf("expected ParseCoordinate without default map to fail")
	}

	l1 := List{New(Character, 1), New(Group, 2)}
	l2 := List{New(Group, 2), New(Character, 3)}
	merged := l1.Combine(l2)
	if len(merged) != 3 {
		t.Fatalf("Combine len = %d, want 3", len(merged))
	}
	if chars := merged.FilterType(Character); len(chars) != 2 {
		t.Fatalf("FilterType(Character) len = %d, want 2", len(chars))
	}
	if rem := merged.Remove(New(Group, 2)); rem.Contains(New(Group, 2)) || len(rem) != 2 {
		t.Fatalf("Remove failed: %+v", rem)
	}
}

func TestResolverAgainstGame10(t *testing.T) {
	db := openAppDB(t)
	ctx := context.Background()

	res, err := LoadResolver(ctx, db, 10)
	if err != nil {
		t.Fatalf("LoadResolver: %v", err)
	}

	// Verify TypeName in English and German.
	if got := res.TypeName(Character, text.English, false, false); got != "character" {
		t.Errorf("TypeName(Character, EN) = %q", got)
	}
	if got := res.TypeName(Building, text.German, false, false); got != "Gebäude" {
		t.Errorf("TypeName(Building, DE) = %q", got)
	}

	// Verify syntax checking.
	if !res.CheckSyntax("c#93011", text.English, false) {
		t.Errorf("expected c#93011 to pass syntax check")
	}
	if res.CheckSyntax("zz#93011", text.English, false) {
		t.Errorf("expected unknown prefix zz# to fail syntax check")
	}
	if res.CheckSyntax("c#0", text.English, false) {
		t.Errorf("expected c#0 to fail when zeroOK=false")
	}
	if !res.CheckSyntax("c#0", text.English, true) {
		t.Errorf("expected c#0 to pass when zeroOK=true")
	}

	// Pick a real character from game 10 and test ID lookup, name lookup, fuzzy
	// lookup, existence, and report formatting.
	var charID int64
	var firstName, familyName string
	err = db.QueryRowContext(ctx, `
		SELECT id, COALESCE(first_name, ''), COALESCE(family_name, '')
		FROM characters
		WHERE game_id = 10 AND id > 0 AND length(first_name) >= 5 AND length(family_name) >= 4
		ORDER BY id
		LIMIT 1
	`).Scan(&charID, &firstName, &familyName)
	if err != nil {
		t.Fatalf("query sample character: %v", err)
	}

	// 1. Direct prefixed ID lookup ("c#<id>").
	got, err := res.ByName(ctx, "c#"+itoa(charID), LookupOptions{Lang: text.English})
	if err != nil || !got.Equal(New(Character, charID)) {
		t.Fatalf("ByName(c#%d) = %+v, err=%v", charID, got, err)
	}
	exists, err := res.Exists(ctx, got)
	if err != nil || !exists {
		t.Fatalf("Exists(c#%d) = %v, err=%v", charID, exists, err)
	}

	// 2. Name lookup ("c#<first> <family>").
	fullName := strings.TrimSpace(firstName + " " + familyName)
	byFull, err := res.ByName(ctx, "c#"+fullName, LookupOptions{Lang: text.English})
	if err != nil || byFull.Type != Character || byFull.ID <= 0 {
		t.Fatalf("ByName(c#%q) = %+v, err=%v", fullName, byFull, err)
	}

	// 3. ReportName in English and German.
	rptEN, err := res.ReportName(ctx, got, text.English, ReportNameOptions{})
	if err != nil || !strings.Contains(rptEN, "#"+itoa(charID)) {
		t.Fatalf("ReportName EN = %q, err=%v", rptEN, err)
	}
	rptDE, err := res.ReportName(ctx, got, text.German, ReportNameOptions{})
	if err != nil || !strings.Contains(rptDE, "Nr. "+itoa(charID)) {
		t.Fatalf("ReportName DE = %q, err=%v", rptDE, err)
	}

	// 4. German prefix lookup for items ("gg#1" -> shilling).
	itemObj, err := res.ByName(ctx, "gg#1", LookupOptions{Lang: text.German})
	if err != nil || !itemObj.Equal(New(Item, 1)) {
		t.Fatalf("ByName(gg#1, DE) = %+v, err=%v", itemObj, err)
	}
	itemNameDE, err := res.NameOf(ctx, itemObj, text.German, true)
	if err != nil || itemNameDE != "Schillinge" {
		t.Fatalf("NameOf(item 1, DE, plural) = %q, err=%v", itemNameDE, err)
	}

	// 5. Area coordinate lookup ("fe#1/1/1" in German).
	areaObj, err := res.ByName(ctx, "fe#1/1/1", LookupOptions{Lang: text.German})
	if err != nil || !areaObj.Equal(NewArea(1, 1, 1)) {
		t.Fatalf("ByName(fe#1/1/1, DE) = %+v, err=%v", areaObj, err)
	}

	// 6. Position ownership lookup for a position's main character.
	var posID, mainCharID int64
	err = db.QueryRowContext(ctx, `
		SELECT id, main_character_id FROM positions
		WHERE game_id = 10 AND main_character_id IS NOT NULL AND main_character_id > 0
		ORDER BY id LIMIT 1
	`).Scan(&posID, &mainCharID)
	if err == nil {
		gotPos, err := res.PositionOf(ctx, New(Character, mainCharID))
		if err != nil || gotPos != posID {
			t.Fatalf("PositionOf(c#%d) = %d, want %d (err=%v)", mainCharID, gotPos, posID, err)
		}
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
