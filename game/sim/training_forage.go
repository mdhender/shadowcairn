package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

// Skill IDs for training, odd jobs, and foraging.
const (
	SkillForaging = 13
	SkillTrading  = 44
)

const (
	baseTrainingExpPerDay     = 20.0
	baseOddJobsPayPerDay      = 8.0
	illegalOddJobsPayModifier = 1.5
	baseForageYieldPerDay     = 2.0
)

// makeTrainAction implements myr_TRaiN (TRN) / msim_character_actions_training.Train.
// Runtime args: [0]=pupil, [1]=skill/language, [2]=teacher (optional), [3]=days (optional),
// [4]=pure_training_time (optional), [5]=max_salary (optional).
func makeTrainAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "TRN missing pupil or skill"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		pupilType, pupilID := parseObjectArg(args[idx], int(objects.Character))
		_, skillID := parseObjectArg(args[idx+1], int(objects.Skill))
		if pupilID <= 0 || skillID <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "TRN invalid pupil or skill"}
		}
		ownerPos, err := gobPositionID(ctx, db, gameID, pupilType, pupilID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: pupilType, ExecutorID: pupilID, Message: "pupil does not belong to position"}
		}
		avail, err := GetGOBTimeLeft(ctx, db, gameID, pupilType, pupilID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if avail <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: pupilType, ExecutorID: pupilID, Message: "not enough time left"}
		}

		var teacherType int
		var teacherID int64
		if len(args) > idx+2 && !args[idx+2].IsNull() {
			teacherType, teacherID = parseObjectArg(args[idx+2], int(objects.Character))
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(pupilType), ID: pupilID}, objects.Object{Type: objects.Type(teacherType), ID: teacherID}, trainCheck, env.Executor); !ok {
			return res
		}
		// Searching for the target took time.
		if avail, err = GetGOBTimeLeft(ctx, db, gameID, pupilType, pupilID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		days := 1.0
		if len(args) > idx+3 && !args[idx+3].IsNull() && args[idx+3].Float64() > 0 {
			days = args[idx+3].Float64()
		}
		if days > avail {
			days = avail
		}
		maxSalary := -1.0
		if len(args) > idx+5 && !args[idx+5].IsNull() {
			maxSalary = args[idx+5].Float64()
		}

		// Determine teacher bonus & salary if a teacher is specified.
		teacherMult := 1.0
		salaryPerDay := 0.0
		if teacherID > 0 {
			switch teacherType {
			case int(objects.Character):
				tSkill, err := EffectiveSkillLevel(ctx, db, gameID, teacherID, int(skillID))
				if err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				if tSkill > 0 {
					teacherMult = 1.0 + math.Min(2.0, tSkill*0.25)
				}
				err = db.QueryRowContext(ctx, `
					SELECT COALESCE(salary, 0) FROM teaches WHERE game_id = ? AND teacher_id = ? AND object_id = ?
				`, gameID, teacherID, skillID).Scan(&salaryPerDay)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
			case int(objects.Building):
				var rep float64
				err := db.QueryRowContext(ctx, `SELECT COALESCE(reputation, 1) FROM buildings WHERE game_id = ? AND id = ?`, gameID, teacherID).Scan(&rep)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				teacherMult = 1.0 + math.Min(1.5, math.Max(0, rep)*0.3)
			}
		}

		if maxSalary >= 0 && salaryPerDay*days > maxSalary {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: pupilType, ExecutorID: pupilID, Message: "teacher salary exceeds maximum"}
		}

		var pupilIDs []int64
		switch pupilType {
		case int(objects.Character):
			pupilIDs = []int64{pupilID}
		case int(objects.Group):
			var err error
			pupilIDs, err = groupMemberIDs(ctx, db, gameID, pupilID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		default:
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: pupilType, ExecutorID: pupilID, Message: "unsupported TRN pupil type"}
		}

		trained := 0
		for _, cid := range pupilIDs {
			c, err := LoadCharacterState(ctx, db, gameID, cid)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err != nil || c.CurrentHealth <= 0 || c.CurrentlyMoving {
				continue
			}
			if salaryPerDay*days > 0 {
				paid, err := DeductMoneyFromCharacter(ctx, db, gameID, cid, salaryPerDay*days)
				if err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				if !paid {
					continue
				}
				if teacherType == int(objects.Character) && teacherID > 0 {
					if err := AddItemToCharacter(ctx, db, gameID, teacherID, ItemShilling, salaryPerDay*days); err != nil {
						return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
					}
				}
			}
			abl := ComputeAbleness(c)
			intFactor := AttributeEffectFactor(c.Intelligence)
			expGain := baseTrainingExpPerDay * days * abl * intFactor * teacherMult * random.RandomVariation(0.15, rng.Rnd64())
			newLvl, err := GainSkillExperience(ctx, db, gameID, cid, int(skillID), expGain)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			trained++
			if err := insertCharacterEventReport(ctx, db, gameID, cid, env.Executor.Day,
				fmt.Sprintf("%s trained skill #%d for %.2f day(s) (effective level %.2f).", c.NameEN, skillID, days, newLvl),
				fmt.Sprintf("%s trainierte Fertigkeit Nr. %d für %.2f Tag(e) (effektive Stufe %.2f).", c.NameDE, skillID, days, newLvl),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		}

		if err := ReduceGOBTimeLeft(ctx, db, gameID, pupilType, pupilID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if trained == 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: pupilType, ExecutorID: pupilID}
		}
		return orders.ActionResult{
			Status:       orders.StatusSuccessful,
			ExecutorType: pupilType,
			ExecutorID:   pupilID,
		}
	}
}

