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

// CombatOutcome summarizes a character or group engagement.
type CombatOutcome struct {
	AttackerWon bool
	Rounds      int
	AttackerDmg float64
	DefenderDmg float64
}

// ActionSetTactic implements myr_set_TACTic (TACT).
func ActionSetTactic(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "TACT missing executor or tactic"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	tacticID := args[idx+1].Int64()
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if objID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "invalid TACT executor"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{}, aliveCheck, env.Executor); !ok {
		return res
	}

	switch objType {
	case int(objects.Character):
		if _, err := db.ExecContext(ctx, `UPDATE characters SET combat_tactic_id = ? WHERE game_id = ? AND id = ?`, tacticID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		if _, err := db.ExecContext(ctx, `UPDATE groups SET tactic_id = ? WHERE game_id = ? AND id = ?`, tacticID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported TACT executor"}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
}

// ResolveCharacterDuel runs a round-based melee engagement between two characters (msim_character_combat).
func ResolveCharacterDuel(attacker, defender *CharacterState, ambushBonus float64, rng *random.RNG) CombatOutcome {
	var out CombatOutcome
	startA := attacker.CurrentHealth
	startD := defender.CurrentHealth

	for round := 1; round <= 10 && attacker.CurrentHealth > 0 && defender.CurrentHealth > 0; round++ {
		out.Rounds = round
		aScore := (attacker.Strength+attacker.Agility)*0.5*ComputeAbleness(*attacker) + ambushBonus
		dScore := (defender.Strength + defender.Agility) * 0.5 * ComputeAbleness(*defender)
		ambushBonus = 0 // ambush bonus applies on opening round only

		if rng.Rnd64() <= UnopposedSkillTestProb(aScore, dScore) {
			dmg := (0.15 + 0.2*rng.Rnd64()) * AttributeEffectFactor(attacker.Strength) / AttributeEffectFactor(defender.Constitution)
			defender.CurrentHealth = random.Clamp(defender.CurrentHealth-dmg, 0, 1)
		}
		if defender.CurrentHealth > 0 && rng.Rnd64() <= UnopposedSkillTestProb(dScore, aScore) {
			dmg := (0.15 + 0.2*rng.Rnd64()) * AttributeEffectFactor(defender.Strength) / AttributeEffectFactor(attacker.Constitution)
			attacker.CurrentHealth = random.Clamp(attacker.CurrentHealth-dmg, 0, 1)
		}
		attacker.CurrentFreshness = random.Clamp(attacker.CurrentFreshness-0.05, 0, 1)
		defender.CurrentFreshness = random.Clamp(defender.CurrentFreshness-0.05, 0, 1)
	}

	out.AttackerDmg = math.Max(0, startA-attacker.CurrentHealth)
	out.DefenderDmg = math.Max(0, startD-defender.CurrentHealth)
	out.AttackerWon = attacker.CurrentHealth > defender.CurrentHealth
	return out
}

// makeAttackAction implements myr_ATtacK (ATK) and myr_AMBUsh (AMBU).
func makeAttackAction(isAmbush bool, rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "ATK/AMBU missing attacker or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		attType, attID := parseObjectArg(args[idx], int(objects.Character))
		defType, defID := parseObjectArg(args[idx+1], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, attType, attID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if attID <= 0 || defID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: attType, ExecutorID: attID, Message: "invalid attacker or target"}
		}
		avail, err := GetGOBTimeLeft(ctx, db, gameID, attType, attID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if avail <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: attType, ExecutorID: attID, Message: "not enough time left"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(attType), ID: attID}, objects.Object{Type: objects.Type(defType), ID: defID}, attackCheck, env.Executor); !ok {
			return res
		}

		// Resolve lead combatants for character or group engagements.
		attCharID := attID
		if attType == int(objects.Group) {
			members, err := groupMemberIDs(ctx, db, gameID, attID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if len(members) > 0 {
				attCharID = members[0]
			}
		}
		defCharID := defID
		if defType == int(objects.Group) {
			members, err := groupMemberIDs(ctx, db, gameID, defID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if len(members) > 0 {
				defCharID = members[0]
			}
		}

		att, err := LoadCharacterState(ctx, db, gameID, attCharID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || att.CurrentHealth <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: attType, ExecutorID: attID, Message: "attacker unavailable"}
		}
		def, err := LoadCharacterState(ctx, db, gameID, defCharID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || def.CurrentHealth <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: attType, ExecutorID: attID, Message: "target unavailable"}
		}

		bonus := 0.0
		if isAmbush {
			bonus = 1.5
		}
		outcome := ResolveCharacterDuel(&att, &def, bonus, rng)

		if _, err := db.ExecContext(ctx, `UPDATE characters SET current_health = ?, current_freshness = ? WHERE game_id = ? AND id = ?`, att.CurrentHealth, att.CurrentFreshness, gameID, att.ID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if _, err := db.ExecContext(ctx, `UPDATE characters SET current_health = ?, current_freshness = ? WHERE game_id = ? AND id = ?`, def.CurrentHealth, def.CurrentFreshness, gameID, def.ID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, attType, attID, math.Min(avail, 0.5)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if err := insertCharacterEventReport(ctx, db, gameID, att.ID, env.Executor.Day,
			fmt.Sprintf("%s engaged %s in combat (%d round(s); health %.0f%% vs %.0f%%).", att.NameEN, def.NameEN, outcome.Rounds, att.CurrentHealth*100, def.CurrentHealth*100),
			fmt.Sprintf("%s kämpfte gegen %s (%d Runde(n); Gesundheit %.0f%% gegen %.0f%%).", att.NameDE, def.NameDE, outcome.Rounds, att.CurrentHealth*100, def.CurrentHealth*100),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		status := orders.StatusUnsuccessful
		if outcome.AttackerWon {
			status = orders.StatusSuccessful
		}
		return orders.ActionResult{Status: status, ExecutorType: attType, ExecutorID: attID}
	}
}

// makeRaidAction implements myr_STRiP (STRP) and myr_PLuNDer (PLND) / msim_combat.
func makeRaidAction(code string, rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: code + " missing raider or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		raiderType, raiderID := parseObjectArg(args[idx], int(objects.Character))
		targetType, targetID := parseObjectArg(args[idx+1], int(objects.Habitation))
		ownerPos, err := gobPositionID(ctx, db, gameID, raiderType, raiderID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if raiderID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: raiderType, ExecutorID: raiderID, Message: "invalid raider or target"}
		}
		check := stripPrisonerCheck
		if code == "PLND" {
			check = plunderCheck
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(raiderType), ID: raiderID}, objects.Object{Type: objects.Type(targetType), ID: targetID}, check, env.Executor); !ok {
			return res
		}
		avail, err := GetGOBTimeLeft(ctx, db, gameID, raiderType, raiderID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if avail <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: raiderType, ExecutorID: raiderID, Message: "not enough time left"}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, raiderType, raiderID, math.Min(avail, 0.5)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		lootShillings := math.Round((20+60*rng.Rnd64())*10) / 10
		if code == "PLND" {
			lootShillings *= 1.5
		}
		if err := AddItemToGOB(ctx, db, gameID, raiderType, raiderID, ItemShilling, lootShillings); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		// Record regional warrant if raiding a habitation.
		if targetType == int(objects.Habitation) && raiderType == int(objects.Character) {
			hab, err := LoadHabitation(ctx, db, gameID, targetID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err == nil && hab.RegionID > 0 {
				if err := IssueWarrant(ctx, db, gameID, raiderID, hab.RegionID, 0, 1, lootShillings); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
			}
		}

		if raiderType == int(objects.Character) {
			c, err := LoadCharacterState(ctx, db, gameID, raiderID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, raiderID, env.Executor.Day,
				fmt.Sprintf("%s raided target #%d (%s) and seized %.1f shilling(s).", c.NameEN, targetID, code, lootShillings),
				fmt.Sprintf("%s plünderte Ziel Nr. %d (%s) und erbeutete %.1f Schilling.", c.NameDE, targetID, code, lootShillings),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		}
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: raiderType, ExecutorID: raiderID}
	}
}
