package sim

import (
	"context"
	"math"
	"testing"

	"app/game/calendar"
	"app/game/objects"
	"app/game/random"
)

// Carian (93012) has scouting 2, spying 1.5, adventuring 3 and perception 1,
// and comes from Perditia's region, where he stands. The expected skills
// follow msim_find.Calculate_Searching_Skill and Detect_Ability.
func TestSearchingSkill(t *testing.T) {
	const carian = `
		UPDATE characters SET perception = 1 WHERE game_id = 10 AND id = 93012;
		INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
		VALUES (10, 93012, 37, 0, 2.0, 0), (10, 93012, 40, 0, 1.5, 0), (10, 93012, 2, 0, 3.0, 0);`
	for _, tc := range []struct {
		name, setup string
		searchers   objects.List
		target      objects.Object
		want        situation
		skill       float64
	}{
		{
			// Urban skills: spying 1.5, scouting 2×0.8 = 1.6, adventuring
			// 3×0.5 = 1.5; at home ×2; anarchy ×0.7.
			name:      "in a town in anarchy, at home",
			setup:     `UPDATE habitations SET government_type_id = 1 WHERE game_id = 10 AND id = 90002; UPDATE characters SET group_id = 0, soul_in_group_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93016;`,
			searchers: objects.List{objects.New(objects.Character, 93012)},
			target:    objects.New(objects.Character, 93016),
			want:      situation{town: true},
			skill:     1.6 * 2 * 0.7,
		},
		{
			// Inside skills: Carian's best is spying or adventuring 1.5, ×5/3
			// for an extreme prudence of 5. Gwynna (93013) has perception 3.6
			// and comes from elsewhere. Two searchers divide by 2^1.25, and
			// one of the two at home gives ×1.5.
			name: "inside a building, two searchers",
			setup: `UPDATE characters SET group_id = 0, soul_in_group_id = 0, building_id = 90028 WHERE game_id = 10 AND id = 93016;
				UPDATE characters SET origin_region_id = 90007 WHERE game_id = 10 AND id = 93013;
				INSERT INTO character_x_character_traits (game_id, character_id, character_trait_id, extreme, momentarily_forgotten) VALUES (10, 93012, 9, 1, 0);`,
			searchers: objects.List{objects.New(objects.Character, 93012), objects.New(objects.Character, 93013)},
			target:    objects.New(objects.Character, 93016),
			want:      situation{town: true, building: true},
			skill:     (1.5*5.0/3 + 3.6) / math.Pow(2, 1.25) * 1.5,
		},
		{
			// Countryside skills: scouting 2. Ten soldiers of race 5 add
			// their perception 4 once but count as ten searchers.
			name: "in the countryside with soldiers",
			setup: `INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded)
				VALUES (10, 99901, 93003, 13, 10, 1, 1, 1);`,
			searchers: objects.List{objects.New(objects.Character, 93012), objects.New(objects.SoldierUnit, 99901)},
			target:    objects.New(objects.Character, 93015),
			skill:     (2.0 + 4.0) / math.Pow(11, 1.25) * (1 + 1.0/11),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := copyAppDBToTemp(t)
			ctx := context.Background()
			if _, err := db.ExecContext(ctx, carian+tc.setup); err != nil {
				t.Fatal(err)
			}
			sit, err := situationOf(ctx, db, 10, tc.target)
			if err != nil || sit != tc.want {
				t.Fatalf("situationOf = %+v (err=%v), want %+v", sit, err, tc.want)
			}
			skill, err := searchingSkill(ctx, db, 10, tc.searchers, tc.target, sit)
			if err != nil || math.Abs(skill-tc.skill) > 1e-9 {
				t.Errorf("searchingSkill = %v (err=%v), want %v", skill, err, tc.skill)
			}
		})
	}
}

