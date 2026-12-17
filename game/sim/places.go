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
	habitationEnterExitTime = 0.1
	buildingEnterExitTime   = 0.05
)

// HabitationInfo holds core habitation fields (mstd_habitation).
type HabitationInfo struct {
	ID          int64
	Name        string
	MapID       int64
	X           int64
	Y           int64
	RegionID    int64
	Inhabitants int64
	Hiddeness   float64
	WatchValue  float64
}

// BuildingInfo holds core building fields (mstd_building).
type BuildingInfo struct {
	ID             int64
	BuildingTypeID int64
	HabitationID   int64
	EstateID       int64
	MapID          int64
	X              int64
	Y              int64
	NameEN         string
	NameDE         string
	EntryFee       float64
	Hiddeness      float64
	Public         bool
	Lodging        bool
	ServeFood      bool
}

// EstateInfo holds core estate fields (mstd_estate).
type EstateInfo struct {
	ID         int64
	Name       string
	MapID      int64
	X          int64
	Y          int64
	Size       float64
	PositionID int64
}

// LoadHabitation loads a habitation by ID.
func LoadHabitation(ctx context.Context, db DB, gameID, habID int64) (HabitationInfo, error) {
	var h HabitationInfo
	err := db.QueryRowContext(ctx, `
		SELECT id, COALESCE(habitation_name, ''), COALESCE(map_id, 0),
		       COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0),
		       COALESCE(region_id, 0), COALESCE(inhabitants, 0),
		       COALESCE(hiddeness, 0), COALESCE(watch_value, 0)
		FROM habitations
		WHERE game_id = ? AND id = ?
	`, gameID, habID).Scan(
		&h.ID, &h.Name, &h.MapID, &h.X, &h.Y, &h.RegionID,
		&h.Inhabitants, &h.Hiddeness, &h.WatchValue,
	)
	return h, err
}

// LoadBuilding loads a building and its building_type flags by ID.
func LoadBuilding(ctx context.Context, db DB, gameID, bldID int64) (BuildingInfo, error) {
	var b BuildingInfo
	var pub, lodg, food int
	err := db.QueryRowContext(ctx, `
		SELECT b.id, COALESCE(b.building_type_id, 0), COALESCE(b.habitation_id, 0),
		       COALESCE(b.estate_id, 0), COALESCE(b.map_id, 0),
		       COALESCE(b.x_coord_id, 0), COALESCE(b.y_coord_id, 0),
		       COALESCE(b.building_name, bt.type_name, ''),
		       COALESCE(b.building_name_german, bt.type_name_german, ''),
		       COALESCE(b.entry_fee, 0), COALESCE(b.hiddeness, 0),
		       COALESCE(bt.public, 1), COALESCE(bt.lodging, 0), COALESCE(bt.serve_food, 0)
		FROM buildings b
		LEFT JOIN building_types bt ON bt.id = b.building_type_id
		WHERE b.game_id = ? AND b.id = ?
	`, gameID, bldID).Scan(
		&b.ID, &b.BuildingTypeID, &b.HabitationID, &b.EstateID,
		&b.MapID, &b.X, &b.Y, &b.NameEN, &b.NameDE,
		&b.EntryFee, &b.Hiddeness, &pub, &lodg, &food,
	)
	if err != nil {
		return BuildingInfo{}, err
	}
	b.Public = pub != 0
	b.Lodging = lodg != 0
	b.ServeFood = food != 0
	return b, nil
}

// LoadEstate loads an estate by ID.
func LoadEstate(ctx context.Context, db DB, gameID, estateID int64) (EstateInfo, error) {
	var e EstateInfo
	err := db.QueryRowContext(ctx, `
		SELECT id, COALESCE(estate_name, ''), COALESCE(map_id, 0),
		       COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0),
		       COALESCE(size, 0), COALESCE(ordering_game_position, 0)
		FROM estates
		WHERE game_id = ? AND id = ?
	`, gameID, estateID).Scan(&e.ID, &e.Name, &e.MapID, &e.X, &e.Y, &e.Size, &e.PositionID)
	return e, err
}

