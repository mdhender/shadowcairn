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

const (
	SkillLockPicking = 22
)

// makeStealAction implements myr_STeaL (STEL) / msim_character_actions_criminal.
func makeStealAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "STEL missing thief or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, thiefID := parseObjectArg(args[idx], int(objects.Character))
		targetType, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), thiefID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if thiefID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: thiefID, Message: "invalid thief or target"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: thiefID}, objects.Object{Type: objects.Type(targetType), ID: targetID}, stealCheck, env.Executor); !ok {
			return res
		}
		thief, err := LoadCharacterState(ctx, db, gameID, thiefID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || thief.CurrentHealth <= 0 || thief.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: thiefID, Message: "thief unavailable"}
		}
		days := 0.5
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > thief.TimeLeft {
			days = thief.TimeLeft
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), thiefID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		lockSkill, err := EffectiveSkillLevel(ctx, db, gameID, thiefID, SkillLockPicking)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		thiefScore := (thief.Agility+thief.Perception)*0.5 + lockSkill*0.5 + days
		defense := 3.0
		if targetType == int(objects.Character) {
			tgt, err := LoadCharacterState(ctx, db, gameID, targetID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err == nil {
				defense = tgt.Perception
			}
		}

		if rng.Rnd64() > UnopposedSkillTestProb(thiefScore, defense) {
			if err := insertCharacterEventReport(ctx, db, gameID, thiefID, env.Executor.Day,
				fmt.Sprintf("%s failed to steal from target #%d.", thief.NameEN, targetID),
				fmt.Sprintf("%s scheiterte beim Diebstahl von Ziel Nr. %d.", thief.NameDE, targetID),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: thiefID}
		}

		// Transfer up to 10 shillings or 1 unit of first held item from target character.
		if targetType == int(objects.Character) {
			var itemID, amt int64
			err := db.QueryRowContext(ctx, `
				SELECT item_id, COALESCE(amount, 0)
				FROM character_x_items
				WHERE game_id = ? AND character_id = ? AND COALESCE(amount, 0) >= 1
				ORDER BY item_id LIMIT 1
			`, gameID, targetID).Scan(&itemID, &amt)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err == nil {
				stolen := int64(1)
				if itemID == ItemShilling && amt > 1 {
					stolen = min64(amt, 10)
				}
				if _, err := db.ExecContext(ctx, `UPDATE character_x_items SET amount = amount - ? WHERE game_id = ? AND character_id = ? AND item_id = ?`, stolen, gameID, targetID, itemID); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				if err := AddItemToCharacter(ctx, db, gameID, thiefID, itemID, float64(stolen)); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
			}
		}

		if err := insertCharacterEventReport(ctx, db, gameID, thiefID, env.Executor.Day,
			fmt.Sprintf("%s successfully stole from target #%d.", thief.NameEN, targetID),
			fmt.Sprintf("%s bestahl Ziel Nr. %d erfolgreich.", thief.NameDE, targetID),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: thiefID}
	}
}

// makeSpyAction implements myr_SPY (SPY).
func makeSpyAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "SPY missing spy or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, spyID := parseObjectArg(args[idx], int(objects.Character))
		targetType, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), spyID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if spyID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: spyID, Message: "invalid spy or target"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: spyID}, objects.Object{Type: objects.Type(targetType), ID: targetID}, spyCheck, env.Executor); !ok {
			return res
		}
		spy, err := LoadCharacterState(ctx, db, gameID, spyID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || spy.CurrentHealth <= 0 || spy.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: spyID, Message: "spy unavailable"}
		}
		days := 0.5
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > spy.TimeLeft {
			days = spy.TimeLeft
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), spyID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		prob := UnopposedSkillTestProb((spy.Perception+spy.Agility)*0.5+days, 2.5)
		if rng.Rnd64() <= prob {
			if err := insertCharacterEventReport(ctx, db, gameID, spyID, env.Executor.Day,
				fmt.Sprintf("%s gathered intelligence on target #%d.", spy.NameEN, targetID),
				fmt.Sprintf("%s spionierte Ziel Nr. %d erfolgreich aus.", spy.NameDE, targetID),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: spyID}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: spyID}
	}
}

// makeAssassinateAction implements myr_ASSassinate (ASS).
func makeAssassinateAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "ASS missing assassin or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, assassinID := parseObjectArg(args[idx], int(objects.Character))
		_, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), assassinID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if assassinID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: assassinID, Message: "invalid assassin or target"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: assassinID}, objects.Object{Type: objects.Character, ID: targetID}, assassinateCheck, env.Executor); !ok {
			return res
		}
		assassin, err := LoadCharacterState(ctx, db, gameID, assassinID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || assassin.CurrentHealth <= 0 || assassin.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: assassinID, Message: "assassin unavailable"}
		}
		target, err := LoadCharacterState(ctx, db, gameID, targetID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || target.CurrentHealth <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: assassinID, Message: "target unavailable"}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), assassinID, math.Min(assassin.TimeLeft, 0.5)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		prob := UnopposedSkillTestProb((assassin.Agility+assassin.Strength)*0.5, (target.Perception+target.Constitution)*0.5+1.0)
		if rng.Rnd64() <= prob {
			dmg := 0.6 + 0.4*rng.Rnd64()
			newHealth := random.Clamp(target.CurrentHealth-dmg, 0, 1)
			if _, err := db.ExecContext(ctx, `UPDATE characters SET current_health = ? WHERE game_id = ? AND id = ?`, newHealth, gameID, targetID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, assassinID, env.Executor.Day,
				fmt.Sprintf("%s struck %s in an assassination attempt (remaining health %.0f%%).", assassin.NameEN, target.NameEN, newHealth*100),
				fmt.Sprintf("%s traf %s bei einem Attentat (verbleibende Gesundheit %.0f%%).", assassin.NameDE, target.NameDE, newHealth*100),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: assassinID}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: assassinID}
	}
}