// The expected levels follow msim_find.Hiddeness_Of, Hiddeness_Of_GOL and
// Get_Challenge_level. A chaos level below -1 makes Random_Roll return 0.5,
// so a town's minority is exactly 1% of its inhabitants; the other draws
// cannot change these results.
func TestHiddenness(t *testing.T) {
	// Carian (93012) and Gwynna (93013) form group 93003 in Perditia
	// (4686 inhabitants, all of race 1), with Carian leading, once 93014
	// leaves it. Group stealth
	// 1; Carian has stealth 2 and tactics 1, Gwynna stealth 1. A hundred
	// soldiers of race 5, without stealth, join them unequipped.
	const party = `
		UPDATE groups SET applying_stealth = 1 WHERE game_id = 10 AND id = 93003;
		UPDATE characters SET group_id = 0, soul_in_group_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93014;
		DELETE FROM character_x_items WHERE game_id = 10 AND character_id IN (93012, 93013);
		INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
		VALUES (10, 93012, 42, 0, 2.0, 0), (10, 93012, 43, 0, 1.0, 0), (10, 93013, 42, 0, 1.0, 0);
		INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded, equipped, prisoners)
		VALUES (10, 99901, 93003, 13, 100, 1, 1, 1, 0, 0);`
	// Members hide at 0.5 × stealth × skill in a habitation: 1, 0.5 and 0.
	// 102 persons, led with tactics 1; 102 exceed the minority of 46.86;
	// the soldiers' race does not live there and counts as half monsters.
	group := (1.5/102 + 1) * 0.5 / math.Pow(102, 1.0/6) / math.Sqrt(102/46.86) * (1 - 0.5*50/102)

	for _, tc := range []struct {
		name, setup string
		level       func(context.Context, DB, *random.RNG) (float64, error)
		want        float64
	}{
		{
			// Alone on terrain with hide factor 1.5, traveling incognito
			// with stealth and adventuring 1: 0.75×1×1 + 0.25×1. Three items
			// of bulk 1666.6666 against size 2.8.
			name: "a character in the countryside",
			setup: `UPDATE characters SET applying_stealth = 1, traveling_incognito = 1 WHERE game_id = 10 AND id = 93015;
				DELETE FROM character_x_items WHERE game_id = 10 AND character_id = 93015;
				INSERT INTO character_x_items (game_id, character_id, item_id, amount, fraction, item_condition) VALUES (10, 93015, 3, 3, 0, 1);`,
			level: func(ctx context.Context, db DB, rng *random.RNG) (float64, error) {
				return hiddennessOf(ctx, db, 10, rng, objects.New(objects.Character, 93015))
			},
			want: 1.0*1.5 - 3*1.6666666/math.Pow(2.8*0.6, 3),
		},
		{
			name:  "a group in a town",
			setup: party,
			level: func(ctx context.Context, db DB, rng *random.RNG) (float64, error) {
				return hiddennessOf(ctx, db, 10, rng, objects.New(objects.Group, 93003))
			},
			want: group,
		},
		{
			// A stranger in Perditia seeks Carian: Carian alone hides at
			// (1+1)×0.5 = 1, more than his group, so the group adds nothing.
			name: "the challenge of finding a group member",
			setup: party + `INSERT INTO characters (game_id, id, race_id, habitation_id) VALUES (10, 99902, 1, 90002);
				UPDATE habitations SET hiddeness = 4 WHERE game_id = 10 AND id = 90002;`,
			level: func(ctx context.Context, db DB, rng *random.RNG) (float64, error) {
				return challengeLevel(ctx, db, 10, rng, objects.New(objects.Character, 99902), objects.New(objects.Character, 93012), objects.New(objects.Habitation, 90002), searchOutside)
			},
			want: 1,
		},
		{
			name:  "an empty group as a cache inside a hidden parent",
			setup: `INSERT INTO groups (game_id, id, parent_group_id, hiddeness_as_cache) VALUES (10, 99903, 93003, 0.1);` + party,
			level: func(ctx context.Context, db DB, rng *random.RNG) (float64, error) {
				return hiddennessOf(ctx, db, 10, rng, objects.New(objects.Group, 99903))
			},
			want: group,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := copyAppDBToTemp(t)
			ctx := context.Background()
			if _, err := db.ExecContext(ctx, tc.setup); err != nil {
				t.Fatal(err)
			}
			rng := random.NewSeeded(1)
			rng.SetChaosLevel(-2)
			got, err := tc.level(ctx, db, rng)
			if err != nil || math.Abs(got-tc.want) > 1e-6 {
				t.Errorf("level = %v (err=%v), want %v", got, err, tc.want)
			}
		})
	}
}

