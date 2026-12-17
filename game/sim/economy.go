package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"app/game/objects"
	"app/game/orders"
)

func itemTableAndCol(objType int) (table, col string, ok bool) {
	switch objType {
	case int(objects.Character):
		return "character_x_items", "character_id", true
	case int(objects.Group):
		return "group_x_items", "group_id", true
	case int(objects.Building):
		return "building_x_items", "building_id", true
	default:
		return "", "", false
	}
}

// GetItemQuantity returns total (amount + fraction) of itemID held by a GOB.
func GetItemQuantity(ctx context.Context, db DB, gameID int64, objType int, objID, itemID int64) (float64, error) {
	tbl, col, ok := itemTableAndCol(objType)
	if !ok {
		return 0, nil
	}
	var total float64
	err := db.QueryRowContext(ctx, fmt.Sprintf(`
		SELECT COALESCE(amount, 0) + COALESCE(fraction, 0)
		FROM %s WHERE game_id = ? AND %s = ? AND item_id = ?
	`, tbl, col), gameID, objID, itemID).Scan(&total)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return total, err
}

// AddItemToGOB adds qty of itemID to a character, group, or building inventory.
func AddItemToGOB(ctx context.Context, db DB, gameID int64, objType int, objID, itemID int64, qty float64) error {
	if qty <= 0 {
		return nil
	}
	tbl, col, ok := itemTableAndCol(objType)
	if !ok {
		return fmt.Errorf("unsupported inventory owner type %d", objType)
	}
	cur, err := GetItemQuantity(ctx, db, gameID, objType, objID, itemID)
	if err != nil {
		return err
	}
	total := cur + qty
	whole := int64(math.Floor(total))
	frac := total - float64(whole)
	_, err = db.ExecContext(ctx, fmt.Sprintf(`
		INSERT INTO %s (game_id, %s, item_id, amount, fraction, item_condition)
		VALUES (?, ?, ?, ?, ?, 1.0)
		ON CONFLICT(game_id, %s, item_id) DO UPDATE SET
			amount = excluded.amount,
			fraction = excluded.fraction
	`, tbl, col, col), gameID, objID, itemID, whole, frac)
	return err
}

// RemoveItemFromGOB removes up to qty of itemID from a character, group, or building.
// Returns the actual quantity removed.
func RemoveItemFromGOB(ctx context.Context, db DB, gameID int64, objType int, objID, itemID int64, qty float64) (float64, error) {
	tbl, col, ok := itemTableAndCol(objType)
	if !ok {
		return 0, fmt.Errorf("unsupported inventory owner type %d", objType)
	}
	cur, err := GetItemQuantity(ctx, db, gameID, objType, objID, itemID)
	if err != nil || cur <= 0 {
		return 0, err
	}
	if qty < 0 || qty > cur {
		qty = cur
	}
	rem := cur - qty
	if rem <= 1e-9 {
		_, err = db.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE game_id = ? AND %s = ? AND item_id = ?`, tbl, col), gameID, objID, itemID)
		return qty, err
	}
	whole := int64(math.Floor(rem))
	frac := rem - float64(whole)
	_, err = db.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET amount = ?, fraction = ? WHERE game_id = ? AND %s = ? AND item_id = ?`, tbl, col), whole, frac, gameID, objID, itemID)
	return qty, err
}

// ActionTransferItem implements myr_TRansfer_ITem (TRIT) / msim_economy.
// Runtime args: [0]=from, [1]=to, [2]=urgent (optional), then repeating (amount, item) pairs.
func ActionTransferItem(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+4 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "TRIT missing source, destination, or items"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	fromType, fromID := parseObjectArg(args[idx], int(objects.Character))
	toType, toID := parseObjectArg(args[idx+1], int(objects.Character))
	if fromID <= 0 || toID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "TRIT invalid source or destination"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, fromType, fromID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: fromType, ExecutorID: fromID, Message: "source does not belong to position"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(fromType), ID: fromID}, objects.Object{Type: objects.Type(toType), ID: toID}, transferItemCheck, env.Executor); !ok {
		return res
	}

	transferred := 0
	for i := idx + 3; i+1 < len(args); i += 2 {
		amt := args[i].Float64()
		_, itemID := parseObjectArg(args[i+1], int(objects.Item))
		if itemID <= 0 || amt == 0 {
			continue
		}
		moved, err := RemoveItemFromGOB(ctx, db, gameID, fromType, fromID, itemID, amt)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if moved > 0 {
			if err := AddItemToGOB(ctx, db, gameID, toType, toID, itemID, moved); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			transferred++
		}
	}

	if transferred == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: fromType, ExecutorID: fromID}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: fromType, ExecutorID: fromID}
}

