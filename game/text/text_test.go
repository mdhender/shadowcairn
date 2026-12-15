package text

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"app/game/random"
	_ "modernc.org/sqlite"
)

func TestGrammarArticlesAndPronouns(t *testing.T) {
	// German definite articles across all genders, cases, and plural.
	cases := []struct {
		gender   Gender
		c        Case
		singular bool
		wantDE   string
		wantEN   string
	}{
		{GenderMale, Nominative, true, "der", "the"},
		{GenderMale, Accusative, true, "den", "the"},
		{GenderMale, Dative, true, "dem", "the"},
		{GenderMale, Genitive, true, "des", "of the"},
		{GenderFemale, Nominative, true, "die", "the"},
		{GenderFemale, Dative, true, "der", "the"},
		{GenderNeuter, Nominative, true, "das", "the"},
		{GenderNeuter, Dative, true, "dem", "the"},
		{GenderMale, Nominative, false, "die", "the"},
		{GenderMale, Dative, false, "den", "the"},
		{GenderMale, Genitive, false, "der", "of the"},
	}
	for _, tc := range cases {
		if got := DefiniteArticle(German, tc.gender, tc.c, tc.singular); got != tc.wantDE {
			t.Errorf("DefiniteArticle(DE, %d, %d, %v) = %q, want %q", tc.gender, tc.c, tc.singular, got, tc.wantDE)
		}
		if got := DefiniteArticle(English, tc.gender, tc.c, tc.singular); got != tc.wantEN {
			t.Errorf("DefiniteArticle(EN, %d, %d, %v) = %q, want %q", tc.gender, tc.c, tc.singular, got, tc.wantEN)
		}
	}

	// Indefinite articles: English a/an + genitive; German gender/case.
	if got := IndefiniteArticle(English, GenderNeuter, Nominative, "apple"); got != "an" {
		t.Errorf("IndefiniteArticle(EN, apple) = %q, want an", got)
	}
	if got := IndefiniteArticle(English, GenderNeuter, Genitive, "elf"); got != "of an" {
		t.Errorf("IndefiniteArticle(EN, gen, elf) = %q, want 'of an'", got)
	}
	if got := IndefiniteArticle(English, GenderNeuter, Nominative, "sword"); got != "a" {
		t.Errorf("IndefiniteArticle(EN, sword) = %q, want a", got)
	}
	if got := IndefiniteArticle(German, GenderMale, Accusative, ""); got != "einen" {
		t.Errorf("IndefiniteArticle(DE, M, Acc) = %q, want einen", got)
	}
	if got := IndefiniteArticle(German, GenderFemale, Dative, ""); got != "einer" {
		t.Errorf("IndefiniteArticle(DE, F, Dat) = %q, want einer", got)
	}

	// Possessive pronouns (German agreement with possessed noun).
	if got := PossessivePronoun(German, GenderMale, Accusative, true, GenderMale, true); got != "seinen" {
		t.Errorf("PossessivePronoun(DE, M, Acc, M) = %q, want seinen", got)
	}
	if got := PossessivePronoun(German, GenderMale, Accusative, true, GenderNeuter, true); got != "sein" {
		t.Errorf("PossessivePronoun(DE, M, Acc, N) = %q, want sein", got)
	}
	if got := PossessivePronoun(German, GenderFemale, Dative, true, GenderFemale, true); got != "ihrer" {
		t.Errorf("PossessivePronoun(DE, F, Dat, F) = %q, want ihrer", got)
	}
	if got := PossessivePronoun(English, GenderMale, Nominative, true, GenderNeuter, true); got != "his" {
		t.Errorf("PossessivePronoun(EN, M) = %q, want his", got)
	}

	// German adjective postfixes.
	if got := AdjectivePostfixGerman(GenderMale, Nominative, true, true, false); got != "er" {
		t.Errorf("AdjectivePostfixGerman(M, Nom, indef) = %q, want er", got)
	}
	if got := AdjectivePostfixGerman(GenderMale, Nominative, true, true, true); got != "e" {
		t.Errorf("AdjectivePostfixGerman(M, Nom, def) = %q, want e", got)
	}
	if got := AdjectivePostfixGerman(GenderNeuter, Accusative, true, true, false); got != "es" {
		t.Errorf("AdjectivePostfixGerman(N, Acc, indef) = %q, want es", got)
	}
	if got := AdjectivePostfixGerman(GenderFemale, Genitive, false, false, false); got != "er" {
		t.Errorf("AdjectivePostfixGerman(F, Gen, plural, no def) = %q, want er", got)
	}
}

func TestPossessiveFormOfNoun(t *testing.T) {
	cases := []struct {
		noun string
		lang Lang
		want string
	}{
		{"Richard", English, "Richard's"},
		{"Marcus", English, "Marcus'"},
		{"Richard (#5)", English, "Richard's (#5)"},
		{"Richard", German, "Richards"},
		{"Max", German, "Maxes"},
		{"Hans (Nr. 12)", German, "Hanses (Nr. 12)"},
	}
	for _, tc := range cases {
		if got := PossessiveFormOfNoun(tc.noun, tc.lang); got != tc.want {
			t.Errorf("PossessiveFormOfNoun(%q, %s) = %q, want %q", tc.noun, tc.lang, got, tc.want)
		}
	}
}