// The expected times follow msim_find.Time_Used_For_Searching,
// Total_Time_Used_For_Searching and Time_Searching_Modifier.
func TestSearchTime(t *testing.T) {
	for _, tc := range []struct {
		name, setup string
		time        func(context.Context, DB) (searchTime, error)
		want        searchTime
	}{
		{
			// 93015, fully able with quickness 3, wears armor of hindrance
			// 0.95 on zone 9756 and 0.9 on zone 8220: zones of weight 0.33
			// are hindered by 0.855 and of weight 0.4 by 0.95, so 0.93215.
			// His area is 20 km wide, with sight range 0.2 and weather 0.5.
			name:  "an area",
			setup: `UPDATE characters SET current_freshness = 1, current_health = 1 WHERE game_id = 10 AND id = 93015;`,
			time: func(ctx context.Context, db DB) (searchTime, error) {
				c := objects.New(objects.Character, 93015)
				return searchTimeOf(ctx, db, 10, c, objects.NewArea(10, 22, 17))
			},
			want: searchTime{open: 400 / (math.Sqrt(math.Pi*0.04*0.5) * math.Sqrt(3*0.93215) * 12)},
		},
		{
			// Perditia's 4686 inhabitants, then group 93003, the only group
			// left there, whose three characters and 400 soldiers take
			// longer than the minimum of five minutes.
			name: "a habitation with a group in it",
			setup: `UPDATE groups SET habitation_id = 0 WHERE game_id = 10 AND id IN (93002, 93005);
				INSERT INTO characters (game_id, id, race_id, habitation_id) VALUES (10, 99902, 1, 90002);
				INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded)
				VALUES (10, 99901, 93003, 13, 400, 1, 1, 1);`,
			time: func(ctx context.Context, db DB) (searchTime, error) {
				return totalSearchTime(ctx, db, 10, objects.New(objects.Character, 99902), objects.New(objects.Character, 93012), objects.New(objects.Habitation, 90002), searchOutside)
			},
			want: searchTime{closed: (4686 + 403) / 86400.0},
		},
		{
			// Dungeon 91086 gains a level of 20 rooms beside its level of 1
			// room, and an exit that is no entry.
			name: "a dungeon",
			setup: `INSERT INTO dungeon_levels (game_id, dungeon_id, dungeon_level_id, level_type_id) VALUES (10, 91086, 1, 4);
				INSERT INTO dungeon_level_x_areas (game_id, dungeon_id, dungeon_level_id, map_id, x_coord_id, y_coord_id, entry, exit)
				VALUES (10, 91086, 1, 10, 23, 18, 0, 1);`,
			time: func(ctx context.Context, db DB) (searchTime, error) {
				return searchTimeOf(ctx, db, 10, objects.New(objects.Character, 93015), objects.New(objects.Dungeon, 91086))
			},
			want: searchTime{closed: math.Pow(21, 1.4) * 0.004},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := copyAppDBToTemp(t)
			ctx := context.Background()
			if _, err := db.ExecContext(ctx, tc.setup); err != nil {
				t.Fatal(err)
			}
			got, err := tc.time(ctx, db)
			if err != nil || math.Abs(got.open-tc.want.open) > 1e-9 || math.Abs(got.closed-tc.want.closed) > 1e-9 {
				t.Errorf("time = %+v (err=%v), want %+v", got, err, tc.want)
			}
		})
	}

	// 93015 has intelligence 3. 99903, of the flying race 14, has
	// intelligence 0.5, a sixth of the race's, and searches at (0.5/1)² of
	// his time, ten times that where flying counts.
	t.Run("searchers' time", func(t *testing.T) {
		db, _ := copyAppDBToTemp(t)
		ctx := context.Background()
		if _, err := db.ExecContext(ctx, `INSERT INTO characters (game_id, id, race_id, intelligence) VALUES (10, 99903, 14, 0.5);`); err != nil {
			t.Fatal(err)
		}
		persons := objects.List{objects.New(objects.Character, 93015), objects.New(objects.Character, 99903)}
		for _, flying := range []bool{false, true} {
			want := 1.25
			if flying {
				want = 3.5
			}
			got, err := searchTimeModifier(ctx, db, 10, persons, flying)
			if err != nil || math.Abs(got-want) > 1e-9 {
				t.Errorf("searchTimeModifier(flying=%v) = %v (err=%v), want %v", flying, got, err, want)
			}
		}
	})
}