// makeCaptureAction implements KIDN, CAPT, and ARR.
func makeCaptureAction(code string, rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: code + " missing captor or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, captorID := parseObjectArg(args[idx], int(objects.Character))
		_, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), captorID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if captorID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: captorID, Message: "invalid captor or target"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: captorID}, objects.Object{Type: objects.Character, ID: targetID}, captureChecks[code], env.Executor); !ok {
			return res
		}
		captor, err := LoadCharacterState(ctx, db, gameID, captorID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || captor.CurrentHealth <= 0 || captor.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: captorID, Message: "captor unavailable"}
		}
		target, err := LoadCharacterState(ctx, db, gameID, targetID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || target.CurrentHealth <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: captorID, Message: "target unavailable"}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), captorID, math.Min(captor.TimeLeft, 0.5)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		prob := UnopposedSkillTestProb((captor.Strength+captor.Agility)*0.5, (target.Strength+target.Agility)*0.5)
		if rng.Rnd64() <= prob {
			if _, err := db.ExecContext(ctx, `UPDATE characters SET imprisoned = 1, controlling_character_id = ? WHERE game_id = ? AND id = ?`, captorID, gameID, targetID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, captorID, env.Executor.Day,
				fmt.Sprintf("%s took %s into custody (%s).", captor.NameEN, target.NameEN, code),
				fmt.Sprintf("%s nahm %s in Gewahrsam (%s).", captor.NameDE, target.NameDE, code),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: captorID}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: captorID}
	}
}

// makeEscapeAction implements myr_ESCape (ESC).
func makeEscapeAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "ESC missing character"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, charID := parseObjectArg(args[idx], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if charID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid character"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{}, escapeCheck, env.Executor); !ok {
			return res
		}
		c, err := LoadCharacterState(ctx, db, gameID, charID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || (!c.Imprisoned && !c.Enslaved) || c.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "character is not imprisoned or has no time"}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, 0.5)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if rng.Rnd64() <= UnopposedSkillTestProb((c.Agility+c.Willpower)*0.5, 3.0) {
			if _, err := db.ExecContext(ctx, `UPDATE characters SET imprisoned = 0, enslaved = 0 WHERE game_id = ? AND id = ?`, gameID, charID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
				fmt.Sprintf("%s escaped from captivity.", c.NameEN),
				fmt.Sprintf("%s entkam aus der Gefangenschaft.", c.NameDE),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
	}
}

// ActionFree implements myr_FREE (FREE).
func ActionFree(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "FREE missing liberator or prisoner"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, libID := parseObjectArg(args[idx], int(objects.Character))
	_, prisID := parseObjectArg(args[idx+1], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), libID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if libID <= 0 || prisID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: libID, Message: "invalid liberator or prisoner"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: libID}, objects.Object{Type: objects.Character, ID: prisID}, freeCheck, env.Executor); !ok {
		return res
	}
	if _, err := db.ExecContext(ctx, `UPDATE characters SET imprisoned = 0, enslaved = 0 WHERE game_id = ? AND id = ?`, gameID, prisID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: libID}
}

// makeRescueAction implements myr_ReSCue (RSC).
func makeRescueAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "RSC missing rescuer or prisoner"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, rescuerID := parseObjectArg(args[idx], int(objects.Character))
		_, prisID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), rescuerID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if rescuerID <= 0 || prisID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: rescuerID, Message: "invalid rescuer or prisoner"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: rescuerID}, objects.Object{Type: objects.Character, ID: prisID}, rescueCheck, env.Executor); !ok {
			return res
		}
		rescuer, err := LoadCharacterState(ctx, db, gameID, rescuerID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || rescuer.CurrentHealth <= 0 || rescuer.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: rescuerID, Message: "rescuer unavailable"}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), rescuerID, math.Min(rescuer.TimeLeft, 0.5)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if rng.Rnd64() <= UnopposedSkillTestProb((rescuer.Agility+rescuer.Strength)*0.5, 2.5) {
			if _, err := db.ExecContext(ctx, `UPDATE characters SET imprisoned = 0, enslaved = 0 WHERE game_id = ? AND id = ?`, gameID, prisID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: rescuerID}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: rescuerID}
	}
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
