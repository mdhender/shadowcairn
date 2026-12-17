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

// SharedLanguageComprehension implements mstd_language comprehension scoring
// between two characters in [0.25, 1.0].
func SharedLanguageComprehension(ctx context.Context, db DB, gameID, charA, charB int64) (float64, error) {
	var best float64
	if err := db.QueryRowContext(ctx, `
		SELECT COALESCE(MAX(CASE WHEN a.fluent != 0 AND b.fluent != 0 THEN 1.0 ELSE 0.6 END), 0)
		FROM character_x_languages a
		JOIN character_x_languages b
		  ON b.game_id = a.game_id AND b.language_id = a.language_id
		WHERE a.game_id = ? AND a.character_id = ? AND b.character_id = ?
		  AND COALESCE(a.momentarily_forgotten, 0) = 0
		  AND COALESCE(b.momentarily_forgotten, 0) = 0
	`, gameID, charA, charB).Scan(&best); err != nil {
		return 0, err
	}
	if best > 0 {
		return best, nil
	}
	// Check if both characters belong to peoples sharing the same native language.
	var langs [2]int64
	for i, charID := range []int64{charA, charB} {
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(p.language_id, 0)
			FROM characters c JOIN peoples p ON p.game_id = c.game_id AND p.id = c.people_id
			WHERE c.game_id = ? AND c.id = ?
		`, gameID, charID).Scan(&langs[i])
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	}
	if langs[0] > 0 && langs[0] == langs[1] {
		return 1.0, nil
	}
	return 0.25, nil
}

// makeHireAction implements myr_HIRE (HIRE) / msim_character_actions_diplomatic.
func makeHireAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "HIRE missing hirer or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, hirerID := parseObjectArg(args[idx], int(objects.Character))
		_, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), hirerID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if hirerID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: hirerID, Message: "invalid hirer or target"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: hirerID}, objects.Object{Type: objects.Character, ID: targetID}, hireCheck, env.Executor); !ok {
			return res
		}
		hirer, err := LoadCharacterState(ctx, db, gameID, hirerID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || hirer.CurrentHealth <= 0 || hirer.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: hirerID, Message: "hirer unavailable"}
		}
		target, err := LoadCharacterState(ctx, db, gameID, targetID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || target.CurrentHealth <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: hirerID, Message: "target unavailable"}
		}

		days := 0.5
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > hirer.TimeLeft {
			days = hirer.TimeLeft
		}
		monthlyOffer := 50.0
		if len(args) > idx+4 && !args[idx+4].IsNull() && args[idx+4].Float64() >= 0 {
			monthlyOffer = args[idx+4].Float64()
		}

		hm, hx, hy, _, _, err := characterEffectiveLocation(ctx, db, hirer)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		tm, tx, ty, _, _, err := characterEffectiveLocation(ctx, db, target)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), hirerID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if hm > 0 && tm > 0 && (hm != tm || hx != tx || hy != ty) {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: hirerID, Message: "target not in same area"}
		}

		langFactor, err := SharedLanguageComprehension(ctx, db, gameID, hirerID, targetID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		offerBonus := math.Min(3.0, monthlyOffer/30.0)
		prob := UnopposedSkillTestProb((hirer.Charisma+offerBonus)*langFactor, 2.5+target.ClassLevel*0.5)
		if rng.Rnd64() <= prob {
			_, err = db.ExecContext(ctx, `
				UPDATE characters
				SET controlling_character_id = ?, ordering_game_position = ?,
				    monthly_pay = ?, payments_made = 0
				WHERE game_id = ? AND id = ?
			`, hirerID, env.PositionID, monthlyOffer, gameID, targetID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, hirerID, env.Executor.Day,
				fmt.Sprintf("%s hired %s for %.1f shilling(s) per month.", hirer.NameEN, target.NameEN, monthlyOffer),
				fmt.Sprintf("%s heuerte %s für %.1f Schilling pro Monat an.", hirer.NameDE, target.NameDE, monthlyOffer),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: hirerID}
		}

		if err := insertCharacterEventReport(ctx, db, gameID, hirerID, env.Executor.Day,
			fmt.Sprintf("%s failed to hire %s.", hirer.NameEN, target.NameEN),
			fmt.Sprintf("%s konnte %s nicht anheuern.", hirer.NameDE, target.NameDE),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: hirerID}
	}
}

// ActionDismiss implements myr_DISMiss (DISM).
func ActionDismiss(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "DISM missing employer or follower"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, employerID := parseObjectArg(args[idx], int(objects.Character))
	_, followerID := parseObjectArg(args[idx+1], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), employerID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if employerID <= 0 || followerID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: employerID, Message: "invalid employer or follower"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: employerID}, objects.Object{Type: objects.Character, ID: followerID}, dismissCheck, env.Executor); !ok {
		return res
	}
	employer, err := LoadCharacterState(ctx, db, gameID, employerID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "employer not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	follower, err := LoadCharacterState(ctx, db, gameID, followerID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || follower.PositionID != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: employerID, Message: "follower does not belong to position"}
	}

	if _, err := db.ExecContext(ctx, `
		UPDATE characters
		SET controlling_character_id = 0, ordering_game_position = 0,
		    monthly_pay = 0, group_id = 0, soul_in_group_id = 0
		WHERE game_id = ? AND id = ?
	`, gameID, followerID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := insertCharacterEventReport(ctx, db, gameID, employerID, env.Executor.Day,
		fmt.Sprintf("%s dismissed %s from service.", employer.NameEN, follower.NameEN),
		fmt.Sprintf("%s entließ %s aus dem Dienst.", employer.NameDE, follower.NameDE),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: employerID}
}

// makeDiplomaticAction handles BFR, CONV, BRB, THRT, and SEDC.
func makeDiplomaticAction(code string, rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: code + " missing actor or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, actorID := parseObjectArg(args[idx], int(objects.Character))
		_, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), actorID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if actorID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: actorID, Message: "invalid actor or target"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: actorID}, objects.Object{Type: objects.Character, ID: targetID}, diplomaticChecks[code], env.Executor); !ok {
			return res
		}
		actor, err := LoadCharacterState(ctx, db, gameID, actorID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || actor.CurrentHealth <= 0 || actor.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: actorID, Message: "actor unavailable"}
		}
		target, err := LoadCharacterState(ctx, db, gameID, targetID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || target.CurrentHealth <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: actorID, Message: "target unavailable"}
		}

		days := 0.5
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > actor.TimeLeft {
			days = actor.TimeLeft
		}

		// Optional bribe amount for BRB.
		bribe := 0.0
		if code == "BRB" && len(args) > idx+4 && !args[idx+4].IsNull() && args[idx+4].Float64() > 0 {
			bribe = args[idx+4].Float64()
			paid, err := DeductMoneyFromCharacter(ctx, db, gameID, actorID, bribe)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if !paid {
				return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: actorID, Message: "insufficient funds for bribe"}
			}
		}

		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), actorID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		langFactor, err := SharedLanguageComprehension(ctx, db, gameID, actorID, targetID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		var power float64
		switch code {
		case "THRT":
			power = (actor.Strength + actor.Willpower) * 0.5
		case "BRB":
			power = actor.Charisma + math.Min(3.0, bribe/25.0)
		case "SEDC":
			power = actor.Charisma * 1.1
		default:
			power = (actor.Charisma + actor.Intelligence) * 0.5
		}
		prob := UnopposedSkillTestProb((power+days)*langFactor, target.Willpower)
		succeeded := rng.Rnd64() <= prob
		if succeeded {
			if bribe > 0 {
				if err := AddItemToCharacter(ctx, db, gameID, targetID, ItemShilling, bribe); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, actorID, env.Executor.Day,
				fmt.Sprintf("%s succeeded at %s with %s.", actor.NameEN, code, target.NameEN),
				fmt.Sprintf("%s war bei %s gegenüber %s erfolgreich.", actor.NameDE, code, target.NameDE),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: actorID}
		}

		if err := insertCharacterEventReport(ctx, db, gameID, actorID, env.Executor.Day,
			fmt.Sprintf("%s failed at %s with %s.", actor.NameEN, code, target.NameEN),
			fmt.Sprintf("%s scheiterte bei %s gegenüber %s.", actor.NameDE, code, target.NameDE),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: actorID}
	}
}
