package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"app/game/objects"
	"app/game/orders"
)

// GroupInfo holds core group fields (mstd_group).
type GroupInfo struct {
	ID                     int64
	LeadingCharacterID     int64
	ParentGroupID          int64
	HabitationID           int64
	BuildingID             int64
	MapID                  int64
	X                      int64
	Y                      int64
	NameEN                 string
	NameDE                 string
	PositionID             int64
	AllowCharacterTransfer bool
	AllowItemTransfer      bool
	AllowSoldierTransfer   bool
}

// LoadGroup fetches a group's core state.
func LoadGroup(ctx context.Context, db DB, gameID, groupID int64) (GroupInfo, error) {
	var g GroupInfo
	var allowChar, allowItem, allowSold int
	err := db.QueryRowContext(ctx, `
		SELECT id, COALESCE(leading_character_id, 0), COALESCE(parent_group_id, 0),
		       COALESCE(habitation_id, 0), COALESCE(building_id, 0),
		       COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0),
		       COALESCE(group_name, ''), COALESCE(group_name_german, ''),
		       COALESCE(ordering_game_position, 0),
		       COALESCE(allow_character_transfer, 0), COALESCE(allow_item_transfer, 0), COALESCE(allow_soldier_transfer, 0)
		FROM groups
		WHERE game_id = ? AND id = ?
	`, gameID, groupID).Scan(
		&g.ID, &g.LeadingCharacterID, &g.ParentGroupID,
		&g.HabitationID, &g.BuildingID,
		&g.MapID, &g.X, &g.Y,
		&g.NameEN, &g.NameDE, &g.PositionID,
		&allowChar, &allowItem, &allowSold,
	)
	if err != nil {
		return GroupInfo{}, err
	}
	g.AllowCharacterTransfer = allowChar != 0
	g.AllowItemTransfer = allowItem != 0
	g.AllowSoldierTransfer = allowSold != 0
	return g, nil
}

// AreAllied reports whether two characters share a non-zero primary political affiliation (mstd_alliance).
func AreAllied(ctx context.Context, db DB, gameID, charA, charB int64) (bool, error) {
	var affiliations [2]int64
	for i, id := range []int64{charA, charB} {
		err := db.QueryRowContext(ctx, `SELECT COALESCE(primary_political_affiliation_id, 0) FROM characters WHERE game_id = ? AND id = ?`, gameID, id).Scan(&affiliations[i])
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
	}
	return affiliations[0] > 0 && affiliations[0] == affiliations[1], nil
}

// CharacterTitleIDs returns all title IDs currently held by charID (mstd_title).
func CharacterTitleIDs(ctx context.Context, db DB, gameID, charID int64) ([]int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT id FROM titles WHERE game_id = ? AND title_holder_id = ? ORDER BY id`, gameID, charID)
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

// ActionJoinGroup implements myr_JOin_GRoup (JOGR).
func ActionJoinGroup(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "JOGR missing joiner or group"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	joinType, joinID := parseObjectArg(args[idx], int(objects.Character))
	_, groupID := parseObjectArg(args[idx+1], int(objects.Group))
	if joinID <= 0 || groupID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "JOGR invalid joiner or group"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, joinType, joinID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: joinType, ExecutorID: joinID, Message: "joiner does not belong to position"}
	}

	if joinType != int(objects.Character) && joinType != int(objects.Group) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported JOGR joiner"}
	}

	grp, err := LoadGroup(ctx, db, gameID, groupID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: joinType, ExecutorID: joinID, Message: "target group not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if grp.PositionID != env.PositionID && !grp.AllowCharacterTransfer {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: joinType, ExecutorID: joinID, Message: "target group does not allow character transfers"}
	}

	jm, jx, jy, err := moverCoords(ctx, db, gameID, joinType, joinID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || (grp.MapID > 0 && jm > 0 && (jm != grp.MapID || jx != grp.X || jy != grp.Y)) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: joinType, ExecutorID: joinID, Message: "not in same area as target group"}
	}

	switch joinType {
	case int(objects.Character):
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET group_id = ?, soul_in_group_id = ?,
			    habitation_id = ?, soul_in_habitation_id = ?,
			    building_id = ?, soul_in_building_id = ?,
			    body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
			    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?
			WHERE game_id = ? AND id = ?
		`, grp.ID, grp.ID, grp.HabitationID, grp.HabitationID, grp.BuildingID, grp.BuildingID,
			grp.MapID, grp.X, grp.Y, grp.MapID, grp.X, grp.Y, gameID, joinID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		c, err := LoadCharacterState(ctx, db, gameID, joinID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, joinID, env.Executor.Day,
			fmt.Sprintf("%s joined group %s (#%d).", c.NameEN, grp.NameEN, grp.ID),
			fmt.Sprintf("%s schloss sich der Gruppe %s (Nr. %d) an.", c.NameDE, grp.NameDE, grp.ID),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		if joinID == groupID {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "group cannot join itself"}
		}
		if _, err := db.ExecContext(ctx, `UPDATE groups SET parent_group_id = ? WHERE game_id = ? AND id = ?`, grp.ID, gameID, joinID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}

	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: joinType, ExecutorID: joinID}
}