// ActionTeach implements myr_TEACh (TEAC) / msim_character_actions_training.
// Runtime args: [0]=teacher, [1]=skill, [2]=days (optional), [3]=salary (optional), [4]=capacity (optional).
func ActionTeach(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "TEAC missing teacher or skill"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, teacherID := parseObjectArg(args[idx], int(objects.Character))
	_, skillID := parseObjectArg(args[idx+1], int(objects.Skill))
	if teacherID <= 0 || skillID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "TEAC invalid teacher or skill"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), teacherID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: teacherID, Message: "teacher does not belong to position"}
	}
	teacher, err := LoadCharacterState(ctx, db, gameID, teacherID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || teacher.CurrentHealth <= 0 || teacher.CurrentlyMoving {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: teacherID, Message: "teacher unavailable"}
	}
	if teacher.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: teacherID, Message: "not enough time left"}
	}

	days := 1.0
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
		days = args[idx+2].Float64()
	}
	if days > teacher.TimeLeft {
		days = teacher.TimeLeft
	}
	salary := 0.0
	if len(args) > idx+3 && !args[idx+3].IsNull() && args[idx+3].Float64() >= 0 {
		salary = args[idx+3].Float64()
	}
	capacity := 5.0
	if len(args) > idx+4 && !args[idx+4].IsNull() && args[idx+4].Float64() > 0 {
		capacity = args[idx+4].Float64()
	}

	teacherSkill, err := EffectiveSkillLevel(ctx, db, gameID, teacherID, int(skillID))
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if teacherSkill <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: teacherID, Message: "teacher does not know skill"}
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO teaches (game_id, teacher_id, order_to_be_executed_id, module_date, teach_skill, object_id, time, salary, teach_capacity_left, last_day_teached, last_day_capacity, current_day_amount)
		VALUES (?, ?, ?, ?, 1, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(game_id, teacher_id) DO UPDATE SET
			order_to_be_executed_id = excluded.order_to_be_executed_id,
			module_date = excluded.module_date,
			object_id = excluded.object_id,
			time = excluded.time,
			salary = excluded.salary,
			teach_capacity_left = excluded.teach_capacity_left,
			last_day_teached = excluded.last_day_teached,
			current_day_amount = excluded.current_day_amount
	`, gameID, teacherID, env.Order.ID, env.Executor.Day, skillID, days, salary, capacity, env.Executor.Day, capacity, days)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), teacherID, days); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := insertCharacterEventReport(ctx, db, gameID, teacherID, env.Executor.Day,
		fmt.Sprintf("%s offered instruction in skill #%d for %.2f day(s).", teacher.NameEN, skillID, days),
		fmt.Sprintf("%s bot Unterricht in Fertigkeit Nr. %d für %.2f Tag(e) an.", teacher.NameDE, skillID, days),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	return orders.ActionResult{
		Status:       orders.StatusSuccessful,
		ExecutorType: int(objects.Character),
		ExecutorID:   teacherID,
	}
}

// makeOddJobsAction implements myr_ODD_Jobs (ODDJ) / msim_character_actions.Odd_Jobs.
// Runtime args: [0]=character, [1]=days (optional), [2]=illegal (optional), [3]=urgent (optional).
func makeOddJobsAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "ODDJ missing character"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, charID := parseObjectArg(args[idx], int(objects.Character))
		if charID <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "ODDJ invalid character"}
		}
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "character does not belong to position"}
		}
		c, err := LoadCharacterState(ctx, db, gameID, charID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || c.CurrentHealth <= 0 || c.CurrentlyMoving || c.Enslaved || c.Hospitalized || c.Imprisoned {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "character unavailable for odd jobs"}
		}
		if c.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "not enough time left"}
		}
		worker := objects.Object{Type: objects.Character, ID: charID}
		location, err := locationOfUntil(ctx, db, gameID, worker, objects.Habitation, objects.Area, objects.Group, objects.Building, objects.Dungeon)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, worker, objects.Object{}, oddJobsCheck.at(location), env.Executor); !ok {
			return res
		}

		days := 1.0
		if len(args) > idx+1 && !args[idx+1].IsNull() && args[idx+1].Float64() > 0 {
			days = args[idx+1].Float64()
		}
		if days > c.TimeLeft {
			days = c.TimeLeft
		}
		illegal := len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Bool()

		abl := ComputeAbleness(c)
		tradeSkill, err := MultipleEffSkillLevel(ctx, db, gameID, charID, SkillTrading, SkillAdventuring, 0.5)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		skillBonus := 1.0 + 0.15*tradeSkill
		attrBonus := (AttributeEffectFactor(c.Strength) + AttributeEffectFactor(c.Charisma)) / 2.0
		pay := baseOddJobsPayPerDay * days * abl * skillBonus * attrBonus * random.RandomVariation(0.25, rng.Rnd64())
		if illegal {
			pay *= illegalOddJobsPayModifier
		}
		earned := math.Round(pay*10) / 10
		if earned < 0 {
			earned = 0
		}

		if err := AddItemToCharacter(ctx, db, gameID, charID, ItemShilling, earned); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
			fmt.Sprintf("%s worked odd jobs for %.2f day(s) and earned %.1f shilling(s).", c.NameEN, days, earned),
			fmt.Sprintf("%s verrichtete Gelegenheitsarbeiten für %.2f Tag(e) und verdiente %.1f Schilling.", c.NameDE, days, earned),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		return orders.ActionResult{
			Status:       orders.StatusSuccessful,
			ExecutorType: int(objects.Character),
			ExecutorID:   charID,
		}
	}
}

// makeForageAction implements myr_FORage (FOR) / msim_character_actions.Forage.
// Runtime args: [0]=forager (char/group), [1]=days (optional), [2]=urgent (optional), [3]=fields (optional), [4]=legal_only (optional).
func makeForageAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "FOR missing forager"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		objType, objID := parseObjectArg(args[idx], int(objects.Character))
		if objID <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "FOR invalid forager"}
		}
		ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "forager does not belong to position"}
		}
		avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if avail <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
		}
		forager := objects.Object{Type: objects.Type(objType), ID: objID}
		location, err := locationOfUntil(ctx, db, gameID, forager, objects.Habitation, objects.Area, objects.Building, objects.Dungeon)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, forager, objects.Object{}, forageCheck.at(location), env.Executor); !ok {
			return res
		}

		days := 1.0
		if len(args) > idx+1 && !args[idx+1].IsNull() && args[idx+1].Float64() > 0 {
			days = args[idx+1].Float64()
		}
		if days > avail {
			days = avail
		}

		var charIDs []int64
		switch objType {
		case int(objects.Character):
			charIDs = []int64{objID}
		case int(objects.Group):
			var err error
			charIDs, err = groupMemberIDs(ctx, db, gameID, objID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		default:
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "unsupported FOR executor"}
		}

		totalFood := 0.0
		for _, cid := range charIDs {
			c, err := LoadCharacterState(ctx, db, gameID, cid)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err != nil || c.CurrentHealth <= 0 || c.CurrentlyMoving {
				continue
			}
			mapID, x, y, _, _, err := characterEffectiveLocation(ctx, db, c)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			fertility := 0.5
			var terrainID int64
			if mapID > 0 {
				err := db.QueryRowContext(ctx, `
					SELECT COALESCE(fertility, 0.5), COALESCE(terrain_type_id, 0)
					FROM areas WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?
				`, gameID, mapID, x, y).Scan(&fertility, &terrainID)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
			}
			if fertility <= 0 {
				fertility = 0.25
			}
			forageMod := 1.0
			if terrainID > 0 && c.RaceID > 0 {
				var m float64
				err := db.QueryRowContext(ctx, `
					SELECT COALESCE(forage_modifier, 1.0) FROM race_x_terrain_types
					WHERE game_id = ? AND race_id = ? AND terrain_type_id = ?
				`, gameID, c.RaceID, terrainID).Scan(&m)
				if err != nil && !errors.Is(err, sql.ErrNoRows) {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				if m > 0 {
					forageMod = m
				}
			}

			abl := ComputeAbleness(c)
			skill, err := MultipleEffSkillLevel(ctx, db, gameID, cid, SkillForaging, SkillAdventuring, 0.5)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			yield := baseForageYieldPerDay * days * abl * (1.0 + 0.25*skill) * fertility * forageMod * random.RandomVariation(0.25, rng.Rnd64())
			yield = math.Round(yield*10) / 10
			if yield > 0 {
				if err := AddItemToCharacter(ctx, db, gameID, cid, ItemFood, yield); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				if _, err := GainSkillExperience(ctx, db, gameID, cid, SkillForaging, days*2.0); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				totalFood += yield
			}
			if err := insertCharacterEventReport(ctx, db, gameID, cid, env.Executor.Day,
				fmt.Sprintf("%s foraged for %.2f day(s) and gathered %.1f ration(s) of food.", c.NameEN, days, yield),
				fmt.Sprintf("%s suchte %.2f Tag(e) nach Nahrung und sammelte %.1f Ration(en).", c.NameDE, days, yield),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		}

		if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if totalFood <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID}
		}
		return orders.ActionResult{
			Status:       orders.StatusSuccessful,
			ExecutorType: objType,
			ExecutorID:   objID,
		}
	}
}
