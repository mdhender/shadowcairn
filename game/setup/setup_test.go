package setup_test

import (
	"context"
	"database/sql"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"app/game/setup"
)

func testCatalog() *setup.Catalog {
	human := map[string]float64{}
	for _, name := range setup.AttributeNames {
		human[name] = 3
	}
	return &setup.Catalog{
		Races:            []setup.Choice{{ID: 1, Name: "human"}},
		RaceStandards:    map[int]map[string]float64{1: human},
		Peoples:          []setup.Choice{{ID: 1, Name: "Thelarian", LanguageID: 7}},
		CharacterClasses: []setup.Choice{{ID: 5, Name: "priest", Priest: true}, {ID: 6, Name: "warrior"}},
		AgePhases:        []setup.Choice{{ID: 3, Name: "middle"}, {ID: 4, Name: "old", Cost: -5}},
		SocialClasses:    []setup.Choice{{ID: 1, Name: "bonded", Cost: -5}, {ID: 3, Name: "middle"}},
		Skills: []setup.Choice{
			{ID: setup.LiteracySkillID, Name: "literacy"},
			{ID: 30, Name: "alchemy", LiteracyNeeded: true},
			{ID: 31, Name: "swordsmanship"},
		},
		SkillRelations:     map[int]map[int]int{6: {31: setup.SkillRelationBasic, setup.LiteracySkillID: setup.SkillRelationRelated}},
		Traits:             []setup.Choice{{ID: 1, Name: "ambitious", Cost: 7, OppositeID: 2}, {ID: 2, Name: "lazy", Cost: -5, OppositeID: 1}},
		SpellSymbols:       []setup.Choice{{ID: 9, Name: "Ignis", Cost: 1.5, SkillID: 30}},
		Items:              []setup.Choice{{ID: 1, Name: "shilling", Cost: 1}, {ID: 4, Name: "iron", Cost: 90}},
		RaceSexes:          [][2]int{{1, 1}},
		RacePeoples:        [][2]int{{1, 1}},
		ClassSocialClasses: [][2]int{{6, 3}, {5, 1}},
	}
}

func testPosition() *setup.PositionDraft {
	attrs := func(changes map[string]float64) map[string]float64 {
		a := map[string]float64{}
		for _, name := range setup.AttributeNames {
			a[name] = 3
		}
		for k, v := range changes {
			a[k] = v
		}
		return a
	}
	return &setup.PositionDraft{
		Name:           "Oakbridge Company",
		MaxSetupPoints: 100,
		ReportFormats:  []string{"html"},
		Characters: []setup.CharacterDraft{
			{
				ID: 1, IsMain: true, FirstName: "Carian", UseFirstName: true,
				RaceID: 1, SexID: 1, PeopleID: 1, AgePhaseID: 4, CharacterClassID: 6, SocialClassID: 3, FaithID: 1,
				ClassLevel: 2,
				Attributes: attrs(map[string]float64{"charisma": 4.5, "strength": 2.5, "size": 2.5, "life": 2}),
				Languages:  []setup.CharacterLanguage{{LanguageID: 7}, {LanguageID: 8, Fluent: true}},
				Skills: []setup.CharacterSkill{
					{SkillID: 31, Level: 2, GrantedByClassLevel: true},
					{SkillID: 30, Level: 1.5},
					{SkillID: setup.LiteracySkillID, Level: 2},
				},
				SpellSymbols: []setup.CharacterSpellSymbol{{SpellSymbolID: 9}},
				Traits:       []setup.CharacterTrait{{TraitID: 1}},
				Items:        []setup.CharacterItem{{ItemID: 1, Amount: 400}, {ItemID: 4, Amount: 1}},
			},
			{
				ID: 2, FirstName: "Wen", UseFirstName: true,
				RaceID: 1, SexID: 1, PeopleID: 1, AgePhaseID: 3, CharacterClassID: 5, SocialClassID: 1, FaithID: 1,
				DivineGrace: 2.5, MonthlyPay: 20,
				Attributes: attrs(map[string]float64{"loyalty": 5.25}),
				Traits:     []setup.CharacterTrait{{TraitID: 2}},
			},
		},
	}
}

func errorsOf(msgs []setup.CheckMessage) []string {
	var errs []string
	for _, m := range msgs {
		if m.Severity == setup.SeverityError {
			errs = append(errs, m.Message)
		}
	}
	return errs
}

// Expected costs follow hextra/content/handbook/reference/setup-points.md.
func TestCharacterCostsFollowGame10Prices(t *testing.T) {
	cat, pricing := testCatalog(), setup.DefaultPricing()
	pos := testPosition()
	setup.RecalculatePositionCost(pos, cat, pricing)

	main := pos.Characters[0].Costs
	want := setup.CharacterCosts{
		Descriptors:  11,    // class level 2: 16; old age: -5
		Languages:    6,     // native language free; one fluent language
		Attributes:   13.75, // charisma +1.5: 11.25; strength -0.5: -2.5; size -0.5: 0; life -1: 5
		Skills:       45,    // granted basic skill free; unrelated 1.5: 27; related literacy 2: 24 less free level 1: 6
		SpellSymbols: 1.5,
		Traits:       7,
		Items:        2.45, // 400 shillings and 90 shillings of iron at 200 shillings a point
		Total:        86.7,
		Negative:     -7.5,
	}
	if math.Abs(main.Attributes-want.Attributes) > 1e-9 || math.Abs(main.Items-want.Items) > 1e-9 {
		t.Fatalf("main character costs = %+v, want %+v", main, want)
	}
	main.Attributes, main.Items = want.Attributes, want.Items
	if main != want {
		t.Fatalf("main character costs = %+v, want %+v", main, want)
	}

	// The priest follower: grace 2.5 less 0.5 free costs 10; bonded -5; a wage
	// of 20 shillings -2; lazy -5; loyalty 5.25 is the free bonus of half the
	// main character's charisma 4.5.
	follower := pos.Characters[1].Costs
	if follower.Total != -2 || follower.Attributes != 0 || follower.Negative != -12 {
		t.Fatalf("follower costs = %+v, want total -2, attributes 0, negative -12", follower)
	}
	if pos.SetupPointsUsed != 84.7 {
		t.Fatalf("position costs %.2f, want 84.70", pos.SetupPointsUsed)
	}

	errs := errorsOf(setup.CheckPosition(pos, cat, pricing))
	if len(errs) != 1 || !strings.Contains(errs[0], "Wen: Character must cost at least 5.00") {
		t.Fatalf("check errors = %q, want only the follower's minimum cost", errs)
	}
}