// ActionLeaveGroup implements myr_LEave_GRoup (LEGR).
func ActionLeaveGroup(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "LEGR missing leaver"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "LEGR invalid leaver"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "leaver does not belong to position"}
	}

	switch objType {
	case int(objects.Character):
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || c.GroupID <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "character is not in a group"}
		}
		gm, gx, gy, gh, gb, err := groupLocation(ctx, db, gameID, c.GroupID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if gm <= 0 {
			gm, gx, gy, gh, gb = c.MapID, c.XCoord, c.YCoord, c.HabitationID, c.BuildingID
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET group_id = 0, soul_in_group_id = 0,
			    body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
			    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?,
			    habitation_id = ?, soul_in_habitation_id = ?,
			    building_id = ?, soul_in_building_id = ?
			WHERE game_id = ? AND id = ?
		`, gm, gx, gy, gm, gx, gy, gh, gh, gb, gb, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s left group #%d.", c.NameEN, c.GroupID),
			fmt.Sprintf("%s verließ Gruppe Nr. %d.", c.NameDE, c.GroupID),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		if _, err := db.ExecContext(ctx, `UPDATE groups SET parent_group_id = 0 WHERE game_id = ? AND id = ?`, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported LEGR executor"}
	}

	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
}

// ActionSeparateFromGroup implements myr_SEparate_From_Group (SEFG).
func ActionSeparateFromGroup(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SEFG missing group or member"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, groupID := parseObjectArg(args[idx], int(objects.Group))
	memberType, memberID := parseObjectArg(args[idx+1], int(objects.Character))
	if groupID <= 0 || memberID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SEFG invalid group or member"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Group), groupID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "group does not belong to position"}
	}

	switch memberType {
	case int(objects.Character):
		gm, gx, gy, gh, gb, err := groupLocation(ctx, db, gameID, groupID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		res, err := db.ExecContext(ctx, `
			UPDATE characters
			SET group_id = 0, soul_in_group_id = 0,
			    body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
			    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?,
			    habitation_id = ?, soul_in_habitation_id = ?,
			    building_id = ?, soul_in_building_id = ?
			WHERE game_id = ? AND id = ? AND group_id = ?
		`, gm, gx, gy, gm, gx, gy, gh, gh, gb, gb, gameID, memberID, groupID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		n, err := res.RowsAffected()
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if n == 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "character not in group"}
		}
	case int(objects.Group):
		res, err := db.ExecContext(ctx, `UPDATE groups SET parent_group_id = 0 WHERE game_id = ? AND id = ? AND parent_group_id = ?`, gameID, memberID, groupID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		n, err := res.RowsAffected()
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if n == 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "subgroup not in parent group"}
		}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID}
}

// ActionSwitchParentGroup implements myr_SWitch_Parent_Group (SWPG).
func ActionSwitchParentGroup(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SWPG missing subgroup or new parent"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, subID := parseObjectArg(args[idx], int(objects.Group))
	_, newParentID := parseObjectArg(args[idx+1], int(objects.Group))
	if subID <= 0 || newParentID <= 0 || subID == newParentID {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SWPG invalid group IDs"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Group), subID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Group), ExecutorID: subID, Message: "subgroup does not belong to position"}
	}
	if _, err := LoadGroup(ctx, db, gameID, newParentID); errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "new parent group not found"}
	} else if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `UPDATE groups SET parent_group_id = ? WHERE game_id = ? AND id = ?`, newParentID, gameID, subID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Group), ExecutorID: subID}
}

// ActionCreateGroup implements myr_CReate_GRoup (CGRP).
func ActionCreateGroup(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "CGRP missing founder"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, founderID := parseObjectArg(args[idx], int(objects.Character))
	if founderID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "CGRP invalid founder"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), founderID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: founderID, Message: "founder does not belong to position"}
	}
	founder, err := LoadCharacterState(ctx, db, gameID, founderID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || founder.CurrentHealth <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "founder unavailable"}
	}

	name := founder.NameEN + "'s Group"
	if len(args) > idx+1 && !args[idx+1].IsNull() && strings.TrimSpace(args[idx+1].String()) != "" {
		name = strings.TrimSpace(args[idx+1].String())
	}
	var parentID int64
	if len(args) > idx+2 && !args[idx+2].IsNull() {
		_, parentID = parseObjectArg(args[idx+2], int(objects.Group))
	}

	mapID, x, y, habID, bldID, err := characterEffectiveLocation(ctx, db, founder)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	var nextID int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM groups WHERE game_id = ?`, gameID).Scan(&nextID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO groups (
			game_id, id, leading_character_id, parent_group_id,
			habitation_id, building_id, map_id, x_coord_id, y_coord_id,
			group_name, group_name_german, morale,
			ordering_game_position, ordering_game, physical_game
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1.0, ?, ?, ?)
	`, gameID, nextID, founderID, parentID, habID, bldID, mapID, x, y, name, name, env.PositionID, gameID, gameID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `UPDATE characters SET group_id = ?, soul_in_group_id = ? WHERE game_id = ? AND id = ?`, nextID, nextID, gameID, founderID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := insertCharacterEventReport(ctx, db, gameID, founderID, env.Executor.Day,
		fmt.Sprintf("%s founded group %s (#%d).", founder.NameEN, name, nextID),
		fmt.Sprintf("%s gründete die Gruppe %s (Nr. %d).", founder.NameDE, name, nextID),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: founderID}
}

// ActionDissolveGroup implements myr_DiSsolve_GRoup (DGRP).
func ActionDissolveGroup(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "DGRP missing group"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, groupID := parseObjectArg(args[idx], int(objects.Group))
	if groupID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "DGRP invalid group"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Group), groupID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "group does not belong to position"}
	}
	grp, err := LoadGroup(ctx, db, gameID, groupID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "group not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if _, err := db.ExecContext(ctx, `
		UPDATE characters
		SET group_id = 0, soul_in_group_id = 0,
		    body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
		    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?,
		    habitation_id = ?, soul_in_habitation_id = ?,
		    building_id = ?, soul_in_building_id = ?
		WHERE game_id = ? AND group_id = ?
	`, grp.MapID, grp.X, grp.Y, grp.MapID, grp.X, grp.Y, grp.HabitationID, grp.HabitationID, grp.BuildingID, grp.BuildingID, gameID, groupID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `UPDATE groups SET parent_group_id = 0 WHERE game_id = ? AND parent_group_id = ?`, gameID, groupID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM groups WHERE game_id = ? AND id = ?`, gameID, groupID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID}
}