// ActionDestroyItem implements myr_Destroy_ITeM (DITM).
// Runtime args: [0]=owner, then repeating (amount, item) pairs.
func ActionDestroyItem(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+2 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "DITM missing owner or item"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if objID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "invalid DITM owner"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{}, destroyItemCheck, env.Executor); !ok {
		return res
	}

	destroyed := 0
	for i := idx + 1; i+1 < len(args); i += 2 {
		amt := args[i].Float64()
		_, itemID := parseObjectArg(args[i+1], int(objects.Item))
		if itemID <= 0 || amt == 0 {
			continue
		}
		removed, err := RemoveItemFromGOB(ctx, db, gameID, objType, objID, itemID, amt)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if removed > 0 {
			destroyed++
		}
	}
	if destroyed == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
}

// ActionEquip implements myr_EQUiP (EQUP).
// Runtime args: [0]=character, [1]=combat_equipment (bool).
func ActionEquip(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EQUP missing character or mode"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid EQUP character"}
	}
	combatMode := args[idx+1].Bool()
	col := "travel_equipment_id"
	if combatMode {
		col = "combat_equipment_id"
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf(`UPDATE characters SET current_equipment_id = COALESCE(%s, current_equipment_id) WHERE game_id = ? AND id = ?`, col), gameID, charID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionCraftItem implements myr_CRaft_Item (CRIT).
// Runtime args: [0]=crafter, [1]=amount, [2]=item, [3]=days (optional).
func ActionCraftItem(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+2 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "CRIT missing crafter, amount, or item"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	amount := args[idx+1].Float64()
	_, itemID := parseObjectArg(args[idx+2], int(objects.Item))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || itemID <= 0 || amount <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid CRIT arguments"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "crafter unavailable"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{Type: objects.Item, ID: itemID}, craftItemCheck, env.Executor); !ok {
		return res
	}
	days := 1.0
	if len(args) > idx+3 && !args[idx+3].IsNull() && args[idx+3].Float64() > 0 {
		days = args[idx+3].Float64()
	}
	if days > c.TimeLeft {
		days = c.TimeLeft
	}

	if err := AddItemToCharacter(ctx, db, gameID, charID, itemID, amount); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s crafted %.1f unit(s) of item #%d.", c.NameEN, amount, itemID),
		fmt.Sprintf("%s stellte %.1f Stück von Gegenstand Nr. %d her.", c.NameDE, amount, itemID),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionMarketPrices implements myr_MARKet_prices (MARK).
func ActionMarketPrices(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "MARK missing character"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid MARK character"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{}, marketPricesCheck, env.Executor); !ok {
		return res
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "character not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	_, _, _, habID, _, err := characterEffectiveLocation(ctx, db, c)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if habID <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "not inside a habitation"}
	}

	rows, err := db.QueryContext(ctx, `
		SELECT COALESCE(i.item_name, ''), COALESCE(m.amount_stored, 0), COALESCE(m.sale_price, 0), COALESCE(m.buy_price, 0)
		FROM market_x_items m
		JOIN items i ON i.game_id = m.game_id AND i.id = m.item_id
		WHERE m.game_id = ? AND m.market_id = ?
		ORDER BY m.item_id LIMIT 15
	`, gameID, habID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var name string
		var stored, sale, buy float64
		if err := rows.Scan(&name, &stored, &sale, &buy); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		lines = append(lines, fmt.Sprintf("%s: qty=%.0f buy=%.1f sell=%.1f", name, stored, sale, buy))
	}
	if err := rows.Err(); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	summary := strings.Join(lines, "; ")
	if summary == "" {
		summary = "no market goods listed"
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s checked market prices in habitation #%d: %s.", c.NameEN, habID, summary),
		fmt.Sprintf("%s prüfte die Marktpreise in Siedlung Nr. %d: %s.", c.NameDE, habID, summary),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionBuy implements myr_BUY (BUY).
// Runtime args: [0]=buyer, then repeating (amount, item, max_price) triplets.
func ActionBuy(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+2 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "BUY missing buyer or items"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid BUY character"}
	}
	buyer := objects.Object{Type: objects.Character, ID: charID}
	location, err := physicalLocationOf(ctx, db, gameID, buyer, false)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	// A buyer in a building in a town buys at the town's market.
	if location.Type == objects.Building {
		around, err := locationOf(ctx, db, gameID, location)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if around.Type == objects.Habitation {
			location = around
		}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, buyer, objects.Object{}, buyCheck.at(location), env.Executor); !ok {
		return res
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "buyer unavailable"}
	}
	// SIMPLIFIED: in an area legacy's Buy buys only food, from estates
	// (Buy_Food_In_Estate), which the port does not have yet.
	if location.Type != objects.Habitation {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "no market to buy from in the countryside"}
	}
	habID := location.ID

	bought := 0
	for i := idx + 1; i+1 < len(args); i += 3 {
		qty := args[i].Float64()
		_, itemID := parseObjectArg(args[i+1], int(objects.Item))
		maxPrice := -1.0
		if i+2 < len(args) && !args[i+2].IsNull() && args[i+2].Float64() > 0 {
			maxPrice = args[i+2].Float64()
		}
		if qty <= 0 || itemID <= 0 {
			continue
		}
		var stored, salePrice float64
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(amount_stored, 0), COALESCE(sale_price, 0)
			FROM market_x_items WHERE game_id = ? AND market_id = ? AND item_id = ?
		`, gameID, habID, itemID).Scan(&stored, &salePrice)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if stored <= 0 || salePrice <= 0 || (maxPrice >= 0 && salePrice > maxPrice) {
			continue
		}
		if qty > stored {
			qty = stored
		}
		totalCost := qty * salePrice
		paid, err := DeductMoneyFromCharacter(ctx, db, gameID, charID, totalCost)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if !paid {
			continue
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE market_x_items SET amount_stored = amount_stored - ?
			WHERE game_id = ? AND market_id = ? AND item_id = ?
		`, qty, gameID, habID, itemID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := AddItemToCharacter(ctx, db, gameID, charID, itemID, qty); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		bought++
	}

	if bought == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionSell implements myr_SELL (SELL).