func TestFormattingAndNumbers(t *testing.T) {
	if got := FormatNumber(12345.67, English, 2, true); got != "12,345.67" {
		t.Errorf("FormatNumber EN = %q", got)
	}
	if got := FormatNumber(12345.67, German, 2, true); got != "12.345,67" {
		t.Errorf("FormatNumber DE = %q", got)
	}
	if got := NumberDescription(0, English, "", ""); got != "no" {
		t.Errorf("NumberDescription(0, EN) = %q", got)
	}
	if got := NumberDescription(0, German, "", ""); got != "kein" {
		t.Errorf("NumberDescription(0, DE) = %q", got)
	}
	if got := NumberDescription(5, German, "", ""); got != "fünf" {
		t.Errorf("NumberDescription(5, DE) = %q", got)
	}
	if got := NumberDescription(1.5, English, "", ""); got != "1 1/2" {
		t.Errorf("NumberDescription(1.5, EN) = %q, want '1 1/2'", got)
	}
	if got := OrdinalityAppend(16, English); got != "th" {
		t.Errorf("OrdinalityAppend(16, EN) = %q, want th", got)
	}
	if got := OrdinalityAppend(21, English); got != "st" {
		t.Errorf("OrdinalityAppend(21, EN) = %q, want st", got)
	}
	if got := OrdinalityAppend(16, German); got != "." {
		t.Errorf("OrdinalityAppend(16, DE) = %q, want .", got)
	}
	if got := Capitalize("überrascht"); got != "Überrascht" {
		t.Errorf("Capitalize umlaut = %q", got)
	}
	if got := Convert7BitUmlauts("f=FCr gro=DFe H=E4user =A71"); got != "für große Häuser §1" {
		t.Errorf("Convert7BitUmlauts = %q", got)
	}
}

func TestNameListAndLevels(t *testing.T) {
	var nl NameList
	nl.Add(New("sword", "Schwert"), 1)
	nl.Add(New("shield", "Schild"), 2)
	nl.Add(New("sword", "Schwert"), 1)
	nl.Add(New("bow", "Bogen"), 1)

	if got := nl.Output(English); got != "two sword, two shield and bow" {
		t.Errorf("NameList EN = %q", got)
	}
	if got := nl.Output(German); got != "zwei Schwert, zwei Schild und Bogen" {
		t.Errorf("NameList DE = %q", got)
	}

	lvl := LevelsAsStandardText(6, LevelsBadToGood, 1, 6, 5)
	if lvl.EN != "quite good" || lvl.DE != "sehr gut" {
		t.Errorf("LevelsAsStandardText(6) = %+v", lvl)
	}
	lvlMid := LevelsAsStandardText(3.5, LevelsBadToGood, 1, 6, 5)
	if lvlMid.EN != "medium" || lvlMid.DE != "mittelmäßig" {
		t.Errorf("LevelsAsStandardText(3.5) = %+v", lvlMid)
	}
}

func TestTemplateExpansionAgainstLegacyTemplates(t *testing.T) {
	// Real template #5007 from data/myr_nm_2008.sqlite (tkey_text).
	tmpl := TextList{
		EN: "And thus <#1> mentally went through the family relations and came to the following result: <#1> would be in <#3><#4> place of succession. Before <#5> would <#6> only <#7>.",
		DE: "Und so ging <#1> im Kopf nochmal <#2> Familienverhältnisse durch und kam schließlich zu folgendem Ergebnis: <#1> selber kam an <#3><#4> Stelle der Erbfolge. Vor <#5> <#6> nur noch <#7>.",
	}
	filled := FillTemplateList(tmpl, nil,
		[]any{"Jurg", "", 2, OrdinalityAppend(2, English), "him", "stand", "Lord Blackhorse"},
		[]any{"Jurg", "seine", 2, OrdinalityAppend(2, German), "ihm", "stünde", "Lord Blackhorse"},
	)
	wantEN := "And thus Jurg mentally went through the family relations and came to the following result: Jurg would be in 2nd place of succession. Before him would stand only Lord Blackhorse."
	wantDE := "Und so ging Jurg im Kopf nochmal seine Familienverhältnisse durch und kam schließlich zu folgendem Ergebnis: Jurg selber kam an 2. Stelle der Erbfolge. Vor ihm stünde nur noch Lord Blackhorse."
	if filled.EN != wantEN {
		t.Errorf("EN mismatch:\ngot:  %q\nwant: %q", filled.EN, wantEN)
	}
	if filled.DE != wantDE {
		t.Errorf("DE mismatch:\ngot:  %q\nwant: %q", filled.DE, wantDE)
	}

	// Special templates: money, possessive, ID, numeric selection, and fixed random <#R1>.
	opts := &TemplateOptions{RNG: random.NewSeeded(1)}
	sEN := FillTemplate(
		`<#1+POSSESSIVE> purse <#2+ID> holds <#3+MONEY>. <#R1 "Bright", "Dark"> sky, <#R1 "bright", "dark"> mood. <#4 small, medium, large>.`,
		English, opts, "Richard", 42, 5, 2,
	)
	if sEN == "" || sEN[:10] != "Richard's " {
		t.Errorf("unexpected special template EN: %q", sEN)
	}
	if got := FillTemplate("<#1+ID> paid <#2+MONEY>.", German, nil, 93011, 1); got != "(Nr. 93011) paid 1 Schilling." {
		t.Errorf("special template DE = %q", got)
	}
}

func TestLoadCatalogFromAppDB(t *testing.T) {
	dbPath := filepath.Join("..", "..", "storage", "database.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("application database not present")
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cat, err := LoadCatalog(context.Background(), db, 10)
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	if cat.Len() < 100 {
		t.Fatalf("expected legacy texts for game 10, got %d", cat.Len())
	}
	tl, ok := cat.Get(5007)
	if !ok || tl.EN == "" || tl.DE == "" {
		t.Fatalf("expected bilingual text #5007, got ok=%v %+v", ok, tl)
	}
}