// ActionEnterHabitation implements myr_ENTer_Habitation (ENTH) / msim_enter_habitation.
// Runtime args: [0]=executor (char/group), [1]=habitation.
func ActionEnterHabitation(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "ENTH missing executor or habitation"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	_, habID := parseObjectArg(args[idx+1], int(objects.Habitation))
	if objID <= 0 || habID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "ENTH invalid executor or habitation"}
	}
	if objType != int(objects.Character) && objType != int(objects.Group) {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported ENTH executor"}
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
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{Type: objects.Habitation, ID: habID}, habitationCheck, env.Executor); !ok {
		return res
	}

	hab, err := LoadHabitation(ctx, db, gameID, habID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "habitation not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	m, x, y, err := moverCoords(ctx, db, gameID, objType, objID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || m != hab.MapID || x != hab.X || y != hab.Y {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "not in habitation area"}
	}

	switch objType {
	case int(objects.Character):
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET habitation_id = ?, soul_in_habitation_id = ?, building_id = 0, soul_in_building_id = 0
			WHERE game_id = ? AND id = ?
		`, hab.ID, hab.ID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s entered %s.", c.NameEN, hab.Name),
			fmt.Sprintf("%s betrat %s.", c.NameDE, hab.Name),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		if _, err := db.ExecContext(ctx, `
			UPDATE groups SET habitation_id = ?, building_id = 0 WHERE game_id = ? AND id = ?
		`, hab.ID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET habitation_id = ?, soul_in_habitation_id = ?, building_id = 0, soul_in_building_id = 0
			WHERE game_id = ? AND group_id = ? AND COALESCE(current_health, 0) > 0
		`, hab.ID, hab.ID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported ENTH executor"}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, math.Min(avail, habitationEnterExitTime)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{
		Status:       orders.StatusSuccessful,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}

// ActionExitHabitation implements myr_EXIt_Habitation (EXIH) / msim_enter_habitation.
// Runtime args: [0]=executor (char/group).
func ActionExitHabitation(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXIH missing executor"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXIH invalid executor"}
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
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{}, habitationCheck, env.Executor); !ok {
		return res
	}

	switch objType {
	case int(objects.Character):
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || c.HabitationID <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "not inside a habitation"}
		}
		// Character_Exit_Habitation relocates the character to Location_Of(habitation).
		m, x, y, err := habitationCoords(ctx, db, gameID, c.HabitationID, c.MapID, c.XCoord, c.YCoord)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET habitation_id = 0, soul_in_habitation_id = 0, building_id = 0, soul_in_building_id = 0,
			    body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
			    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?
			WHERE game_id = ? AND id = ?
		`, m, x, y, m, x, y, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s left the habitation.", c.NameEN),
			fmt.Sprintf("%s verließ die Siedlung.", c.NameDE),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		m, x, y, habID, _, err := groupLocation(ctx, db, gameID, objID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || habID <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "group not inside a habitation"}
		}
		// Group_Exit_Habitation relocates the group to Location_Of(habitation);
		// groupLocation already resolved the habitation's coordinates.
		if _, err := db.ExecContext(ctx, `
			UPDATE groups SET habitation_id = 0, building_id = 0, map_id = ?, x_coord_id = ?, y_coord_id = ? WHERE game_id = ? AND id = ?
		`, m, x, y, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET habitation_id = 0, soul_in_habitation_id = 0, building_id = 0, soul_in_building_id = 0
			WHERE game_id = ? AND group_id = ? AND COALESCE(current_health, 0) > 0
		`, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported EXIH executor"}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, math.Min(avail, habitationEnterExitTime)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{
		Status:       orders.StatusSuccessful,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}

