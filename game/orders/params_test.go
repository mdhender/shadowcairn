package orders

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"
	_ "modernc.org/sqlite"
)

func TestPerOrderParameterChecks(t *testing.T) {
	fullDefs := definitions
	fullDefs.Orders = append(fullDefs.Orders,
		Order{Code: "EQUP", CodeDE: "AUSR", Name: "equip", NameDE: "ausruesten", Kind: CharacterAction, Routine: "myr_EQUiP", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		Order{Code: "TACT", CodeDE: "TAKT", Name: "set_tactic", NameDE: "setze_Taktik", Kind: OrganizationalAction, Routine: "myr_set_TACTic", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		Order{Code: "SWPG", CodeDE: "WOG", Name: "switch_parent_group", NameDE: "wechsle_Obergruppe", Kind: OrganizationalAction, Routine: "myr_SWitch_Parent_Group", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		Order{Code: "SETC", CodeDE: "SETC", Name: "set_character_parameter", NameDE: "setze_Charakterparameter", Kind: OrganizationalAction, Routine: "myr_SET_Character_parameter", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		Order{Code: "DITM", CodeDE: "ZGEG", Name: "destroy_item", NameDE: "zerstoere_Gegenstand", Kind: CharacterAction, Routine: "myr_Destroy_ITeM", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		Order{Code: "CASP", CodeDE: "ZAUB", Name: "cast_spell", NameDE: "zaubere", Kind: CharacterAction, Routine: "myr_CASt_sPell", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		Order{Code: "CAIS", CodeDE: "ZGEG2", Name: "cast_item_spell", NameDE: "zaubere_Gegenstand", Kind: CharacterAction, Routine: "myr_CAst_Item_Spell", LineCost: 1, HasDate: true, HasRetries: true, HasExecutor: true},
		Order{Code: "LIST", CodeDE: "LIST", Name: "list", NameDE: "Liste", Kind: CompilerControl, Routine: "Array"},
	)
	fullDefs.ObjectTypes = append(fullDefs.ObjectTypes, ObjectType{ID: 15, Letters: "i", LettersDE: "g"})
	cat, err := NewCatalog(fullDefs)
	if err != nil {
		t.Fatal(err)
	}
	c := &Compiler{Catalog: cat, Calendar: mysticora}
	pos := Position{Today: 10}

	cases := []struct {
		name    string
		line    string
		wantOK  bool
	}{
		{"EQUP valid", `equip(,,"c#1",True,"i#10","i#20")`, true},
		{"EQUP missing required bool", `equip(,,"c#1")`, false},
		{"EQUP invalid bool", `equip(,,"c#1","notabool")`, false},
		{"TACT valid", `set_tactic(,,"c#1",2,"g#5",0,1,True,False)`, true},
		{"TACT missing required tactic", `set_tactic(,,"c#1")`, false},
		{"TACT negative tactic", `set_tactic(,,"c#1",-1)`, false},
		{"SWPG valid", `switch_parent_group(,,"g#1","g#2",True)`, true},
		{"SWPG missing required parent group", `switch_parent_group(,,"g#1")`, false},
		{"SETC valid pairs", `set_character_parameter(,,"c#1",3,50,4,"hello")`, true},
		{"SETC missing value in pair", `set_character_parameter(,,"c#1",3)`, false},
		{"SETC zero param type", `set_character_parameter(,,"c#1",0,10)`, false},
		{"BUY valid triple", `buy(,,,"c#1",2,"i#5",100,1,"i#6",50)`, true},
		{"BUY zero max price rejected", `buy(,,,"c#1",2,"i#5",0)`, false},
		{"BUY negative max price rejected", `buy(,,,"c#1",2,"i#5",-5)`, false},
		{"DITM valid", `destroy_item(,,"c#1",2,"i#5")`, true},
		{"DITM missing amount", `destroy_item(,,"c#1",,"i#5")`, false},
		{"MOV missing direction rejected", `move(,,"c#1")`, false},
		{"MOV negative speed rejected", `move(,,"c#1",2,-1)`, false},
		{"MOV valid", `move(,,"c#1",2,7)`, true},
		{"REAO valid dates", `revoke_all_orders(,,"15-Frost moon-501","10-Frost moon-501",True)`, true},
		{"REAO invalid date", `revoke_all_orders(,,"not-a-date")`, false},
		{"CASP simple targets", `cast_spell(,,"c#1","ABC",0,"c#2",1)`, true},
		{"CASP list targets and ingredients", `cast_spell(,,"c#1","ABC",0,list("c#2","c#3"),"i#9",list(2,"i#10"),50,False,True,1.0)`, true},
		{"CASP missing formula", `cast_spell(,,"c#1")`, false},
		{"CAIS list targets", `cast_item_spell(,,"c#1","i#5",list("c#2"),True)`, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := cat.ReadMove("begin_Mys(10,5,\"P\",5,\"pw\")\n" + tc.line + "\nend_Mys()\n")
			if err != nil {
				t.Fatalf("ReadMove: %v", err)
			}
			r := c.Compile(m, pos)
			gotOK := r.SyntaxErrors == 0 && len(r.Orders) == 1
			if gotOK != tc.wantOK {
				t.Errorf("line %s: gotOK=%v (errors=%d, orders=%d), want %v\nreport:\n%s",
					tc.line, gotOK, r.SyntaxErrors, len(r.Orders), tc.wantOK, r.ReportText(false))
			}
		})
	}
}

func TestMovesArchiveCompilation(t *testing.T) {
	dbPath := filepath.Join("..", "..", "storage", "database.sqlite")
	if _, err := os.Stat(dbPath); err != nil {
		t.Skip("storage/database.sqlite not present")
	}
	posRoot := filepath.Join("..", "..", "channing", "mysproj", "Games", "Game010", "Positions")
	if _, err := os.Stat(posRoot); err != nil {
		t.Skip("Moves_Archive not present")
	}
	var files []string
	_ = filepath.WalkDir(posRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.Contains(path, "Moves_Archive") && strings.EqualFold(filepath.Ext(path), ".txt") {
			files = append(files, path)
		}
		return nil
	})
	if len(files) == 0 {
		t.Skip("Moves_Archive not present")
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	cat, err := LoadCatalog(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	comp := &Compiler{Catalog: cat, Calendar: mysticora}

	var totalFiles, readOK, totalOrders, totalErrors int
	var errorSamples []string
	for _, f := range files {
		totalFiles++
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		decoded, err := charmap.Windows1252.NewDecoder().Bytes(raw)
		if err != nil {
			decoded = raw
		}
		m, err := cat.ReadMove(string(decoded))
		if err != nil {
			continue
		}
		readOK++
		german := strings.Contains(strings.ToLower(string(decoded)), "beginne_mys")
		res := comp.Compile(m, Position{German: german, Today: 171, SyntaxErrorSize: 0.1})
		totalOrders += len(res.Orders)
		totalErrors += res.SyntaxErrors
		if res.SyntaxErrors > 0 && len(errorSamples) < 15 {
			for _, line := range res.Report {
				en := line.English
				if strings.Contains(en, "syntax error") {
					errorSamples = append(errorSamples, filepath.Base(f)+": "+strings.TrimSpace(en))
					if len(errorSamples) >= 15 {
						break
					}
				}
			}
		}
	}

	t.Logf("Moves_Archive: %d files, %d readable moves, %d compiled orders, %d syntax errors",
		totalFiles, readOK, totalOrders, totalErrors)
	for _, s := range errorSamples {
		t.Logf("  sample error: %s", s)
	}
	if readOK < 90 {
		t.Fatalf("expected at least 90 readable moves in Moves_Archive, got %d", readOK)
	}
	if totalOrders == 0 {
		t.Fatal("expected compiled orders > 0")
	}
}
