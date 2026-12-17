package sim

import (
	"context"
	"math"
	"testing"

	"app/game/random"
)

// The chances follow mstd_character's Sharp_Jump_Probability_Curve: an
// unopposed test is even one level short and routine at its level, an
// opposed test even at equal skill and routine one level ahead.
func TestSkillTestChances(t *testing.T) {
	for _, tc := range []struct {
		name          string
		chance        func(float64, float64) float64
		skill, target float64
		want          float64
	}{
		{"unopposed, at the level", UnopposedSkillTestProb, 3, 3, 0.9},
		{"unopposed, one short", UnopposedSkillTestProb, 2, 3, 0.5},
		{"unopposed, two short", UnopposedSkillTestProb, 1, 3, 0.1},
		{"opposed, equal", OpposedSkillTestProb, 3, 3, 0.5},
		{"opposed, one ahead", OpposedSkillTestProb, 4, 3, 0.9},
		{"opposed, one behind", OpposedSkillTestProb, 2, 3, 0.1},
	} {
		if got := tc.chance(tc.skill, tc.target); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: chance(%v, %v) = %v, want %v", tc.name, tc.skill, tc.target, got, tc.want)
		}
	}
}

func TestSkillExperience(t *testing.T) {
	ctx := context.Background()
	skill := func(t *testing.T, db DB, id int) (exp, level float64) {
		t.Helper()
		err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(experience_points), 0), COALESCE(MAX(effective_skill_level), 0) FROM character_x_skills
			WHERE game_id = 10 AND character_id = 93012 AND skill_id = ?`, id).Scan(&exp, &level)
		if err != nil {
			t.Fatal(err)
		}
		return exp, level
	}

	// The learning curve gives √(exp/100) from 100 points; the effective
	// level keeps its ratio to it: 2.5 at 400 points is 1.25 times 2.
	t.Run("gaining points", func(t *testing.T) {
		db, _ := copyAppDBToTemp(t)
		if _, err := db.ExecContext(ctx, `INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
			VALUES (10, 93012, 37, 400, 2.5, 0), (10, 93012, 40, 50, 0, 0)`); err != nil {
			t.Fatal(err)
		}
		if _, err := GainSkillExperience(ctx, db, 10, 93012, 37, 500); err != nil {
			t.Fatal(err)
		}
		if _, level := skill(t, db, 37); math.Abs(level-1.25*3) > 1e-6 {
			t.Errorf("scouting level = %v after 900 points, want 3.75", level)
		}
		if _, err := GainSkillExperience(ctx, db, 10, 93012, 40, 30); err != nil {
			t.Fatal(err)
		}
		if exp, level := skill(t, db, 40); exp != 80 || level != 0 {
			t.Errorf("spying = (%v points, level %v), want 80 points and no level below 100", exp, level)
		}
	})

	// Carian scouts in an opposed test of level 3, so 4 counts. Scouting
	// weighs intelligence by 0.5, and his intelligence of 6 doubles its
	// effect, so the attributes give 2^0.25. His extreme rational trait of 5
	// adds (5/3)^0.25. Scouting is a basic skill of his class (factor 1),
	// and his brilliance sign, scaled by √(3.4/3) for his willpower, adds
	// that share of √2 − 1 at level 2. The random variation is 1.
	t.Run("by doing", func(t *testing.T) {
		db, _ := copyAppDBToTemp(t)
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET intelligence = 6 WHERE game_id = 10 AND id = 93012;
			INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
			VALUES (10, 93012, 37, 400, 2, 0);
			INSERT INTO character_x_character_traits (game_id, character_id, character_trait_id, extreme, momentarily_forgotten) VALUES (10, 93012, 5, 1, 0);
			INSERT INTO skill_x_character_classes (game_id, skill_id, character_class_id, skill_class_relation_id) VALUES (10, 37, 19, 2);
			INSERT INTO character_x_karmic_signs (game_id, character_id, karmic_sign_id, momentarily_ineffective) VALUES (10, 93012, 2, 0);`); err != nil {
			t.Fatal(err)
		}
		rng := random.NewSeeded(1)
		rng.SetChaosLevel(-2)
		gained, err := skillExperienceByDoing(ctx, db, 10, rng, 93012, 3, SkillScouting, expByDoing{factor: 1, opposed: true})
		if err != nil || !gained {
			t.Fatalf("skillExperienceByDoing = (%v, %v), want a gain", gained, err)
		}
		want := 400 + 2*math.Pow(2, 0.25)*4/2*math.Pow(5.0/3, 0.25)*(1+math.Sqrt(3.4/3)*(math.Sqrt2-1))
		if exp, _ := skill(t, db, 37); math.Abs(exp-want) > 1e-9 {
			t.Errorf("scouting experience = %v, want %v", exp, want)
		}
	})

	// Carian spies in a test of level 2 at spying level 1, a related skill of
	// his class (factor 2), so he gains 2 × 2 / 2 = 2 points before his
	// infamy sign, scaled by √(3.4/3), multiplies them by 1 + its share of
	// 0.4. Legacy added the share instead (INTENT, see karmicExperience).
	t.Run("a karmic sign", func(t *testing.T) {
		db, _ := copyAppDBToTemp(t)
		if _, err := db.ExecContext(ctx, `
			INSERT OR REPLACE INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
			VALUES (10, 93012, 40, 100, 1, 0);
			INSERT INTO skill_x_character_classes (game_id, skill_id, character_class_id, skill_class_relation_id) VALUES (10, 40, 19, 1);
			INSERT INTO character_x_karmic_signs (game_id, character_id, karmic_sign_id, momentarily_ineffective) VALUES (10, 93012, 7, 0);`); err != nil {
			t.Fatal(err)
		}
		rng := random.NewSeeded(1)
		rng.SetChaosLevel(-2)
		if _, err := skillExperienceByDoing(ctx, db, 10, rng, 93012, 2, SkillSpying, expByDoing{factor: 1}); err != nil {
			t.Fatal(err)
		}
		want := 100 + 2*(1+math.Sqrt(3.4/3)*0.4)
		if exp, _ := skill(t, db, SkillSpying); math.Abs(exp-want) > 1e-9 {
			t.Errorf("spying experience = %v, want %v", exp, want)
		}
	})

	// Charting cannot be learned by doing, so Carian, who lacks it, gains a
	// 25th of the experience in adventuring instead.
	t.Run("adventuring as the default", func(t *testing.T) {
		db, _ := copyAppDBToTemp(t)
		before, _ := skill(t, db, SkillAdventuring)
		gained, err := multipleTrySkillExperience(ctx, db, 10, random.NewSeeded(1), 93012, 3, false, true, expSkill{SkillCharting, 1})
		if err != nil || !gained {
			t.Fatalf("multipleTrySkillExperience = (%v, %v), want a gain", gained, err)
		}
		if exp, _ := skill(t, db, SkillCharting); exp != 0 {
			t.Errorf("charting experience = %v, want none", exp)
		}
		if after, _ := skill(t, db, SkillAdventuring); after <= before {
			t.Errorf("adventuring experience = %v, want more than %v", after, before)
		}
	})
}
