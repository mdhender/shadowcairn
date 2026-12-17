package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"app/game/calendar"
	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

// Skill IDs from mstd_character_constants and the skills table.
const (
	SkillAdventuring     = 2
	SkillHealingMedicine = 15
	SkillHunting         = 16
	SkillTeaching        = 38
)

// Resting & healing constants from mstd_character and msim_character_actions_healing.
const (
	freshnessRestingLeftover     = 0.001
	minSkillLevelToHeal          = 1.0
	adventuringToHealingModifier = 0.6
	baseTreatmentHealPerDay      = 0.35
)

// CharacterState holds the core mutable and read-only fields of a character
// needed by character action routines (mstd_character).
type CharacterState struct {
	ID                int64
	GameID            int64
	NameEN            string
	NameDE            string
	PositionID        int64
	RaceID            int64
	ClassID           int64
	ClassLevel        float64
	Age               float64
	Constitution      float64
	Intelligence      float64
	Strength          float64
	Agility           float64
	Perception        float64
	Charisma          float64
	Willpower         float64
	CurrentHealth     float64
	CurrentFreshness  float64
	CurrentSoulHealth float64
	TimeLeft          float64
	SeparatedSoul     bool
	SoulMaterializing bool
	Hospitalized      bool
	Enslaved          bool
	Imprisoned        bool
	CurrentlyMoving   bool
	GroupID           int64
	HabitationID      int64
	BuildingID        int64
	MapID             int64
	XCoord            int64
	YCoord            int64
	RaceMaturityAge   float64
	RaceIntelligence  float64
}

// LoadCharacterState fetches a character's core state and race baselines.
func LoadCharacterState(ctx context.Context, db DB, gameID, charID int64) (CharacterState, error) {
	var c CharacterState
	var sep, mat, hosp, ensl, impr, mov int
	err := db.QueryRowContext(ctx, `
		SELECT c.id, c.game_id,
		       COALESCE(c.name_presented, c.first_name, ''),
		       COALESCE(c.name_presented_german, c.first_name, ''),
		       COALESCE(c.ordering_game_position, 0),
		       COALESCE(c.race_id, 0),
		       COALESCE(c.character_class_id, 0),
		       COALESCE(c.class_level, 1),
		       COALESCE(c.age, 20),
		       COALESCE(c.constitution, 3),
		       COALESCE(c.intelligence, 3),
		       COALESCE(c.strength, 3),
		       COALESCE(c.agility, 3),
		       COALESCE(c.perception, 3),
		       COALESCE(c.charisma, 3),
		       COALESCE(c.willpower, 3),
		       COALESCE(c.current_health, 0),
		       COALESCE(c.current_freshness, 0),
		       COALESCE(c.current_soul_health, 1),
		       COALESCE(c.time_left, 0),
		       COALESCE(c.separated_soul, 0),
		       COALESCE(c.soul_materializing, 0),
		       COALESCE(c.hospitalized, 0),
		       COALESCE(c.enslaved, 0),
		       COALESCE(c.imprisoned, 0),
		       COALESCE(c.currently_moving, 0),
		       COALESCE(c.group_id, 0),
		       COALESCE(c.habitation_id, 0),
		       COALESCE(c.building_id, 0),
		       COALESCE(c.body_map_id, 0),
		       COALESCE(c.body_x_coord_id, 0),
		       COALESCE(c.body_y_coord_id, 0),
		       COALESCE(r.maturity_age, 16),
		       COALESCE(r.intelligence, 3)
		FROM characters c
		LEFT JOIN races r ON r.game_id = c.game_id AND r.id = c.race_id
		WHERE c.game_id = ? AND c.id = ?
	`, gameID, charID).Scan(
		&c.ID, &c.GameID, &c.NameEN, &c.NameDE, &c.PositionID,
		&c.RaceID, &c.ClassID, &c.ClassLevel, &c.Age,
		&c.Constitution, &c.Intelligence, &c.Strength, &c.Agility,
		&c.Perception, &c.Charisma, &c.Willpower,
		&c.CurrentHealth, &c.CurrentFreshness, &c.CurrentSoulHealth, &c.TimeLeft,
		&sep, &mat, &hosp, &ensl, &impr, &mov,
		&c.GroupID, &c.HabitationID, &c.BuildingID,
		&c.MapID, &c.XCoord, &c.YCoord,
		&c.RaceMaturityAge, &c.RaceIntelligence,
	)
	if err != nil {
		return CharacterState{}, err
	}
	c.SeparatedSoul = sep != 0
	c.SoulMaterializing = mat != 0
	c.Hospitalized = hosp != 0
	c.Enslaved = ensl != 0
	c.Imprisoned = impr != 0
	c.CurrentlyMoving = mov != 0
	return c, nil
}

