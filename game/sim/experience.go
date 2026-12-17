package sim

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"app/game/objects"
	"app/game/random"
)

// Constants of mstd_character for gaining experience.
const (
	expPointBase              = 100.0 // gci_EXP_PT_BASE
	noviceSkillLevel          = mediumAttribute / 3
	expPerSkillUse            = 2.0 // cd_EXPERIENCE_GAIN_PER_SKILL_USE
	opposedTestExpBonus       = 1.0 // cn_OPPOSED_TEST_SKILL_BONUS_FOR_EXP_GAIN
	expByDoingVariation       = 0.2 // cn_EXP_BY_DOING_RANDOM_VARIATION
	unrelatedSkillDifficulty  = 4.0 // cn_UNRELATED_SKILL_DIFFICULTY
	adrenalExpFactor          = 2.0 // cd_EXPERIENCE_GAIN_FACTOR_ADRENAL_SITUATION
	adrenalSpellExpFactor     = 2.0 // cd_EXPERIENCE_GAIN_FACTOR_ADRENAL_SITUATION_SPELLCASTING
	rationalityWeight         = 0.5 // cd_EXPERIENCE_GAIN_WEIGHT_INTELLIGENCE_FOR_RATIONALIY_FACTOR
	basicSkillClassRelation   = 2   // ci_BASIC_SKILL_CLASS_RELATION
	numerologicalKarmicBonus  = 0.25
	adventuringAsDefaultSkill = 1.0 / 25 // cd_MODIFIER_FOR_ADVENTURING_SKILL_AS_DEFAULT_SKILL_FOR_EXP_POINTS

	traitRationalID = 5 // gci_TRAIT_RATIONAL

	skillCategoryAdministrative = 1
	skillCategoryCovert         = 3
	skillCategoryMagic          = 6

	SkillAstrology         = 6
	SkillClairvoyance      = 8
	SkillFormationCombat   = 14
	SkillMountedCombat     = 25
	SkillPersonalCombat    = 31
	SkillPraying           = 33
	SkillSciencePhilosophy = 36
)

// Karmic signs (gci_KARMIC_SIGN_*) and the factor each gives the experience
// of the skills it favors.
const (
	karmicDomination = 1
	karmicBrilliance = 2
	karmicSalvation  = 5
	karmicWisdom     = 6
	karmicInfamy     = 7
	karmicWealth     = 9
)

var karmicExpFactor = map[int]float64{
	karmicSalvation:  1.8, // cd_EXPERIENCE_GAIN_FACTOR_SALVATION_SIGN_FOR_HEALING_AND_PRAYING
	karmicInfamy:     1.4,
	karmicWealth:     2.0,
	karmicDomination: 1.6,
	karmicWisdom:     1.6,
}

// skillLearningCurve implements mstd_character.Skill_Learning_Curve: the skill
// level experience points give, novice level at 100 points and growing with
// their square root. Less than 100 points give no level.
func skillLearningCurve(exp float64) float64 {
	if exp < expPointBase {
		return 0
	}
	return math.Sqrt(exp/expPointBase) * noviceSkillLevel
}

