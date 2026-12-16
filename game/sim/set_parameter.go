package sim

import (
	"context"
	"database/sql"
	"errors"

	"app/game/objects"
	"app/game/orders"
)

// ActionSetCharacterParam implements myr_SET_Character_parameter (SETC) / msim_set_parameter.
func ActionSetCharacterParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+2 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SETC missing character or parameter pair"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid character for SETC"}
	}

	applied := 0
	for i := idx + 1; i+1 < len(args); i += 2 {
		paramID := args[i].Int64()
		val := args[i+1]
		var err error
		switch paramID {
		case 1: // allow_item_transfer
			_, err = db.ExecContext(ctx, `UPDATE characters SET allow_item_transfer = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, charID)
		case 2: // traveling_incognito
			_, err = db.ExecContext(ctx, `UPDATE characters SET traveling_incognito = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, charID)
		case 3: // detailed_report
			_, err = db.ExecContext(ctx, `UPDATE characters SET detailed_report = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, charID)
		case 4: // applying_stealth
			_, err = db.ExecContext(ctx, `UPDATE characters SET applying_stealth = ? WHERE game_id = ? AND id = ?`, val.Float64(), gameID, charID)
		case 5: // combat_tactic_id
			_, err = db.ExecContext(ctx, `UPDATE characters SET combat_tactic_id = ? WHERE game_id = ? AND id = ?`, val.Int64(), gameID, charID)
		default:
			continue
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		applied++
	}
	if applied == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionSetGroupParam implements myr_SET_Group_parameter (SETG) / msim_set_parameter.
func ActionSetGroupParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+2 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SETG missing group or parameter pair"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, groupID := parseObjectArg(args[idx], int(objects.Group))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Group), groupID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if groupID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "invalid group for SETG"}
	}

	applied := 0
	for i := idx + 1; i+1 < len(args); i += 2 {
		paramID := args[i].Int64()
		val := args[i+1]
		var err error
		switch paramID {
		case 1: // allow_character_transfer
			_, err = db.ExecContext(ctx, `UPDATE groups SET allow_character_transfer = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, groupID)
		case 2: // allow_item_transfer
			_, err = db.ExecContext(ctx, `UPDATE groups SET allow_item_transfer = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, groupID)
		case 3: // allow_soldier_transfer
			_, err = db.ExecContext(ctx, `UPDATE groups SET allow_soldier_transfer = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, groupID)
		case 4: // applying_stealth
			_, err = db.ExecContext(ctx, `UPDATE groups SET applying_stealth = ? WHERE game_id = ? AND id = ?`, val.Float64(), gameID, groupID)
		case 5: // group_name
			_, err = db.ExecContext(ctx, `UPDATE groups SET group_name = ?, group_name_german = ? WHERE game_id = ? AND id = ?`, val.String(), val.String(), gameID, groupID)
		default:
			continue
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		applied++
	}
	if applied == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID}
}

// ActionSetPositionParam implements myr_SET_Position_parameter (SETP).
func ActionSetPositionParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SETP missing parameter pair"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	applied := 0
	for i := idx; i+1 < len(args); i += 2 {
		paramID := args[i].Int64()
		val := args[i+1]
		var err error
		switch paramID {
		case 1:
			_, err = db.ExecContext(ctx, `UPDATE positions SET default_retries = ? WHERE game_id = ? AND id = ?`, val.Int64(), gameID, env.PositionID)
		case 2:
			_, err = db.ExecContext(ctx, `UPDATE positions SET default_order_urgency = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, env.PositionID)
		case 3:
			_, err = db.ExecContext(ctx, `UPDATE positions SET alternative_language = ? WHERE game_id = ? AND id = ?`, boolToInt(val.Bool()), gameID, env.PositionID)
		default:
			continue
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		applied++
	}
	if applied == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful}
}

// ActionSetAccountParam implements myr_SET_Account_parameter (SETA).
func ActionSetAccountParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SETA missing parameter pair"}
	}
	db := env.Executor.DB
	var acctID int64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(account_id, 0) FROM positions WHERE game_id = ? AND id = ?`, env.Executor.GameID, env.PositionID).Scan(&acctID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || acctID <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, Message: "position has no account"}
	}
	applied := 0
	for i := idx; i+1 < len(args); i += 2 {
		if args[i].Int64() == 1 {
			if _, err := db.ExecContext(ctx, `UPDATE accounts SET allow_holiday_substitute = ? WHERE id = ?`, boolToInt(args[i+1].Bool()), acctID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			applied++
		}
	}
	if applied == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful}
}