// AttributeExpEffectFactor implements mstd_character.Attribute_Exp_Effect_Factor.
func AttributeExpEffectFactor(base, attrVal float64, reverse bool) float64 {
	exp := attrVal - mediumAttribute
	if reverse {
		exp = -exp
	}
	return math.Pow(base, exp)
}

// FreshnessAfterResting implements mstd_character.Freshness_after_Resting.
// days is the resting duration in game days (1 day = 86400 seconds).
func FreshnessAfterResting(days, currentFreshness, constitution float64) float64 {
	if days <= 0 {
		return random.Clamp(currentFreshness, 0, 1)
	}
	if currentFreshness >= 1 {
		return 1
	}
	factor := AttributeEffectFactor(constitution)
	rem := math.Pow(freshnessRestingLeftover, days*factor) * (1 - currentFreshness)
	return random.Clamp(1-rem, 0, 1)
}

// ComputeAbleness computes mstd_character.Current_Ableness from a CharacterState.
func ComputeAbleness(c CharacterState) float64 {
	if !c.SeparatedSoul && c.CurrentHealth <= 0 {
		return 0
	}
	ableness := 1.0
	if c.RaceMaturityAge > 0 && c.Age < c.RaceMaturityAge {
		ableness *= math.Max(0, c.Age/c.RaceMaturityAge)
	}
	fresh := math.Max(0, c.CurrentFreshness)
	if !c.SeparatedSoul && !c.SoulMaterializing {
		if c.CurrentHealth <= 0 {
			return 0
		}
		ableness *= math.Sqrt(fresh) * c.CurrentHealth
	} else {
		if c.CurrentSoulHealth <= 0 {
			return 0
		}
		ableness *= math.Sqrt(fresh) * c.CurrentSoulHealth
	}
	return random.Clamp(ableness, 0, 1)
}

// CurrentAbleness loads the character and returns its Current_Ableness in [0, 1].
func CurrentAbleness(ctx context.Context, db DB, gameID, charID int64) (float64, error) {
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil {
		return 0, err
	}
	return ComputeAbleness(c), nil
}