func TestCheckPositionRejectsInvalidCharacterChoices(t *testing.T) {
	cat, pricing := testCatalog(), setup.DefaultPricing()
	pos := testPosition()
	pos.Characters = pos.Characters[:1]
	main := &pos.Characters[0]
	main.Traits = append(main.Traits, setup.CharacterTrait{TraitID: 2})
	main.Skills = []setup.CharacterSkill{
		{SkillID: 31, Level: 2, GrantedByClassLevel: true},
		{SkillID: setup.LiteracySkillID, Level: 2.1, GrantedByClassLevel: true},
	}
	main.Items[1].Amount = 0
	main.SexID = 2
	setup.RecalculatePositionCost(pos, cat, pricing)

	got := strings.Join(errorsOf(setup.CheckPosition(pos, cat, pricing)), "\n")
	for _, want := range []string{
		"cannot be both ambitious and lazy",
		"exceed what class level 2.0 grants", // 2² + 2.1² > 2 × 2²
		"Spell symbol Ignis needs the skill alchemy",
		"Item iron needs an amount above zero",
		"sex does not exist for the race",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("check errors lack %q:\n%s", want, got)
		}
	}
}

func TestMaxSetupPointsAddsLateJoinerProgression(t *testing.T) {
	// A game with 0.1 points a day whose next entry date is day 76 of a
	// scenario that started on day 1 offers 7.5 extra points.
	if got := setup.MaxSetupPoints(100, 1, 76, 0.1); math.Abs(got-107.5) > 1e-9 {
		t.Fatalf("MaxSetupPoints = %v, want 107.5", got)
	}
}

// The 25 submitted positions of data/myr_setup.sqlite were priced in 2002,
// before the 2006 Setup System this port follows. Their stored descriptor,
// language, skill, spell symbol, trait and item subtotals must match the port
// except for the main wage credit (SC-P2-07). Their attribute subtotals follow the 2001 rules instead: every
// reduction refunds 5 points per point, size and supernaturalism refund
// too, and a follower's free loyalty is a fifth of the main character's
// charisma (setup.html 4.2).
func TestLegacyCharacterSubtotalsMatchThePort(t *testing.T) {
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
	cat, err := setup.LoadLegacyCatalog(ctx, legacyDB, 10)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := legacyDB.QueryContext(ctx,
		`SELECT id_position FROM tkey_stp_play_position
		 WHERE db_submitted != 0 AND fi_main_character > 0 ORDER BY id_position LIMIT 25`)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	rows.Close()

	characters := 0
	for _, id := range ids {
		draft, err := setup.LoadFromLegacySetupSQLite(ctx, legacyDB, id)
		if err != nil {
			t.Fatal(err)
		}
		if draft.MaxSetupPoints != 100 {
			t.Errorf("position %d budget = %.2f, want game 10's 100", id, draft.MaxSetupPoints)
		}
		setup.RecalculatePositionCost(draft, cat, setup.DefaultPricing())
		for _, c := range draft.Characters {
			var stored setup.CharacterCosts
			if err := legacyDB.QueryRowContext(ctx,
				`SELECT dn_descriptors_setup_cost, dn_languages_setup_cost, dn_skills_setup_cost,
				        dn_spell_symbols_setup_cost, dn_traits_setup_cost, dn_items_setup_cost
				 FROM tkey_stp_play_character WHERE id_character = ?`, c.ID,
			).Scan(&stored.Descriptors, &stored.Languages, &stored.Skills, &stored.SpellSymbols, &stored.Traits, &stored.Items); err != nil {
				t.Fatal(err)
			}
			got := c.Costs
			// SC-P2-07: class.myrCharacter.php offered wages only to followers.
			// Reconstruct the archived credit separately from the owner's rule.
			if c.IsMain && c.MonthlyPay != 0 {
				if c.MonthlyPay != 10 || stored.Descriptors != 31 || got.Descriptors != 32 {
					t.Fatalf("unexpected main wage divergence: wage %v, legacy %v, current %v", c.MonthlyPay, stored.Descriptors, got.Descriptors)
				}
				got.Descriptors -= c.MonthlyPay / 10
			}
			for _, pair := range [][2]float64{
				{got.Descriptors, stored.Descriptors}, {got.Languages, stored.Languages}, {got.Skills, stored.Skills},
				{got.SpellSymbols, stored.SpellSymbols}, {got.Traits, stored.Traits}, {got.Items, stored.Items},
			} {
				if math.Abs(pair[0]-pair[1]) > 0.01 { // legacy stored two decimals
					t.Errorf("position %d character %d: costs %+v, legacy stored %+v", id, c.ID, got, stored)
					break
				}
			}
			characters++
		}
	}
	if len(ids) != 25 || characters != 39 {
		t.Fatalf("checked %d positions and %d characters, want 25 and 39", len(ids), characters)
	}
}