// ActionEnterBuilding implements myr_ENTer_Building (ENTB) / msim_enter_building.
// Runtime args: [0]=executor (char/group), [1]=building.
func ActionEnterBuilding(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "ENTB missing executor or building"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	_, bldID := parseObjectArg(args[idx+1], int(objects.Building))
	if objID <= 0 || bldID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "ENTB invalid executor or building"}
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
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{Type: objects.Building, ID: bldID}, enterBuildingCheck, env.Executor); !ok {
		return res
	}

	bld, err := LoadBuilding(ctx, db, gameID, bldID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "building not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	// Verify executor is in the building's habitation (if any) or in the same area.
	var curMap, curX, curY, curHab int64
	switch objType {
	case int(objects.Character):
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "character not found"}
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		curMap, curX, curY, curHab, _, err = characterEffectiveLocation(ctx, db, c)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		curMap, curX, curY, curHab, _, err = groupLocation(ctx, db, gameID, objID)
		if errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "group not found"}
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported ENTB executor"}
	}

	if bld.HabitationID > 0 {
		if curHab != bld.HabitationID {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "must be inside the building's habitation"}
		}
	} else if bld.MapID > 0 && (curMap != bld.MapID || curX != bld.X || curY != bld.Y) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "not in building's area"}
	}

	if bld.EntryFee > 0 && objType == int(objects.Character) {
		paid, err := DeductMoneyFromCharacter(ctx, db, gameID, objID, bld.EntryFee)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if !paid {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "cannot afford building entry fee"}
		}
	}

	switch objType {
	case int(objects.Character):
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET building_id = ?, soul_in_building_id = ? WHERE game_id = ? AND id = ?
		`, bld.ID, bld.ID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s entered %s.", c.NameEN, bld.NameEN),
			fmt.Sprintf("%s betrat %s.", c.NameDE, bld.NameDE),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		if _, err := db.ExecContext(ctx, `
			UPDATE groups SET building_id = ? WHERE game_id = ? AND id = ?
		`, bld.ID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET building_id = ?, soul_in_building_id = ?
			WHERE game_id = ? AND group_id = ? AND COALESCE(current_health, 0) > 0
		`, bld.ID, bld.ID, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, math.Min(avail, buildingEnterExitTime)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{
		Status:       orders.StatusSuccessful,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}

// ActionExitBuilding implements myr_EXIt_Building (EXIB) / msim_enter_building.
// Runtime args: [0]=executor (char/group).
func ActionExitBuilding(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXIB missing executor"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXIB invalid executor"}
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
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{}, exitBuildingCheck, env.Executor); !ok {
		return res
	}

	switch objType {
	case int(objects.Character):
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || c.BuildingID <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "not inside a building"}
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET building_id = 0, soul_in_building_id = 0 WHERE game_id = ? AND id = ?
		`, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s left the building.", c.NameEN),
			fmt.Sprintf("%s verließ das Gebäude.", c.NameDE),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	case int(objects.Group):
		_, _, _, _, bldID, err := groupLocation(ctx, db, gameID, objID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || bldID <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "group not inside a building"}
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE groups SET building_id = 0 WHERE game_id = ? AND id = ?
		`, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET building_id = 0, soul_in_building_id = 0
			WHERE game_id = ? AND group_id = ? AND COALESCE(current_health, 0) > 0
		`, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported EXIB executor"}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, math.Min(avail, buildingEnterExitTime)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{
		Status:       orders.StatusSuccessful,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}

// makeFindAction implements myr_FIND (FIND) / msim_find.
// Runtime args: [0]=searcher (char/group), [1]=target (char/group/building/habitation), [2]=days (optional).
func makeFindAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "FIND missing searcher or target"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		objType, objID := parseObjectArg(args[idx], int(objects.Character))
		targetType, targetID := parseObjectArg(args[idx+1], int(objects.Character))
		if objID <= 0 || targetID <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "FIND invalid searcher or target"}
		}
		ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "searcher does not belong to position"}
		}
		avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if avail <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
		}

		days := 0.5
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > avail {
			days = avail
		}

		// Determine searcher's area and perception skill.
		var sMap, sX, sY int64
		perception := 3.0
		advSkill := 0.0
		var searcherNameEN, searcherNameDE string
		var reportCharID int64
		switch objType {
		case int(objects.Character):
			c, err := LoadCharacterState(ctx, db, gameID, objID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err != nil || c.CurrentHealth <= 0 {
				return orders.ActionResult{Status: orders.StatusUserError, Message: "searcher unavailable"}
			}
			sMap, sX, sY, _, _, err = characterEffectiveLocation(ctx, db, c)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			perception = c.Perception
			if advSkill, err = EffectiveSkillLevel(ctx, db, gameID, c.ID, SkillAdventuring); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			searcherNameEN, searcherNameDE = c.NameEN, c.NameDE
			reportCharID = c.ID
		case int(objects.Group):
			var err error
			sMap, sX, sY, _, _, err = groupLocation(ctx, db, gameID, objID)
			if errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusUserError, Message: "group not found"}
			}
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			members, err := groupMemberIDs(ctx, db, gameID, objID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if len(members) > 0 {
				reportCharID = members[0]
				c, err := LoadCharacterState(ctx, db, gameID, members[0])
				if err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				perception = c.Perception
				if advSkill, err = EffectiveSkillLevel(ctx, db, gameID, c.ID, SkillAdventuring); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				searcherNameEN, searcherNameDE = c.NameEN, c.NameDE
			}
		default:
			return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported FIND executor"}
		}

		// Check whether target is in the same area and determine its stealth/hiddeness.
		tMap, tX, tY, tErr := resolveTargetCoords(ctx, db, gameID, args[idx+1], sMap)
		if tErr != nil && !errors.Is(tErr, sql.ErrNoRows) && !errors.Is(tErr, errBadTarget) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: tErr.Error()}
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if tErr != nil || tMap != sMap || tX != sX || tY != sY {
			if reportCharID > 0 {
				if err := insertCharacterEventReport(ctx, db, gameID, reportCharID, env.Executor.Day,
					fmt.Sprintf("%s searched the area for %.2f day(s) but found no trace of the target.", searcherNameEN, days),
					fmt.Sprintf("%s durchsuchte das Gebiet %.2f Tag(e) lang, fand aber keine Spur des Ziels.", searcherNameDE, days),
				); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
			}
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID}
		}

		difficulty := 1.0
		switch targetType {
		case int(objects.Character):
			var stealth float64
			err := db.QueryRowContext(ctx, `SELECT COALESCE(applying_stealth, 0) FROM characters WHERE game_id = ? AND id = ?`, gameID, targetID).Scan(&stealth)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			difficulty += stealth
		case int(objects.Building):
			b, err := LoadBuilding(ctx, db, gameID, targetID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			difficulty += b.Hiddeness
		case int(objects.Habitation):
			h, err := LoadHabitation(ctx, db, gameID, targetID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			difficulty += h.Hiddeness
		}

		searchPower := perception + advSkill*0.5 + math.Min(2.0, days*2.0)
		prob := UnopposedSkillTestProb(searchPower, difficulty)
		if rng.Rnd64() <= prob {
			if reportCharID > 0 {
				if err := insertCharacterEventReport(ctx, db, gameID, reportCharID, env.Executor.Day,
					fmt.Sprintf("%s searched for %.2f day(s) and located target #%d at (%d/%d).", searcherNameEN, days, targetID, tX, tY),
					fmt.Sprintf("%s suchte %.2f Tag(e) lang und fand Ziel Nr. %d bei (%d/%d).", searcherNameDE, days, targetID, tX, tY),
				); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
			}
			return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
		}

		if reportCharID > 0 {
			if err := insertCharacterEventReport(ctx, db, gameID, reportCharID, env.Executor.Day,
				fmt.Sprintf("%s searched for %.2f day(s) but failed to locate target #%d.", searcherNameEN, days, targetID),
				fmt.Sprintf("%s suchte %.2f Tag(e) lang, konnte Ziel Nr. %d jedoch nicht finden.", searcherNameDE, days, targetID),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		}
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID}
	}
}