// EffectiveSkillLevel returns a character's effective skill level for skillID
// (0 if not known or momentarily forgotten).
func EffectiveSkillLevel(ctx context.Context, db DB, gameID, charID int64, skillID int) (float64, error) {
	var lvl float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(effective_skill_level, 0)
		FROM character_x_skills
		WHERE game_id = ? AND character_id = ? AND skill_id = ? AND COALESCE(momentarily_forgotten, 0) = 0
	`, gameID, charID, skillID).Scan(&lvl)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return lvl, err
}

// MultipleEffSkillLevel implements mstd_character.Multiple_Eff_Skill_Level
// for a primary skill with a scaled fallback secondary skill.
func MultipleEffSkillLevel(ctx context.Context, db DB, gameID, charID int64, primarySkillID, secondarySkillID int, secondaryFactor float64) (float64, error) {
	p, err := EffectiveSkillLevel(ctx, db, gameID, charID, primarySkillID)
	if err != nil {
		return 0, err
	}
	s, err := EffectiveSkillLevel(ctx, db, gameID, charID, secondarySkillID)
	if err != nil {
		return 0, err
	}
	return math.Max(p, s*secondaryFactor), nil
}

// Constants of mstd_character's skill tests.
const (
	evenChanceSkillDiff  = 1.0 // cn_EVEN_CHANCE_SKILL_DIFF
	routineSuccessChance = 0.9 // cn_ROUTINE_SUCCESS_CHANCE
)

// UnopposedSkillTestProb implements mstd_character.Unopposed_Skill_Test_Prob:
// the chance of a skill test of skillLevel against difficulty. A skill one
// level short of the difficulty has an even chance, and a skill equal to it
// succeeds routinely, nine times in ten.
func UnopposedSkillTestProb(skillLevel, difficulty float64) float64 {
	return random.SharpJumpProbability(skillLevel-difficulty, -evenChanceSkillDiff, 0, routineSuccessChance)
}

// OpposedSkillTestProb implements mstd_character.Opposed_Skill_Test_Prob:
// the chance of skillLevel beating an opposing skill. Equal skills have an
// even chance, and one level more succeeds nine times in ten.
func OpposedSkillTestProb(skillLevel, opposing float64) float64 {
	return random.SharpJumpProbability(skillLevel-opposing, 0, evenChanceSkillDiff, routineSuccessChance)
}

// Constants of mstd_character.Personal_Luck.
const (
	luckyNumber    = 17  // gci_LUCKY_NUMBER
	unluckyNumber  = 13  // gci_UNLUCKY_NUMBER
	luckOnLuckyDay = 0.5 // cn_INCREASED_LUCK_ON_LUCKY_DAY
	warpedLuckBase = 1.5 // cn_WARPED_LUCK_FACTOR_BASE
)

// personalLuck implements mstd_character.Personal_Luck with a medium luck
// level: a roll where low is good, warped toward luck on the 17th day or in
// the 17th month and away from it on the 13th.
func personalLuck(rng *random.RNG, cal calendar.Calendar, date int) float64 {
	luck := mediumAttribute
	for _, n := range []int{cal.DayOfMonth(date), cal.MonthOf(date)} {
		switch n {
		case luckyNumber:
			luck += luckOnLuckyDay
		case unluckyNumber:
			luck -= luckOnLuckyDay
		}
	}
	if luck == mediumAttribute {
		return rng.Roll()
	}
	return math.Pow(rng.Roll(), math.Pow(warpedLuckBase, luck-mediumAttribute))
}

// parseObjectArg parses a canonical order reference ("c#93012", "g#93003", "u#5", or "93012").
func parseObjectArg(v orders.Value, defaultType int) (objType int, id int64) {
	s := strings.TrimSpace(v.String())
	if s == "" {
		return 0, 0
	}
	objType = defaultType
	if prefix, rest, ok := strings.Cut(s, "#"); ok {
		switch strings.ToLower(strings.TrimSpace(prefix)) {
		case "c":
			objType = int(objects.Character)
		case "g":
			objType = int(objects.Group)
		case "u", "su", "s", "so":
			objType = int(objects.SoldierUnit)
		case "h", "ha":
			objType = int(objects.Habitation)
		case "b", "gd":
			objType = int(objects.Building)
		case "d", "du":
			objType = int(objects.Dungeon)
		case "i":
			objType = int(objects.Item)
		case "sk", "f":
			objType = int(objects.Skill)
		}
		s = strings.TrimSpace(rest)
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, 0
	}
	return objType, n
}

// gobPositionID returns the position that orders objType id, or 0 when the object does not exist.
func gobPositionID(ctx context.Context, db DB, gameID int64, objType int, id int64) (int64, error) {
	var query string
	switch objType {
	case int(objects.Character):
		query = `SELECT COALESCE(ordering_game_position, 0) FROM characters WHERE game_id = ? AND id = ?`
	case int(objects.Group):
		query = `SELECT COALESCE(ordering_game_position, 0) FROM groups WHERE game_id = ? AND id = ?`
	case int(objects.SoldierUnit):
		query = `
			SELECT COALESCE(g.ordering_game_position, 0)
			FROM soldier_units su
			JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
			WHERE su.game_id = ? AND su.id = ?
		`
	default:
		return 0, nil
	}
	var posID int64
	err := db.QueryRowContext(ctx, query, gameID, id).Scan(&posID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return posID, err
}

// GetGOBTimeLeft returns the time left of a character, group or soldier unit
// (orders.GOBTimeLeft), or 0 for other objects.
func GetGOBTimeLeft(ctx context.Context, db DB, gameID int64, objType int, id int64) (float64, error) {
	switch objType {
	case int(objects.Character), int(objects.Group), int(objects.SoldierUnit):
		return orders.GOBTimeLeft(ctx, db, gameID, objects.New(objects.Type(objType), id))
	}
	return 0, nil
}

// ReduceGOBTimeLeft implements mstd_game_object.Reduce_GOBs_Time_Left: it
// subtracts usedDays from every person of a character, group or soldier unit
// (objects.Persons), the same persons GetGOBTimeLeft reads.
func ReduceGOBTimeLeft(ctx context.Context, db DB, gameID int64, objType int, id int64, usedDays float64) error {
	if usedDays <= 0 {
		return nil
	}
	persons, err := objects.Persons(ctx, db, gameID, objects.New(objects.Type(objType), id))
	if err != nil {
		return err
	}
	for _, p := range persons {
		query := `UPDATE characters SET time_left = COALESCE(time_left, 0) - ? WHERE game_id = ? AND id = ?`
		if p.Type == objects.SoldierUnit {
			query = `UPDATE soldier_units SET time_left = COALESCE(time_left, 0) - ? WHERE game_id = ? AND id = ?`
		}
		if _, err := db.ExecContext(ctx, query, usedDays, gameID, p.ID); err != nil {
			return err
		}
	}
	return nil
}

func groupMemberIDs(ctx context.Context, db DB, gameID, groupID int64) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id FROM characters
		WHERE game_id = ? AND group_id = ? AND COALESCE(current_health, 0) > 0
		ORDER BY id
	`, gameID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// queryIDs runs a query whose first column is an ID and returns the IDs in row order.
func queryIDs(ctx context.Context, db DB, query string, args ...any) ([]int64, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func groupLocation(ctx context.Context, db DB, gameID, groupID int64) (mapID, x, y, habID, bldID int64, err error) {
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0),
		       COALESCE(habitation_id, 0), COALESCE(building_id, 0)
		FROM groups WHERE game_id = ? AND id = ?
	`, gameID, groupID).Scan(&mapID, &x, &y, &habID, &bldID)
	if err == nil && mapID <= 0 && habID > 0 {
		mapID, x, y, err = habitationCoords(ctx, db, gameID, habID, mapID, x, y)
	}
	return
}

// characterEffectiveLocation returns where c is: its group's location when the group has one,
// otherwise its own.
func characterEffectiveLocation(ctx context.Context, db DB, c CharacterState) (mapID, x, y, habID, bldID int64, err error) {
	if c.GroupID > 0 {
		m, gx, gy, h, b, err := groupLocation(ctx, db, c.GameID, c.GroupID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, 0, 0, 0, 0, err
		}
		if err == nil && (m > 0 || h > 0) {
			return m, gx, gy, h, b, nil
		}
	}
	mapID, x, y, habID, bldID = c.MapID, c.XCoord, c.YCoord, c.HabitationID, c.BuildingID
	if mapID <= 0 && habID > 0 {
		mapID, x, y, err = habitationCoords(ctx, db, c.GameID, habID, mapID, x, y)
	}
	return mapID, x, y, habID, bldID, err
}

// habitationCoords returns the map coordinates of habID, or mapID, x and y unchanged when the
// habitation does not exist.
func habitationCoords(ctx context.Context, db DB, gameID, habID, mapID, x, y int64) (int64, int64, int64, error) {
	hm, hx, hy := mapID, x, y
	err := db.QueryRowContext(ctx, `SELECT COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0) FROM habitations WHERE game_id = ? AND id = ?`, gameID, habID).Scan(&hm, &hx, &hy)
	if errors.Is(err, sql.ErrNoRows) {
		return mapID, x, y, nil
	}
	if err != nil {
		return 0, 0, 0, err
	}
	return hm, hx, hy, nil
}

// RegisterAllActions registers all ported simulation action handlers on exec.
func RegisterAllActions(exec *orders.Executor, rng *random.RNG) {
	if rng == nil {
		rng = random.New()
	}
	exec.RNG = rng
	exec.Register("REST", ActionRest)
	exec.Register("TRWO", makeTreatWoundsAction(rng))
	exec.Register("TRN", makeTrainAction(rng))
	exec.Register("TEAC", ActionTeach)
	exec.Register("ODDJ", makeOddJobsAction(rng))
	exec.Register("FOR", makeForageAction(rng))
	exec.Register("MOV", ActionMove)
	exec.Register("MOVT", ActionMoveTo)
	exec.Register("ENTH", ActionEnterHabitation)
	exec.Register("EXIH", ActionExitHabitation)
	exec.Register("ENTB", ActionEnterBuilding)
	exec.Register("EXIB", ActionExitBuilding)
	exec.Register("FIND", makeFindAction(rng))
	exec.Register("JOGR", ActionJoinGroup)
	exec.Register("LEGR", ActionLeaveGroup)
	exec.Register("SEFG", ActionSeparateFromGroup)
	exec.Register("SWPG", ActionSwitchParentGroup)
	exec.Register("CGRP", ActionCreateGroup)
	exec.Register("DGRP", ActionDissolveGroup)
	exec.Register("APLD", ActionAppointLeader)
	exec.Register("REOR", ActionRevokeOrders)
	exec.Register("REAO", ActionRevokeAllOrders)
	exec.Register("SEND", ActionSendMessage)
	exec.Register("ADTY", ActionAssignDuty)
	exec.Register("RDTY", ActionRelieveDuty)
	exec.Register("SETC", ActionSetCharacterParam)
	exec.Register("SETG", ActionSetGroupParam)
	exec.Register("SETP", ActionSetPositionParam)
	exec.Register("SETA", ActionSetAccountParam)
	exec.Register("EXAH", ActionExamineHabitation)
	exec.Register("EXAB", ActionExamineBuilding)
	exec.Register("EXAI", ActionExamineItem)
	exec.Register("VTAV", makeVisitTavernsAction(rng))
	exec.Register("VBUI", ActionVisitBuilding)
	exec.Register("CHAT", ActionChat)
	exec.Register("RVKN", ActionRevealKnowledge)
	exec.Register("HIRE", makeHireAction(rng))
	exec.Register("DISM", ActionDismiss)
	exec.Register("BFR", makeDiplomaticAction("BFR", rng))
	exec.Register("CONV", makeDiplomaticAction("CONV", rng))
	exec.Register("BRB", makeDiplomaticAction("BRB", rng))
	exec.Register("THRT", makeDiplomaticAction("THRT", rng))
	exec.Register("SEDC", makeDiplomaticAction("SEDC", rng))
	exec.Register("STEL", makeStealAction(rng))
	exec.Register("SPY", makeSpyAction(rng))
	exec.Register("ASS", makeAssassinateAction(rng))
	exec.Register("KIDN", makeCaptureAction("KIDN", rng))
	exec.Register("CAPT", makeCaptureAction("CAPT", rng))
	exec.Register("ARR", makeCaptureAction("ARR", rng))
	exec.Register("ESC", makeEscapeAction(rng))
	exec.Register("FREE", ActionFree)
	exec.Register("RSC", makeRescueAction(rng))
	exec.Register("TRIT", ActionTransferItem)
	exec.Register("DITM", ActionDestroyItem)
	exec.Register("EQUP", ActionEquip)
	exec.Register("CRIT", ActionCraftItem)
	exec.Register("MARK", ActionMarketPrices)
	exec.Register("BUY", ActionBuy)
	exec.Register("SELL", ActionSell)
	exec.Register("EXDU", makeExploreDungeonAction(rng))
	exec.Register("EXID", ActionExitDungeon)
	exec.Register("QUQU", ActionQueryQuest)
	exec.Register("CLRW", ActionClaimReward)
	exec.Register("TACT", ActionSetTactic)
	exec.Register("ATK", makeAttackAction(false, rng))
	exec.Register("AMBU", makeAttackAction(true, rng))
	exec.Register("STRP", makeRaidAction("STRP", rng))
	exec.Register("PLND", makeRaidAction("PLND", rng))
	exec.Register("TRSO", ActionTransferSoldierUnit)
	exec.Register("SPSO", ActionSplitSoldierUnit)
	exec.Register("COSO", ActionCombineSoldierUnits)
	exec.Register("CASP", makeCastSpellAction(rng))
	exec.Register("CAIS", makeCastItemSpellAction(rng))
	exec.Register("CHRT", ActionChart)
	exec.Register("SPAC", ActionSpecialAction)
}

// ActionRest implements myr_REST / msim_character_actions_healing.Rest.
func ActionRest(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "REST missing executor"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "REST invalid executor"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "executor does not belong to position"}
	}
	avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if avail <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{}, restCheck, env.Executor); !ok {
		return res
	}

	days := 1.0
	if len(args) > idx+1 && !args[idx+1].IsNull() && args[idx+1].Float64() > 0 {
		days = args[idx+1].Float64()
	}
	if days > avail {
		days = avail
	}

	rested := 0
	var namesEN, namesDE []string
	switch objType {
	case int(objects.Character):
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || c.CurrentHealth <= 0 || c.CurrentlyMoving || c.Enslaved || c.Hospitalized {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "character cannot rest"}
		}
		newFresh := FreshnessAfterResting(days, c.CurrentFreshness, c.Constitution)
		if _, err := db.ExecContext(ctx, `UPDATE characters SET current_freshness = ? WHERE game_id = ? AND id = ?`, newFresh, gameID, c.ID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		namesEN = append(namesEN, c.NameEN)
		namesDE = append(namesDE, c.NameDE)
		rested++
	case int(objects.Group):
		members, err := groupMemberIDs(ctx, db, gameID, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		for _, cid := range members {
			c, err := LoadCharacterState(ctx, db, gameID, cid)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if c.CurrentlyMoving || c.Enslaved || c.Hospitalized {
				continue
			}
			newFresh := FreshnessAfterResting(days, c.CurrentFreshness, c.Constitution)
			if _, err := db.ExecContext(ctx, `UPDATE characters SET current_freshness = ? WHERE game_id = ? AND id = ?`, newFresh, gameID, c.ID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			namesEN = append(namesEN, c.NameEN)
			namesDE = append(namesDE, c.NameDE)
			rested++
		}
	case int(objects.SoldierUnit):
		var fresh, con float64
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(su.freshness, 0), COALESCE(r.constitution, 3)
			FROM soldier_units su
			LEFT JOIN soldier_types st ON st.game_id = su.game_id AND st.id = su.soldier_type_id
			LEFT JOIN races r ON r.game_id = st.game_id AND r.id = st.race_id
			WHERE su.game_id = ? AND su.id = ?
		`, gameID, objID).Scan(&fresh, &con)
		if errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "soldier unit not found"}
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		newFresh := FreshnessAfterResting(days, fresh, con)
		if _, err := db.ExecContext(ctx, `UPDATE soldier_units SET freshness = ? WHERE game_id = ? AND id = ?`, newFresh, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		rested++
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported REST executor"}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, days); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if rested == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID}
	}

	if objType == int(objects.Character) {
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s rested for %.2f day(s) and regained freshness.", strings.Join(namesEN, ", "), days),
			fmt.Sprintf("%s ruhte %.2f Tag(e) lang und gewann Frische zurück.", strings.Join(namesDE, ", "), days),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}

	return orders.ActionResult{
		Status:       orders.StatusSuccessful,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}

func makeTreatWoundsAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "TRWO missing healer or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, healerID := parseObjectArg(args[idx], int(objects.Character))
		targetType, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		if healerID <= 0 || targetID <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "TRWO invalid healer or target"}
		}
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), healerID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: healerID, Message: "healer does not belong to position"}
		}
		healer, err := LoadCharacterState(ctx, db, gameID, healerID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || healer.CurrentHealth <= 0 || healer.Enslaved || healer.Hospitalized || healer.Imprisoned {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: healerID, Message: "healer unavailable"}
		}
		if healer.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: healerID, Message: "not enough time left"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: healerID}, objects.Object{Type: objects.Type(targetType), ID: targetID}, treatWoundsCheck, env.Executor); !ok {
			return res
		}
		// Searching for the target took time.
		if healer.TimeLeft, err = GetGOBTimeLeft(ctx, db, gameID, int(objects.Character), healerID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		days := 1.0
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > healer.TimeLeft {
			days = healer.TimeLeft
		}

		// Resolve patient list (single character or group).
		var patientIDs []int64
		switch targetType {
		case int(objects.Character):
			patientIDs = []int64{targetID}
		case int(objects.Group):
			patientIDs, err = groupMemberIDs(ctx, db, gameID, targetID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		default:
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: healerID, Message: "TRWO target must be character or group"}
		}

		// Verify healer and target are in the same area.
		hm, hx, hy, _, _, err := characterEffectiveLocation(ctx, db, healer)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		var patients []CharacterState
		totalLoss := 0.0
		for _, pid := range patientIDs {
			p, err := LoadCharacterState(ctx, db, gameID, pid)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err != nil || p.CurrentHealth <= 0 {
				continue
			}
			pm, px, py, _, _, err := characterEffectiveLocation(ctx, db, p)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if hm > 0 && pm > 0 && (hm != pm || hx != px || hy != py) {
				continue
			}
			patients = append(patients, p)
			if p.CurrentHealth < 1 {
				totalLoss += 1 - p.CurrentHealth
			}
		}

		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), healerID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if len(patients) == 0 {
			return orders.ActionResult{Status: orders.StatusHalfSuccessful, ExecutorType: int(objects.Character), ExecutorID: healerID, Message: "no reachable patients"}
		}
		if totalLoss <= 0 {
			if err := insertCharacterEventReport(ctx, db, gameID, healerID, env.Executor.Day,
				fmt.Sprintf("%s found no wounded patients to treat.", healer.NameEN),
				fmt.Sprintf("%s fand keine Verwundeten zu behandeln.", healer.NameDE),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: healerID}
		}

		skillLevel, err := MultipleEffSkillLevel(ctx, db, gameID, healerID, SkillHealingMedicine, SkillAdventuring, adventuringToHealingModifier)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if skillLevel < minSkillLevelToHeal {
			if err := insertCharacterEventReport(ctx, db, gameID, healerID, env.Executor.Day,
				fmt.Sprintf("%s lacked sufficient healing skill to treat wounds.", healer.NameEN),
				fmt.Sprintf("%s fehlte die nötige Heilkunde-Fertigkeit, um Wunden zu behandeln.", healer.NameDE),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: healerID}
		}

		healerAbleness := ComputeAbleness(healer)
		successes := 0
		failures := 0
		for _, p := range patients {
			loss := 1 - p.CurrentHealth
			if loss <= 0 {
				continue
			}
			timePerChar := loss * (days / totalLoss)
			prob := UnopposedSkillTestProb(skillLevel*healerAbleness, 1.5+loss*2.0)
			if rng.Rnd64() <= prob {
				healAmount := math.Min(loss, baseTreatmentHealPerDay*timePerChar*(skillLevel/2.0)*healerAbleness)
				newHealth := random.Clamp(p.CurrentHealth+healAmount, 0, 1)
				if _, err := db.ExecContext(ctx, `UPDATE characters SET current_health = ? WHERE game_id = ? AND id = ?`, newHealth, gameID, p.ID); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				successes++
			} else {
				failures++
			}
		}

		if err := insertCharacterEventReport(ctx, db, gameID, healerID, env.Executor.Day,
			fmt.Sprintf("%s treated wounds (%d succeeded, %d failed).", healer.NameEN, successes, failures),
			fmt.Sprintf("%s behandelte Wunden (%d erfolgreich, %d fehlgeschlagen).", healer.NameDE, successes, failures),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		status := orders.StatusHalfSuccessful
		if successes > failures {
			status = orders.StatusSuccessful
		} else if successes < failures {
			status = orders.StatusUnsuccessful
		}
		return orders.ActionResult{
			Status:       status,
			ExecutorType: int(objects.Character),
			ExecutorID:   healerID,
		}
	}
}