// ActionAppointLeader implements myr_Appoint_LeaDer (APLD).
func ActionAppointLeader(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "APLD missing group or leader"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, groupID := parseObjectArg(args[idx], int(objects.Group))
	_, leaderID := parseObjectArg(args[idx+1], int(objects.Character))
	if groupID <= 0 || leaderID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "APLD invalid group or leader"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Group), groupID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "group does not belong to position"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, leaderID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.GroupID != groupID {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "character is not a member of the group"}
	}
	if _, err := db.ExecContext(ctx, `UPDATE groups SET leading_character_id = ? WHERE game_id = ? AND id = ?`, leaderID, gameID, groupID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Group), ExecutorID: groupID}
}

// ActionRevokeOrders implements myr_REvoke_ORders (REOR).
func ActionRevokeOrders(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	db := env.Executor.DB
	gameID := env.Executor.GameID

	var targetID int64
	if len(args) > idx && !args[idx].IsNull() {
		_, targetID = parseObjectArg(args[idx], int(objects.Character))
	}
	fromDay := env.Executor.Day
	toDay := 999999
	if len(args) > idx+1 && !args[idx+1].IsNull() && args[idx+1].Int64() > 0 {
		fromDay = int(args[idx+1].Int64())
	}
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Int64() > 0 {
		toDay = int(args[idx+2].Int64())
	}

	if targetID > 0 {
		pattern := fmt.Sprintf("%%#%d%%", targetID)
		_, err := db.ExecContext(ctx, `
			UPDATE scheduled_orders
			SET order_execution_status_id = ?
			WHERE game_id = ? AND position_id = ? AND id != ?
			  AND COALESCE(order_execution_status_id, 0) IN (0, 2, 4)
			  AND COALESCE(module_day, 0) BETWEEN ? AND ?
			  AND (executing_game_object_id = ? OR order_line LIKE ?)
		`, orders.StatusRevoked, gameID, env.PositionID, env.Order.ID, fromDay, toDay, targetID, pattern)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	} else {
		_, err := db.ExecContext(ctx, `
			UPDATE scheduled_orders
			SET order_execution_status_id = ?
			WHERE game_id = ? AND position_id = ? AND id != ?
			  AND COALESCE(order_execution_status_id, 0) IN (0, 2, 4)
			  AND COALESCE(module_day, 0) BETWEEN ? AND ?
		`, orders.StatusRevoked, gameID, env.PositionID, env.Order.ID, fromDay, toDay)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}

	return orders.ActionResult{Status: orders.StatusSuccessful}
}

