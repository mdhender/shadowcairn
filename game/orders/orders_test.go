package orders

import (
	"errors"
	"strings"
	"testing"

	"app/game/calendar"
)

// definitions is a slice of the legacy order tables: enough of the language
// for these tests.
var definitions = Definitions{
	Orders: []Order{
		{Code: "BMYS", CodeDE: "BMYS", Name: "begin_Mys", NameDE: "beginne_Mys", Kind: CompilerControl, Routine: "Get_Compiling_Player"},
		{Code: "EMYS", CodeDE: "EMYS", Name: "end_Mys", NameDE: "beende_Mys", Kind: CompilerControl},
		{Code: "IF", CodeDE: "WENN", Name: "if", NameDE: "wenn", Kind: CompilerControl, Routine: "If"},
		{Code: "THEN", CodeDE: "DANN", Name: "then", NameDE: "dann", Kind: CompilerControl, Routine: "Then"},
		{Code: "AND", CodeDE: "UND", Name: "and", NameDE: "und", Kind: CompilerControl, Routine: "And"},
		{Code: "OR", CodeDE: "ODER", Name: "or", NameDE: "oder", Kind: CompilerControl, Routine: "Or"},
		{Code: "NOT", CodeDE: "NCHT", Name: "not", NameDE: "nicht", Kind: CompilerControl, Routine: "Not"},
		{Code: "XOR", CodeDE: "ENOD", Name: "xor", NameDE: "entweder_oder", Kind: CompilerControl, Routine: "xor"},
		{Code: "SD", CodeDE: "SD", Name: "set_date", NameDE: "setze_Datum", Kind: CompilerControl, Routine: "myr_Set_Date", LineCost: 0.1},
		{Code: "SU", CodeDE: "SDR", Name: "set_urgency", NameDE: "setze_Dringlichkeit", Kind: CompilerControl, Routine: "myr_Set_Urgency", LineCost: 1},
		{Code: "ORSU", CodeDE: "BEER", Name: "order_successful", NameDE: "Befehl_erfolgreich", Kind: Expression, Routine: "myr_ORder_SUccessful"},
		{Code: "HASI", CodeDE: "HATG", Name: "has_item", NameDE: "hat_Gegenstand", Kind: Expression, Routine: "myr_HAS_Item", LineCost: 1, HasExecutor: true},
		{Code: "EXAH", CodeDE: "UTST", Name: "examine_habitation", NameDE: "untersuche_Stadt", Kind: CharacterAction, Routine: "myr_EXAmine_Habitation", LineCost: 1, HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true},
		{Code: "CHAT", CodeDE: "REDE", Name: "chat", NameDE: "rede_mit", Kind: CharacterAction, Routine: "myr_CHAT", LineCost: 1, HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true},
		{Code: "ODDJ", CodeDE: "ARBT", Name: "odd_jobs", NameDE: "Gelegenheitsarbeiten", Kind: CharacterAction, Routine: "myr_ODD_Jobs", LineCost: 1, HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true},
		{Code: "ESC", CodeDE: "ENTK", Name: "escape", NameDE: "entkomme", Kind: CharacterAction, Routine: "myr_ESCape", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		{Code: "VTAV", CodeDE: "BTAV", Name: "visit_taverns", NameDE: "besuche_Tavernen", Kind: CharacterAction, Routine: "myr_Visit_TAVerns", LineCost: 1, HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true},
		{Code: "REST", CodeDE: "RUHE", Name: "rest", NameDE: "ruhe", Kind: CharacterAction, Routine: "myr_REST", LineCost: 1, HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true},
		{Code: "MOV", CodeDE: "BEW", Name: "move", NameDE: "bewege", Kind: CharacterAction, Routine: "myr_MOVe", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		{Code: "EXDU", CodeDE: "ERVE", Name: "explore_dungeon", NameDE: "erforsche_Verlies", Kind: CharacterAction, Routine: "myr_EXplore_Dungeon", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		{Code: "BUY", CodeDE: "KAUF", Name: "buy", NameDE: "kaufe", Kind: CharacterAction, Routine: "myr_BUY", LineCost: 1, HasDate: true, HasRetries: true, HasRepeats: true, HasExecutor: true},
		{Code: "JOGR", CodeDE: "TGRU", Name: "join_group", NameDE: "trete_Gruppe_bei", Kind: OrganizationalAction, Routine: "myr_JOin_GRoup", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		{Code: "REAO", CodeDE: "WIAB", Name: "revoke_all_orders", NameDE: "widerrufe_alle_Befehle", Kind: OrganizationalAction, Routine: "myr_REvoke_All_Orders", LineCost: 1, HasDate: true, HasRetries: true},
		{Code: "REOR", CodeDE: "WIBE", Name: "revoke_orders", NameDE: "widerrufe_Befehl", Kind: OrganizationalAction, Routine: "myr_REvoke_Orders", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		{Code: "CWAR", CodeDE: "ESTB", Name: "create_warrant", NameDE: "erstelle_Steckbrief", Kind: CharacterAction, LineCost: 1},
	},
	Synonyms:  []Synonym{{Name: "visit_tavern", Code: "VTAV"}},
	Constants: []Constant{{"YES", "JA", "True"}, {"NO", "NEIN", "False"}, {"ALL", "ALLES", "-1"}},
	ObjectTypes: []ObjectType{
		{ID: 5, Letters: "b", LettersDE: "gd"}, {ID: 6, Letters: "c", LettersDE: "c"},
		{ID: 12, Letters: "g", LettersDE: "g"}, {ID: 13, Letters: "h", LettersDE: "s"},
	},
}

var mysticora = calendar.Calendar{
	Months: []calendar.Month{
		{Name: "Frost moon", NameDE: "Frostmond", Days: 30}, {Name: "Snow moon", NameDE: "Schneemond", Days: 30}, {Name: "Ice moon", NameDE: "Eismond", Days: 30},
		{Name: "Seed moon", NameDE: "Saatmond", Days: 30}, {Name: "Flower moon", NameDE: "Blütenmond", Days: 30}, {Name: "Tree moon", NameDE: "Baummond", Days: 30},
		{Name: "Unicorn moon", NameDE: "Einhornmond", Days: 30}, {Name: "Lion moon", NameDE: "Löwenmond", Days: 30}, {Name: "Dragon moon", NameDE: "Drachenmond", Days: 30},
		{Name: "Harvest moon", NameDE: "Erntemond", Days: 30}, {Name: "Redleaf moon", NameDE: "Rotblattmond", Days: 30}, {Name: "Storm moon", NameDE: "Sturmmond", Days: 30},
		{Name: "Darkday", NameDE: "Dunkeltag", Days: 1},
	},
	StartDay:  1,
	StartYear: 501,
}

func newCompiler(t *testing.T) *Compiler {
	t.Helper()
	cat, err := NewCatalog(definitions)
	if err != nil {
		t.Fatal(err)
	}
	return &Compiler{Catalog: cat, Calendar: mysticora}
}

func compile(t *testing.T, pos Position, lines ...string) *Result {
	t.Helper()
	c := newCompiler(t)
	text := "begin_Mys(10,5,\"Player\",5,\"pw\")\n" + strings.Join(lines, "\n") + "\nend_Mys()\n"
	m, err := c.Catalog.ReadMove(text)
	if err != nil {
		t.Fatal(err)
	}
	return c.Compile(m, pos)
}

// The legacy database kept the compilation report of a German player's move
// from game 10. Compiling the same move reproduces it, apart from two changes
// made to the compiler after that report was written: unquoted text such as NO
// is shown quoted, and the password is masked with *** rather than ???.
func TestGermanReportMatchesLegacy(t *testing.T) {
	c := newCompiler(t)
	m, err := c.Catalog.ReadMove(`Hallo Spielleiter, hier ist mein Zug.

beginne_Mys(10,5,"Kai Rosenthal",5,"geheim",1)
set_date(1)
examine_habitation(,,,93003,"Nywhoghwic")
chat(,,,"Gwynna",0,0,NO,YES,"Schatz")
odd_jobs(,,,"Gwynna",1,YES,NO)
if Imprisoned("Gwynna") then escape(,3,"Gwynna")
visit_taverns(,,,93003)
rest(,,,93003)
set_date(3)
move(,,93003,2,7)
explore_dungeon(,,93003)
set_date(4)
move(,,93003,2,3)
beende_Mys()
`)
	if err != nil {
		t.Fatal(err)
	}
	if m.Header != (Header{Game: 10, Position: 5, Name: "Kai Rosenthal", Account: 5, Password: "geheim", CompileAfter: 1}) {
		t.Errorf("header = %+v", m.Header)
	}
	r := c.Compile(m, Position{German: true, Today: 2, SyntaxErrorSize: 0.1})
	want := `------------------------------------------------------------------------------------------
              +++ Resultate der Befehlskompilierung am 02-Frostmond-501 +++
000: beginne_Mys(10,5,"Kai Rosenthal",5,"***",1)
     OK Standarddatum=02-Frostmond-501
001: setze_Datum(1)
     OK Ergebnis=3; Befehlsanzahl=0,10
002: untersuche_Stadt(,,,93003,"Nywhoghwic")                       OK; Befehlsanzahl=1
003: rede_mit(,,,"Gwynna",0,0,"NO","YES","Schatz")                 OK; Befehlsanzahl=1
004: Gelegenheitsarbeiten(,,,"Gwynna",1,"YES","NO")                OK; Befehlsanzahl=1
     Zeile wurde nicht kompiliert wegen Syntaxfehler in Bedingung für Befehlszeile: unbekannter Befehl mit Namen 'Imprisoned'
005: Wenn Imprisoned("Gwynna") dann entkomme(,3,"Gwynna")
     Syntaxfehler in Bedingung für Befehlszeile: unbekannter Befehl mit Namen 'Imprisoned'
006: besuche_Tavernen(,,,93003)                                    OK; Befehlsanzahl=1
007: ruhe(,,,93003)                                                OK; Befehlsanzahl=1
008: setze_Datum(3)
     OK Ergebnis=6; Befehlsanzahl=0,10
009: bewege(,,93003,2,7)                                           OK; Befehlsanzahl=1
010: erforsche_Verlies(,,93003)                                    OK; Befehlsanzahl=1
011: setze_Datum(4)
     OK Ergebnis=10; Befehlsanzahl=0,10
012: bewege(,,93003,2,3)                                           OK; Befehlsanzahl=1
013: beende_Mys()                                                  OK
---------------------------------------------
Anzahl der Syntaxfehler = 1, zählen als 0,10 Befehle für Rechnungszwecke.
Die Gesamtmenge der erfolgreich kompilierten Zeilen zählen als 8,30 Befehle für Rechnungszwecke.
Gesamtsumme der Befehle für Rechnungszwecke = 8,40
`
	if got := r.ReportText(true); got != want {
		t.Errorf("report:\n%s\nwant:\n%s", got, want)
	}
	if len(r.Orders) != 8 || r.SyntaxErrors != 1 || r.Billed < 8.39 || r.Billed > 8.41 {
		t.Errorf("orders = %d, syntax errors = %d, billed = %v", len(r.Orders), r.SyntaxErrors, r.Billed)
	}
	mov := r.Orders[5]
	if mov.Code != "MOV" || mov.Day != 6 || mov.Order != "MOV(Null, Null, 93003, 2, 7)" || mov.FirstRuntimeParam != 2 {
		t.Errorf("move = %+v", mov)
	}
}

func TestReadMove(t *testing.T) {
	c := newCompiler(t)
	m, err := c.Catalog.ReadMove("junk before\r\nbegin_mys(10, 7, \"Mat\", 7, \"pw\", \"3-Frost-501\")  trailing\r\n" +
		"\r\n" +
		"rest(\"c#1\") ; a comment\r\n" +
		"; only a comment\r\n" +
		"move(\"c#1\",\r\n" +
		"  \"8\")\r\n" +
		"move(\"c#1\", \"12_\r\n" +
		"34\")\r\n" +
		"end_mys()\r\nrest(\"c#2\")\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if m.Header.CompileOn != "3-Frost-501" || m.Header.Game != 10 || m.Header.Name != "Mat" {
		t.Errorf("header = %+v", m.Header)
	}
	want := []Line{{1, `rest("c#1")`}, {3, `move("c#1", "8")`}, {5, `move("c#1", "1234")`}}
	if len(m.Lines) != len(want) {
		t.Fatalf("lines = %+v", m.Lines)
	}
	for i := range want {
		if m.Lines[i] != want[i] {
			t.Errorf("line %d = %+v, want %+v", i, m.Lines[i], want[i])
		}
	}
	if m.End != 6 {
		t.Errorf("end line = %d, want 6", m.End)
	}

	if _, err := c.Catalog.ReadMove("rest(\"c#1\")\nend_Mys()"); !errors.Is(err, ErrNoBegin) {
		t.Errorf("no begin: err = %v", err)
	}
	if _, err := c.Catalog.ReadMove("begin_Mys(mygame,1,\"n\",1,\"pw\")"); !errors.Is(err, ErrHeader) {
		t.Errorf("bad header: err = %v", err)
	}
}

func TestCompiletimeParameters(t *testing.T) {
	r := compile(t, Position{Today: 2, Retries: 40, Urgent: true},
		`examine_habitation("mycharacter")`, // no date: runtime parameters start at once
		`examine_habitation(,,2,"c#7")`,     // two repeats bill three orders
		`move("5-Frost-501", 3, "c#7", 8)`,  // absolute date
		`move(1, , "c#7", 8)`,               // a day after the default date
		`set_date("10-Frost-501")`,
		`move(, 99, g#3, 13557713)`, // retries capped; unquoted text quoted
		`buy("c#33", 2.5, 2, 4, 3, 124, 5)`,
		`join group ("c#123", "The Rat Pack", $No, $No)`, // order name with a space
		`set_urgency($NO)`,
		`visit_tavern(c#7)`, // a synonym
		`revoke_all_orders()`,
	)
	if r.SyntaxErrors != 0 {
		t.Fatalf("syntax errors:\n%s", r.ReportText(false))
	}
	want := []struct {
		order                 string
		day, retries, repeats int
		first                 int
		urgent                bool
		cost                  float64
	}{
		{`EXAH("mycharacter")`, 2, 30, 0, 0, true, 1},
		{`EXAH(Null, Null, 2, "c#7")`, 2, 30, 2, 3, true, 3},
		{`MOV("5-Frost-501", 3, "c#7", 8)`, 5, 3, 0, 2, true, 1},
		{`MOV(1, Null, "c#7", 8)`, 3, 30, 0, 2, true, 1},
		{`MOV(Null, 99, "g#3", 13557713)`, 10, 30, 0, 2, true, 1},
		{`BUY("c#33", 2.5, 2, 4, 3, 124, 5)`, 10, 30, 0, 0, true, 1},
		{`JOGR("c#123", "The Rat Pack", False, False)`, 10, 30, 0, 0, true, 1},
		{`VTAV("c#7")`, 10, 30, 0, 0, false, 1},
		{`REAO()`, 10, 30, 0, 2, false, 1},
	}
	if len(r.Orders) != len(want) {
		t.Fatalf("got %d orders, want %d", len(r.Orders), len(want))
	}
	for i, w := range want {
		o := r.Orders[i]
		if o.Order != w.order || o.Day != w.day || o.Retries != w.retries || o.Repeats != w.repeats ||
			o.FirstRuntimeParam != w.first || o.Urgent != w.urgent || o.Cost != w.cost {
			t.Errorf("order %d = %s day %d retries %d repeats %d first %d urgent %v cost %v; want %+v",
				i, o.Order, o.Day, o.Retries, o.Repeats, o.FirstRuntimeParam, o.Urgent, o.Cost, w)
		}
		if o.ID != i+1 {
			t.Errorf("order %d has ID %d", i, o.ID)
		}
	}
	if !strings.Contains(r.ReportText(false), `008: join_group ("c#123", "The Rat Pack", $No, $No)`) {
		t.Errorf("report does not show the order name corrected:\n%s", r.ReportText(false))
	}
}

func TestConditions(t *testing.T) {
	r := compile(t, Position{Today: 1},
		`if has_item("c#123", 124)=0 then buy("c#123", 1, 124)`,
		`if not has_item(c#1, 5) > 2 and has_item(c#2, 5) >= 50% then move("c#1", 8)`,
		`if 1 = 1 then move("c#1", 8)`, // a condition must call an order
	)
	if len(r.Orders) != 2 {
		t.Fatalf("orders:\n%s", r.ReportText(false))
	}
	if o := r.Orders[0]; o.Condition != `HASI("c#123", 124) = 0` || o.Order != `BUY("c#123", 1, 124)` || o.Cost != 2 {
		t.Errorf("order 0 = %+v", o)
	}
	if o := r.Orders[1]; o.Condition != `(Not (HASI("c#1", 5) > 2)) And (HASI("c#2", 5) >= (50 / 100))` {
		t.Errorf("condition = %s", o.Condition)
	}
	if r.SyntaxErrors != 1 || !strings.Contains(r.ReportText(false), "003: If 1 = 1 then move(\"c#1\", 8)\n     syntax error in order line conditional\n") {
		t.Errorf("report:\n%s", r.ReportText(false))
	}
}

func TestSyntaxErrors(t *testing.T) {
	for line, want := range map[string]string{
		`switch_toggle("c#1")`:             "syntax error: unknown order named 'switch_toggle'",
		`move("c#1", $MAYBE)`:              "syntax error: unknown order constant",
		`move("c#1", 8) and rest("c#1")`:   "syntax error in order parameters: only one action order is allowed per line",
		`rest(,,,)`:                        "syntax error in order parameters: The player order 'rest' needs a proper name or id for the 4th parameter in order to determine its executor.",
		`move("c#0", 8)`:                   "syntax error in order parameters",
		`move("x#1", 8)`:                   "syntax error in order parameters",
		`move("31-Frost-501", 1, "c#1")`:   "syntax error in order parameters: wrong date number or format",
		`set_date("40-Frost-501")`:         "syntax error in expression parameters",
		`has_item("c#1")`:                  "syntax error: unknown or no order called",
		`dissolve_group("The Rat Pack)`:    "syntax error: unknown or no order called",
		`("hello world")`:                  "syntax error: unknown or no order called",
		`create_warrant("c#1", "r#1")`:     "syntax error: unknown or no order called",
		`if has_item("c#1",2) move("c#1")`: "syntax error: unknown or no order called",
	} {
		r := compile(t, Position{Today: 1}, line)
		if r.SyntaxErrors != 1 || len(r.Orders) != 0 || !strings.Contains(r.ReportText(false), want) || !strings.Contains(r.ReportText(false), "001: "+line) {
			t.Errorf("%s: want %q in report:\n%s", line, want, r.ReportText(false))
		}
	}
}

func TestTags(t *testing.T) {
	r := compile(t, Position{Today: 1},
		`if order_successful(later) then rest("c#1")`, // forward reference: second pass
		`first: move("c#1", 8)`,
		`if order_successful("first") then second: rest("c#1")`,
		`later: move("c#1", 9)`,
		`first: move("c#1", 7)`,                         // duplicate label
		`if order_successful(nowhere) then rest("c#1")`, // never defined
	)
	report := r.ReportText(false)
	for _, want := range []string{
		"001: If order_successful(\"later\") then rest(\"c#1\")\n     OK; waiting for 2nd pass",
		"002: move(\"c#1\", 8)\n     OK; no. of orders=1; tag recorded (first)",
		"     OK; no. of orders=1; tag recorded (second)",
		"     OK; no. of orders=1; duplicate tag found - not recorded",
		"\nStarting 2nd compilation pass:\n001: (see line in 1st pass)                                        OK; no. of orders=1\n",
		"006: (see line in 1st pass)\n     syntax error: tag (nowhere) not found\n2nd compilation pass done.\n\n007: end_Mys()",
		"Number of syntax errors = 1,",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("report lacks %q:\n%s", want, report)
		}
	}
	got := map[int]string{}
	for _, o := range r.Orders {
		got[o.ID] = o.Condition + " -> " + o.Order
	}
	want := map[int]string{
		1: `ORSU(4) -> REST("c#1")`,
		2: ` -> MOV("c#1", 8)`,
		3: `ORSU(2) -> REST("c#1")`,
		4: ` -> MOV("c#1", 9)`,
		5: ` -> MOV("c#1", 7)`,
	}
	if len(got) != len(want) {
		t.Fatalf("orders = %v", got)
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("order %d = %q, want %q", id, got[id], w)
		}
	}
	if r.OrderCount != 5 {
		t.Errorf("order count = %v", r.OrderCount)
	}
}

func TestEnglishPlayerUsesGermanNames(t *testing.T) {
	r := compile(t, Position{Today: 1}, `bewege("c#1", 8)`, `wenn hat_Gegenstand(c#1, 2) > 0 dann ruhe(c#1)`)
	if r.SyntaxErrors != 0 || len(r.Orders) != 2 || r.Orders[1].Condition != `HASI("c#1", 2) > 0` {
		t.Errorf("report:\n%s", r.ReportText(false))
	}
	if !strings.Contains(r.ReportText(false), "002: If has_item(\"c#1\", 2) > 0 then rest(\"c#1\")") {
		t.Errorf("report:\n%s", r.ReportText(false))
	}
}

func TestNumberOnlyCalculationsReadAsLegacy(t *testing.T) {
	r := compile(t, Position{Today: 1},
		`buy("c#33", , , , 3, 124, 10*2)`,
		`buy("c#33", , , , 3, 124, (10*2))`, // the legacy compiler quoted inside parentheses too
		`buy("c#33", , , , 3, 124, (5))`,
		`buy("c#33", , , , 3, 124, five)`, // Val reads 0, and the maximum price may not be 0
	)
	if r.SyntaxErrors != 1 || !strings.Contains(r.ReportText(false), "004: buy(\"c#33\", , , , 3, 124, \"five\")\n     syntax error in order parameters") {
		t.Fatalf("want only the last line rejected:\n%s", r.ReportText(false))
	}
	want := []string{
		`BUY("c#33", Null, Null, Null, 3, 124, "10*2")`,
		`BUY("c#33", Null, Null, Null, 3, 124, "10*2")`,
		`BUY("c#33", Null, Null, Null, 3, 124, 5)`,
	}
	for i, w := range want {
		if got := r.Orders[i].Order; got != w {
			t.Errorf("order %d = %s, want %s", i+1, got, w)
		}
	}
	if !strings.Contains(r.ReportText(false), `002: buy("c#33", , , , 3, 124, ("10*2"))`) {
		t.Errorf("report does not show the quoted calculation:\n%s", r.ReportText(false))
	}

	// Number parameters read text with Val, which stops at the first character
	// that is not part of a number and ignores blanks.
	for text, want := range map[string]float64{"10*2": 10, "5 tons": 5, "1 2": 12, "-3.5e1x": -35, "2d2": 200, "five": 0} {
		if got := StringValue(text).Float64(); got != want {
			t.Errorf("StringValue(%q).Float64() = %v, want %v", text, got, want)
		}
	}
	if got := StringValue("3.5 days").Int64(); got != 4 {
		t.Errorf(`StringValue("3.5 days").Int64() = %d, want 4 (CLng rounds half to even)`, got)
	}
}
