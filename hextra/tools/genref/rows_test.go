package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// memoryDB opens an empty in-memory database holding the given statements.
func memoryDB(t *testing.T, stmts ...string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // every connection would get its own empty database
	t.Cleanup(func() { db.Close() })
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
	return db
}

func TestTableCorrect(t *testing.T) {
	tb := &table{name: "tfix_x", key: "id_x", byID: map[int64]row{
		7: {"id_x": int64(7), "ds_name": "go beserk", "dn_factor": 1.0, "fi_next": int64(7)},
	}}
	err := tb.correct(map[string]RowCorrection{
		"7": {
			Set:     map[string]string{"dn_factor": "2.5", "fi_next": "8"},
			Reason:  "names itself",
			Replace: []FieldReplacement{{Column: "ds_name", Find: "beserk", With: "berserk", Reason: "typo"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := tb.get(7)
	if r.str("ds_name") != "go berserk" || r.num("dn_factor") != 2.5 || r.id("fi_next") != 8 {
		t.Errorf("row after corrections: %v", r)
	}
	if want := []string{"tfix_x 7: names itself", "tfix_x 7: typo"}; !slices.Equal(tb.notes, want) {
		t.Errorf("notes = %q, want %q", tb.notes, want)
	}

	for name, fix := range map[string]map[string]RowCorrection{
		"unknown row":    {"8": {Set: map[string]string{"ds_name": "x"}, Reason: "r"}},
		"unknown column": {"7": {Set: map[string]string{"ds_nope": "x"}, Reason: "r"}},
		"not a number":   {"7": {Set: map[string]string{"fi_next": "eight"}, Reason: "r"}},
		"find missing":   {"7": {Replace: []FieldReplacement{{Column: "ds_name", Find: "zzz", Reason: "r"}}}},
		"not an id":      {"seven": {Set: map[string]string{"ds_name": "x"}, Reason: "r"}},
	} {
		if err := tb.correct(fix); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestLoadCorrectionsNeedsReasons(t *testing.T) {
	for name, text := range map[string]string{
		"set without reason":  "tables:\n  tfix_x:\n    1:\n      set: {ds_name: y}\n",
		"replace without col": "tables:\n  tfix_x:\n    1:\n      replace:\n        - find: a\n          reason: r\n",
		"nothing to correct":  "tables:\n  tfix_x:\n    1:\n      reason: r\n",
	} {
		path := filepath.Join(t.TempDir(), "c.yaml")
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := loadCorrections(path); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestCollapseSizes(t *testing.T) {
	in := []item{
		{Name: "mail hauberk (size 6)", German: "langes Kettenhemd (Größe 6)", Section: sectionArmor, PriceLo: 11, PriceHi: 11, WeightLo: 0.8, WeightHi: 0.8},
		{Name: "mail hauberk (size 44)", German: "langes Kettenhemd (Größe 44)", Section: sectionArmor, PriceLo: 80.7, PriceHi: 80.7, WeightLo: 43, WeightHi: 43},
		{Name: "mail hauberk (size 22) of dwarven steel", Section: sectionArmor, PriceLo: 800, PriceHi: 800},
		{Name: "jewel case", Section: sectionOther, PriceLo: 300, PriceHi: 300},
		{Name: "jewel case", German: "Schmuckschatulle", Section: sectionOther, PriceLo: 500, PriceHi: 500},
	}
	got := collapseSizes(in)
	want := []item{
		{Name: "mail hauberk", German: "langes Kettenhemd", Section: sectionArmor, PriceLo: 11, PriceHi: 80.7, WeightLo: 0.8, WeightHi: 43, SizeLo: 6, SizeHi: 44},
		{Name: "mail hauberk of dwarven steel", Section: sectionArmor, PriceLo: 800, PriceHi: 800, SizeLo: 22, SizeHi: 22},
		{Name: "jewel case", German: "Schmuckschatulle", Section: sectionOther, PriceLo: 300, PriceHi: 500},
	}
	if !slices.Equal(got, want) {
		t.Errorf("collapseSizes:\ngot  %+v\nwant %+v", got, want)
	}
}

func TestNumbers(t *testing.T) {
	for _, tt := range []struct{ got, want string }{
		{pct(0.33333334), "33.33%"},
		{pct(0.0037037036), "0.37%"},
		{formatRange(4, 29.333332), "4–29.3"},
		{formatRange(800, 800), "800"},
		{number(1e6), "1000000"},
	} {
		if tt.got != tt.want {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}
}

func TestTraitsPage(t *testing.T) {
	db := memoryDB(t,
		`CREATE TABLE tfix_character_trait (id_character_trait INTEGER, fi_opposite_trait INTEGER,
			ds_character_trait_name TEXT, ds_character_trait_name_german TEXT, dm_effect_information TEXT)`,
		`INSERT INTO tfix_character_trait VALUES (0, 0, 'no trait', 'kein Merkmal', ''),
			(1, 2, 'brave', 'tapfer', 'will not be intimidated'),
			(2, 1, 'fainthearted', 'feige', 'will acheive little')`,
	)
	var s summary
	src := &sources{db: db, sum: &s, tables: map[string]*table{}, corrections: Corrections{
		Tables: map[string]map[string]RowCorrection{"tfix_character_trait": {"2": {
			Replace: []FieldReplacement{{Column: "dm_effect_information", Find: "acheive", With: "achieve", Reason: "typo"}},
		}}},
	}}
	page, err := src.traitsPage()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\nweight: 160\n",
		"<!-- correction: tfix_character_trait 2: typo -->\n",
		"| brave | tapfer | fainthearted | Will not be intimidated. |\n",
		"| fainthearted | feige | brave | Will achieve little. |\n",
		`{{< relref "/handbook/explanation/characters.md#personality-traits-morality-and-faith" >}}`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "no trait") {
		t.Errorf("page lists the empty trait 0")
	}
	if m := plainLink.FindString(page); m != "" {
		t.Errorf("page has a plain link %s", m)
	}
}

func TestLoadDropsDamagedText(t *testing.T) {
	db := memoryDB(t,
		`CREATE TABLE tkey_language (id_language INTEGER, ds_language_name TEXT)`,
		"INSERT INTO tkey_language VALUES (1, 'Akh' || char(0) || 'ian')",
	)
	var s summary
	src := &sources{db: db, sum: &s, tables: map[string]*table{}}
	tb, err := src.load("tkey_language", "id_language", "id_language")
	if err != nil {
		t.Fatal(err)
	}
	if got := tb.nameOf(1, "ds_language_name"); got != "" {
		t.Errorf("damaged name kept: %q", got)
	}
	if len(s.Lost) != 1 {
		t.Errorf("lost = %q, want one entry", s.Lost)
	}
}