// GainSkillExperience adds expPoints to a character's skill and raises its
// effective level as Get_Skill_Experience_by_Doing does: along the learning
// curve, keeping the ratio of the effective level to the learned one. It
// returns the new effective level.
func GainSkillExperience(ctx context.Context, db DB, gameID, charID int64, skillID int, expPoints float64) (float64, error) {
	var exp, level float64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(experience_points, 0), COALESCE(effective_skill_level, 0) FROM character_x_skills
		WHERE game_id = ? AND character_id = ? AND skill_id = ?`, gameID, charID, skillID).Scan(&exp, &level)
	missing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !missing {
		return 0, err
	}
	if expPoints <= 0 || skillID <= 0 {
		return level, nil
	}
	ratio := 1.0
	if learned := skillLearningCurve(exp); learned > 0 {
		ratio = level / learned
	}
	exp += expPoints
	level = float64(float32(ratio * skillLearningCurve(exp)))
	if missing {
		_, err = db.ExecContext(ctx, `INSERT INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
			VALUES (?, ?, ?, ?, ?, 0)`, gameID, charID, skillID, exp, level)
	} else {
		_, err = db.ExecContext(ctx, `UPDATE character_x_skills SET experience_points = ?, effective_skill_level = ?
			WHERE game_id = ? AND character_id = ? AND skill_id = ?`, exp, level, gameID, charID, skillID)
	}
	return level, err
}

// expByDoing holds the optional arguments of Get_Skill_Experience_by_Doing.
type expByDoing struct {
	factor        float64 // d_factor_to_exp_given; 0 gives no experience
	days          float64 // d_multiple_day, at least 1
	spellcasting  bool
	opposed       bool
	insideDungeon bool
	combat        bool
}

// skillExperienceByDoing implements
// mstd_character.Get_Skill_Experience_by_Doing: a character who used a skill
// in a test of testLevel gains experience in it, more for a harder test, a
// harder situation and a gifted character, and less the more it already
// knows. A skill learned only by teaching gains nothing below novice level.
// It reports whether the character gained experience.
func skillExperienceByDoing(ctx context.Context, db DB, gameID int64, rng *random.RNG, charID int64, testLevel float64, skillID int, o expByDoing) (bool, error) {
	if o.opposed {
		testLevel += opposedTestExpBonus
	}
	var category, abilityNeeded int64
	var difficulty float64
	var abilityOnlyForSpells, weapon, byDoing bool
	var exponents [13]float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(skill_category_id, 0), COALESCE(special_ability_needed_id, 0), COALESCE(difficulty, 1),
		       COALESCE(special_ability_only_for_spellcasting, 0) <> 0, COALESCE(weapon_skill, 0) <> 0, COALESCE(acquire_by_doing, 0) <> 0,
		       COALESCE(charisma_factor_exponent, 0), COALESCE(intelligence_factor_exponent, 0), COALESCE(supernaturalism_factor_exponent, 0),
		       COALESCE(willpower_factor_exponent, 0), COALESCE(morality_factor_exponent, 0), COALESCE(consistency_factor_exponent, 0),
		       COALESCE(agility_factor_exponent, 0), COALESCE(beauty_factor_exponent, 0), COALESCE(constitution_factor_exponent, 0),
		       COALESCE(quickness_factor_exponent, 0), COALESCE(strength_factor_exponent, 0), COALESCE(perception_factor_exponent, 0),
		       COALESCE(size_factor_exponent, 0)
		FROM skills WHERE id = ?`, skillID).Scan(&category, &abilityNeeded, &difficulty, &abilityOnlyForSpells, &weapon, &byDoing,
		&exponents[0], &exponents[1], &exponents[2], &exponents[3], &exponents[4], &exponents[5], &exponents[6],
		&exponents[7], &exponents[8], &exponents[9], &exponents[10], &exponents[11], &exponents[12])
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if abilityNeeded > 0 && (!abilityOnlyForSpells || o.spellcasting) {
		has, err := hasSpecialAbility(ctx, db, gameID, objects.New(objects.Character, charID), abilityNeeded)
		if err != nil || !has {
			return false, err
		}
	}

	var exp float64
	err = db.QueryRowContext(ctx, `SELECT COALESCE(experience_points, 0) FROM character_x_skills WHERE game_id = ? AND character_id = ? AND skill_id = ?`,
		gameID, charID, skillID).Scan(&exp)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if !byDoing {
			return false, nil
		}
	case err != nil:
		return false, err
	case !byDoing && exp < expPointBase:
		return false, nil
	}

	var attributes [13]float64
	var class int64
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(charisma, ?), COALESCE(intelligence, ?), COALESCE(supernaturalism, ?), COALESCE(willpower, ?), COALESCE(morality, ?),
		       COALESCE(consistency, ?), COALESCE(agility, ?), COALESCE(beauty, ?), COALESCE(constitution, ?), COALESCE(quickness, ?),
		       COALESCE(strength, ?), COALESCE(perception, ?), COALESCE(size, ?), COALESCE(character_class_id, 0)
		FROM characters WHERE game_id = ? AND id = ?`,
		mediumAttribute, mediumAttribute, mediumAttribute, mediumAttribute, mediumAttribute, mediumAttribute, mediumAttribute,
		mediumAttribute, mediumAttribute, mediumAttribute, mediumAttribute, mediumAttribute, mediumAttribute, gameID, charID).
		Scan(&attributes[0], &attributes[1], &attributes[2], &attributes[3], &attributes[4], &attributes[5], &attributes[6],
			&attributes[7], &attributes[8], &attributes[9], &attributes[10], &attributes[11], &attributes[12], &class)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	attributeFactor := 1.0
	for i, e := range exponents {
		if e != 0 {
			attributeFactor *= math.Pow(AttributeEffectFactor(attributes[i]), e)
		}
	}
	intelligence := attributes[1]

	gain := expPerSkillUse * math.Sqrt(attributeFactor) *
		random.RandomVariation(expByDoingVariation, rng.Roll()) *
		math.Max(1, o.days) *
		mentalHandicapFactor(intelligence, mediumAttribute) *
		o.factor * testLevel /
		math.Max(skillLearningCurve(exp), 1) /
		difficulty
	adrenal := o.combat && !weapon && skillID != SkillFormationCombat && skillID != SkillMountedCombat && skillID != SkillPersonalCombat
	if o.insideDungeon || adrenal {
		gain *= adrenalExpFactor
		if o.spellcasting && category == skillCategoryMagic {
			gain *= adrenalSpellExpFactor
		}
	}
	if exponents[1] != 0 {
		traits, err := characterTraitValues(ctx, db, gameID, traitRationalID, charID)
		if err != nil {
			return false, err
		}
		rational, ok := traits[charID]
		if !ok {
			rational = mediumAttribute
		}
		gain *= math.Pow(AttributeEffectFactor(rational), exponents[1]*rationalityWeight)
	}

	var relation int64
	var relationDifficulty float64
	err = db.QueryRowContext(ctx, `
		SELECT x.skill_class_relation_id, COALESCE(f.difficulty_factor, ?) FROM skill_x_character_classes x
		JOIN skill_class_relation_factors f ON f.id = x.skill_class_relation_id
		WHERE x.game_id = ? AND x.character_class_id = ? AND x.skill_id = ?`,
		unrelatedSkillDifficulty, gameID, class, skillID).Scan(&relation, &relationDifficulty)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		gain /= unrelatedSkillDifficulty
	case err != nil:
		return false, err
	default:
		gain /= relationDifficulty
		if gain, err = karmicExperience(ctx, db, gameID, charID, skillID, category, relation, exp, gain); err != nil {
			return false, err
		}
	}
	if gain <= 0 {
		return false, nil
	}
	_, err = GainSkillExperience(ctx, db, gameID, charID, skillID, gain)
	return err == nil, err
}

// karmicExperience applies the karmic signs of Get_Skill_Experience_by_Doing
// to gain: brilliance favors the basic skills of the character's class, and
// salvation, infamy, wealth, domination and wisdom the skills their fates
// call for.
//
// INTENT: legacy adds indicator × (factor − 1) to the gain for every sign but
// brilliance, which multiplies the gain by 1 + indicator × (factor − 1). The
// constants are named as factors, and adding them made the signs worth less
// than an experience point. They multiply the gain here.
func karmicExperience(ctx context.Context, db DB, gameID, charID int64, skillID int, category, relation int64, exp, gain float64) (float64, error) {
	if relation == basicSkillClassRelation {
		brilliance, err := karmicIndicator(ctx, db, gameID, charID, karmicBrilliance)
		if err != nil {
			return 0, err
		}
		gain *= 1 + brilliance*(math.Max(math.Sqrt(skillLearningCurve(exp)), 1)-1)
	}
	// INTENT: legacy looks the wisdom sign up into the domination indicator
	// and then adds the wisdom indicator, which it never sets. The wisdom
	// sign counts here.
	var signs []int
	if skillID == SkillHealingMedicine || skillID == SkillPraying {
		signs = append(signs, karmicSalvation)
	}
	if category == skillCategoryCovert {
		signs = append(signs, karmicInfamy)
	}
	if skillID == SkillTrading {
		signs = append(signs, karmicWealth)
	}
	if category == skillCategoryAdministrative || skillID == SkillPersuasion {
		signs = append(signs, karmicDomination)
	}
	if skillID == SkillAstrology || skillID == SkillClairvoyance || skillID == SkillSciencePhilosophy {
		signs = append(signs, karmicWisdom)
	}
	for _, sign := range signs {
		indicator, err := karmicIndicator(ctx, db, gameID, charID, sign)
		if err != nil {
			return 0, err
		}
		gain *= 1 + indicator*(karmicExpFactor[sign]-1)
	}
	return gain, nil
}

// karmicIndicator implements mstd_karmic_effects.Karmic_Indicator: 1 for a
// character with the sign, plus a quarter when its numerological number is
// the sign's, scaled by the root of its willpower's effect.
func karmicIndicator(ctx context.Context, db DB, gameID, charID int64, sign int) (float64, error) {
	var has bool
	var number, first, second int64
	var willpower float64
	err := db.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM character_x_karmic_signs WHERE game_id = c.game_id AND character_id = c.id AND karmic_sign_id = ?
		               AND COALESCE(momentarily_ineffective, 0) = 0),
		       COALESCE(c.numerological_number, 0), COALESCE(k.numerological_number, 0), COALESCE(k.numerological_number2, 0), COALESCE(c.willpower, ?)
		FROM characters c LEFT JOIN karmic_signs k ON k.id = ?
		WHERE c.game_id = ? AND c.id = ?`, sign, mediumAttribute, sign, gameID, charID).Scan(&has, &number, &first, &second, &willpower)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var indicator float64
	if has {
		indicator = 1
	}
	if number != 0 && (number == first || number == second) {
		indicator += numerologicalKarmicBonus
	}
	return indicator * math.Sqrt(AttributeEffectFactor(willpower)), nil
}

// expSkill is a skill and the factor Multiple_Try_Get_Skill_Experience_by_Doing
// gives its experience.
type expSkill struct {
	skill  int
	factor float64
}

// multipleTrySkillExperience implements
// mstd_character.Multiple_Try_Get_Skill_Experience_by_Doing: the character
// gains experience in the first of skills that can take it, or else, when
// adventuring is the default, a 25th of it in adventuring.
func multipleTrySkillExperience(ctx context.Context, db DB, gameID int64, rng *random.RNG, charID int64, testLevel float64, opposed, adventuringDefault bool, skills ...expSkill) (bool, error) {
	for _, s := range skills {
		gained, err := skillExperienceByDoing(ctx, db, gameID, rng, charID, testLevel, s.skill, expByDoing{factor: s.factor, opposed: opposed})
		if err != nil || gained {
			return gained, err
		}
	}
	if !adventuringDefault {
		return false, nil
	}
	return skillExperienceByDoing(ctx, db, gameID, rng, charID, testLevel, SkillAdventuring, expByDoing{factor: adventuringAsDefaultSkill, opposed: opposed})
}