// ActionRevokeAllOrders implements myr_REvoke_All_Orders (REAO).
func ActionRevokeAllOrders(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	db := env.Executor.DB
	gameID := env.Executor.GameID
	_, err := db.ExecContext(ctx, `
		UPDATE scheduled_orders
		SET order_execution_status_id = ?
		WHERE game_id = ? AND position_id = ? AND id != ?
		  AND COALESCE(order_execution_status_id, 0) IN (0, 2, 4)
	`, orders.StatusRevoked, gameID, env.PositionID, env.Order.ID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful}
}

// ActionSendMessage implements myr_SEND_message (SEND) / msim_message.
func ActionSendMessage(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+2 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SEND missing sender, recipient, or text"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, senderID := parseObjectArg(args[idx], int(objects.Character))
	_, recipientID := parseObjectArg(args[idx+1], int(objects.Character))
	msgText := strings.TrimSpace(args[idx+2].String())
	if senderID <= 0 || recipientID <= 0 || msgText == "" {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SEND invalid arguments"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), senderID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: senderID, Message: "sender does not belong to position"}
	}
	sender, err := LoadCharacterState(ctx, db, gameID, senderID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "sender not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	recip, err := LoadCharacterState(ctx, db, gameID, recipientID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "recipient not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := insertCharacterEventReport(ctx, db, gameID, recipientID, env.Executor.Day,
		fmt.Sprintf("Message from %s to %s: %s", sender.NameEN, recip.NameEN, msgText),
		fmt.Sprintf("Nachricht von %s an %s: %s", sender.NameDE, recip.NameDE, msgText),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: senderID}
}

// ActionAssignDuty implements myr_Assign_DuTY (ADTY) / msim_duty.
func ActionAssignDuty(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "ADTY missing assignee or duty type"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	_, dutyTypeID := parseObjectArg(args[idx+1], 0)
	if objID <= 0 || dutyTypeID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "ADTY invalid assignee or duty type"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "assignee does not belong to position"}
	}

	var targetChar, targetBld, targetGrp, targetHab int64
	if len(args) > idx+2 && !args[idx+2].IsNull() {
		tType, tID := parseObjectArg(args[idx+2], int(objects.Character))
		switch tType {
		case int(objects.Character):
			targetChar = tID
		case int(objects.Building):
			targetBld = tID
		case int(objects.Group):
			targetGrp = tID
		case int(objects.Habitation):
			targetHab = tID
		}
	}
	follow := 0
	if len(args) > idx+3 && !args[idx+3].IsNull() && args[idx+3].Bool() {
		follow = 1
	}

	switch objType {
	case int(objects.Character):
		_, err := db.ExecContext(ctx, `
			INSERT INTO character_duties (game_id, character_id, duty_type_id, target_character_id, target_building_id, target_group_id, target_habitation_id, follow_target)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(game_id, character_id) DO UPDATE SET
				duty_type_id = excluded.duty_type_id,
				target_character_id = excluded.target_character_id,
				target_building_id = excluded.target_building_id,
				target_group_id = excluded.target_group_id,
				target_habitation_id = excluded.target_habitation_id,
				follow_target = excluded.follow_target
		`, gameID, objID, dutyTypeID, targetChar, targetBld, targetGrp, targetHab, follow)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		_, err := db.ExecContext(ctx, `
			INSERT INTO group_duties (game_id, group_id, duty_type_id, target_character_id, target_building_id, target_group_id, target_habitation_id, follow_target)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(game_id, group_id) DO UPDATE SET
				duty_type_id = excluded.duty_type_id,
				target_character_id = excluded.target_character_id,
				target_building_id = excluded.target_building_id,
				target_group_id = excluded.target_group_id,
				target_habitation_id = excluded.target_habitation_id,
				follow_target = excluded.follow_target
		`, gameID, objID, dutyTypeID, targetChar, targetBld, targetGrp, targetHab, follow)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported ADTY assignee"}
	}

	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
}

// ActionRelieveDuty implements myr_Relieve_DuTY (RDTY) / msim_duty.
func ActionRelieveDuty(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "RDTY missing assignee"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "RDTY invalid assignee"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "assignee does not belong to position"}
	}

	switch objType {
	case int(objects.Character):
		_, err = db.ExecContext(ctx, `DELETE FROM character_duties WHERE game_id = ? AND character_id = ?`, gameID, objID)
	case int(objects.Group):
		_, err = db.ExecContext(ctx, `DELETE FROM group_duties WHERE game_id = ? AND group_id = ?`, gameID, objID)
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
}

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
