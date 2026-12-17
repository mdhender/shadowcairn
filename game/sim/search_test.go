package sim

import (
	"context"
	"math"
	"testing"

	"app/game/objects"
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