// Runtime args: [0]=seller, then repeating (amount, item, min_price) triplets.
func ActionSell(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+2 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SELL missing seller or items"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid SELL character"}
	}
	seller := objects.Object{Type: objects.Character, ID: charID}
	location, err := locationOfUntil(ctx, db, gameID, seller, objects.Habitation, objects.Dungeon, objects.Area)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, seller, objects.Object{}, sellCheck.at(location), env.Executor); !ok {
		return res
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "seller unavailable"}
	}
	habID := location.ID

	sold := 0
	for i := idx + 1; i+1 < len(args); i += 3 {
		qty := args[i].Float64()
		_, itemID := parseObjectArg(args[i+1], int(objects.Item))
		minPrice := 0.0
		if i+2 < len(args) && !args[i+2].IsNull() && args[i+2].Float64() > 0 {
			minPrice = args[i+2].Float64()
		}
		if qty <= 0 || itemID <= 0 {
			continue
		}
		var buyPrice float64
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(buy_price, 0)
			FROM market_x_items WHERE game_id = ? AND market_id = ? AND item_id = ?
		`, gameID, habID, itemID).Scan(&buyPrice)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || buyPrice < minPrice || buyPrice <= 0 {
			continue
		}
		removed, err := RemoveItemFromGOB(ctx, db, gameID, int(objects.Character), charID, itemID, qty)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if removed <= 0 {
			continue
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE market_x_items SET amount_stored = COALESCE(amount_stored, 0) + ?
			WHERE game_id = ? AND market_id = ? AND item_id = ?
		`, removed, gameID, habID, itemID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := AddItemToCharacter(ctx, db, gameID, charID, ItemShilling, removed*buyPrice); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		sold++
	}

	if sold == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}