// The expected results follow msim_find.Find_Main. A stranger (99902) in
// Perditia, with perception 3 and no skills, searches half a day for Carian,
// who hides with stealth 2 in group 93003 (stealth 1), the only group left in
// town. Carian hides at 0.5 × 1 × 2 = 1, more than his group. Searching
// takes Perditia's 4686 inhabitants' seconds and the group's five minutes,
// so half a day gives the time modifier √(0.5 / that).
func TestFindMain(t *testing.T) {
	const setup = `
		UPDATE groups SET applying_stealth = 1 WHERE game_id = 10 AND id = 93003;
		UPDATE groups SET habitation_id = 0 WHERE game_id = 10 AND id IN (93002, 93005);
		UPDATE characters SET group_id = 0, soul_in_group_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93014;
		DELETE FROM character_x_items WHERE game_id = 10 AND character_id = 93012;
		INSERT INTO characters (game_id, id, race_id, habitation_id, current_health, current_freshness) VALUES (10, 99902, 1, 90002, 1, 1);`
	modifier := math.Sqrt(0.5 / (4686/86400.0 + 5/1440.0))
	for _, tc := range []struct {
		name    string
		stealth float64
		found   bool
		left    float64
	}{
		// Opposed(3, 1) × modifier × 3 far exceeds any roll, and the
		// search takes 1/modifier of the time (INTENT, see findMain).
		{"a target hiding badly", 2, true, 0.5 - 0.5/modifier},
		// Stealth 20 hides Carian at 10: the chance is about 0.015, and a
		// failed search takes all the time.
		{"a target hiding well", 20, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _ := copyAppDBToTemp(t)
			ctx := context.Background()
			if _, err := db.ExecContext(ctx, setup+`INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
				VALUES (10, 93012, 42, 0, ?, 0)`, tc.stealth); err != nil {
				t.Fatal(err)
			}
			rng := random.NewSeeded(1)
			rng.SetChaosLevel(-2)
			found, left, err := findMain(ctx, db, 10, rng, 172, objects.New(objects.Character, 99902), objects.New(objects.Character, 93012), 0.5, searchOutside, nil)
			if err != nil || found != tc.found || math.Abs(left-tc.left) > 1e-9 {
				t.Fatalf("findMain = (%v, %v days left, %v), want (%v, %v)", found, left, err, tc.found, tc.left)
			}
			// Only a found target's habitation is remembered, and both
			// searches teach spying, the first skill for a town.
			var knows int
			if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM character_knows_hidden_places WHERE game_id = 10 AND character_id = 99902
				AND habitation_id = 90002 AND has_actually_been_there = 1 AND also_knows_coordinates = 1 AND also_knows_parent_place = 0`).Scan(&knows); err != nil {
				t.Fatal(err)
			}
			if want := map[bool]int{true: 1, false: 0}[tc.found]; knows != want {
				t.Errorf("knowledge rows of Perditia = %d, want %d", knows, want)
			}
			var exp float64
			if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(experience_points), 0) FROM character_x_skills WHERE game_id = 10 AND character_id = 99902 AND skill_id = ?`, SkillSpying).Scan(&exp); err != nil {
				t.Fatal(err)
			}
			if exp <= 0 {
				t.Error("the searcher gained no spying experience")
			}
		})
	}
}

// Hawk (93015), standing on Perditia's area, can search for a stranger
// (99902) inside Perditia only when he may search inside habitations
// (Check_Trivial_Cases). The habitation itself he can always search for.
func TestTrivialFindCaseSearchInside(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	if _, err := db.ExecContext(ctx, `UPDATE characters SET body_y_coord_id = 16, soul_y_coord_id = 16 WHERE game_id = 10 AND id = 93015;
		INSERT INTO characters (game_id, id, race_id, habitation_id, current_health) VALUES (10, 99902, 1, 90002, 1);`); err != nil {
		t.Fatal(err)
	}
	hawk, stranger, perditia := objects.New(objects.Character, 93015), objects.New(objects.Character, 99902), objects.New(objects.Habitation, 90002)
	for _, tc := range []struct {
		name   string
		sought objects.Object
		inside searchInside
		want   findCase
	}{
		{"inside a habitation, searching everywhere", stranger, searchEverywhere, findNotGiven},
		{"inside a habitation, searching outside", stranger, searchOutside, findImpossible},
		{"inside a habitation, searching dungeons and buildings", stranger, searchInside{dungeons: true, buildings: true}, findImpossible},
		{"the habitation, searching outside", perditia, searchOutside, findNotGiven},
	} {
		if got, _, err := trivialFindCase(ctx, db, 10, hawk, tc.sought, tc.inside); err != nil || got != tc.want {
			t.Errorf("%s: trivialFindCase = %v (err=%v), want %v", tc.name, got, err, tc.want)
		}
	}
}

// On the 17th of a month luck rises by half a level, so a roll of 0.5
// becomes 0.5^(1.5^0.5); on the 13th it falls by as much.
func TestPersonalLuck(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	cal, err := calendar.LoadForGame(context.Background(), db, 10)
	if err != nil {
		t.Fatal(err)
	}
	for day, exponent := range map[int]float64{17: math.Sqrt(1.5), 13: 1 / math.Sqrt(1.5), 5: 1} {
		date := 1
		for cal.DayOfMonth(date) != day || cal.MonthOf(date) == 13 || cal.MonthOf(date) == 17 {
			date++
		}
		rng := random.NewSeeded(1)
		rng.SetChaosLevel(-2)
		if got, want := personalLuck(rng, cal, date), math.Pow(0.5, exponent); math.Abs(got-want) > 1e-12 {
			t.Errorf("personalLuck on day %d of the month = %v, want %v", day, got, want)
		}
	}
}
