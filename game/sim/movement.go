package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"app/game/objects"
	"app/game/orders"
)

const (
	freshnessLossPerTravelDay = 0.25
)

// ActionMove implements myr_MOVe (MOV) / msim_movement.
// Runtime args: [0]=mover (char/group), [1]=directions string, ..., [8]=use_roads (optional).
func ActionMove(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "MOV missing mover or directions"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "MOV invalid mover"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "mover does not belong to position"}
	}
	avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if avail <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
	}
	mover := objects.Object{Type: objects.Type(objType), ID: objID}
	location, err := locationOf(ctx, db, gameID, mover)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, mover, objects.Object{}, movementCheck.at(location), env.Executor); !ok {
		return res
	}

	dirs, err := ParseDirections(args[idx+1].String())
	if err != nil {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: err.Error()}
	}
	useRoads := true
	if len(args) > idx+8 && !args[idx+8].IsNull() {
		useRoads = args[idx+8].Bool()
	}

	mapID, x, y, err := moverCoords(ctx, db, gameID, objType, objID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, errBadTarget) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || mapID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "mover has no valid map coordinates"}
	}

	stepsTaken := 0
	timeSpent := 0.0
	for _, dir := range dirs {
		fromArea, err := LoadArea(ctx, db, gameID, mapID, x, y)
		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		nx, ny := NeighborCoords(x, y, dir)
		toArea, err := LoadArea(ctx, db, gameID, mapID, nx, ny)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || !toArea.IsLand() {
			break
		}
		cost := StepTimeCost(fromArea, toArea, dir, useRoads)
		if timeSpent+cost > avail+0.25 {
			break
		}
		x, y = nx, ny
		timeSpent += cost
		stepsTaken++
	}

	if stepsTaken == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "could not take any movement step"}
	}

	if err := relocateMoverToArea(ctx, db, gameID, objType, objID, mapID, x, y, timeSpent); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, ExecutorType: objType, ExecutorID: objID, Message: err.Error()}
	}

	if objType == int(objects.Character) {
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s traveled %d area(s) to (%d/%d).", c.NameEN, stepsTaken, x, y),
			fmt.Sprintf("%s reiste %d Gebiet(e) nach (%d/%d).", c.NameDE, stepsTaken, x, y),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}

	status := orders.StatusSuccessful
	if stepsTaken < len(dirs) {
		status = orders.StatusHalfSuccessful
	}
	return orders.ActionResult{
		Status:       status,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}

// ActionMoveTo implements myr_MOVe_To (MOVT) / msim_movement.
// Runtime args: [0]=mover (char/group), [1]=target (area, habitation, building, character, group), ..., [8]=use_roads.
func ActionMoveTo(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "MOVT missing mover or target"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "MOVT invalid mover"}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "mover does not belong to position"}
	}
	avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if avail <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
	}
	mover := objects.Object{Type: objects.Type(objType), ID: objID}
	location, err := locationOf(ctx, db, gameID, mover)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, mover, objects.Object{}, movementCheck.at(location), env.Executor); !ok {
		return res
	}

	useRoads := true
	if len(args) > idx+8 && !args[idx+8].IsNull() {
		useRoads = args[idx+8].Bool()
	}

	mapID, x, y, err := moverCoords(ctx, db, gameID, objType, objID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, errBadTarget) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || mapID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "mover has no valid map coordinates"}
	}

	tMap, tx, ty, err := resolveTargetCoords(ctx, db, gameID, args[idx+1], mapID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, errBadTarget) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || tMap != mapID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "target coordinates not reachable on current map"}
	}

	if x == tx && y == ty {
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
	}

	stepsTaken := 0
	timeSpent := 0.0
	const maxSteps = 20
	for stepsTaken < maxSteps && (x != tx || y != ty) {
		fromArea, err := LoadArea(ctx, db, gameID, mapID, x, y)
		if errors.Is(err, sql.ErrNoRows) {
			break
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		dir := DirectionTowards(x, y, tx, ty)
		if dir == DirNone {
			break
		}
		// Try primary direction, then slight detours (+/- 1 octant) if blocked by water.
		chosenDir := DirNone
		var toArea AreaInfo
		for _, cand := range []int{dir, (dir % 8) + 1, ((dir + 6) % 8) + 1} {
			nx, ny := NeighborCoords(x, y, cand)
			a, err := LoadArea(ctx, db, gameID, mapID, nx, ny)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err == nil && a.IsLand() {
				chosenDir = cand
				toArea = a
				break
			}
		}
		if chosenDir == DirNone {
			break
		}
		cost := StepTimeCost(fromArea, toArea, chosenDir, useRoads)
		if timeSpent+cost > avail+0.25 {
			break
		}
		x, y = toArea.X, toArea.Y
		timeSpent += cost
		stepsTaken++
	}

	if stepsTaken == 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: objType, ExecutorID: objID, Message: "could not advance toward target"}
	}

	if err := relocateMoverToArea(ctx, db, gameID, objType, objID, mapID, x, y, timeSpent); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, ExecutorType: objType, ExecutorID: objID, Message: err.Error()}
	}

	if objType == int(objects.Character) {
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s traveled toward (%d/%d) and reached (%d/%d).", c.NameEN, tx, ty, x, y),
			fmt.Sprintf("%s reiste Richtung (%d/%d) und erreichte (%d/%d).", c.NameDE, tx, ty, x, y),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}

	status := orders.StatusHalfSuccessful
	if x == tx && y == ty {
		status = orders.StatusSuccessful
	}
	return orders.ActionResult{
		Status:       status,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}

func moverCoords(ctx context.Context, db DB, gameID int64, objType int, objID int64) (mapID, x, y int64, err error) {
	switch objType {
	case int(objects.Character):
		c, cErr := LoadCharacterState(ctx, db, gameID, objID)
		if cErr != nil {
			return 0, 0, 0, cErr
		}
		m, cx, cy, _, _, err := characterEffectiveLocation(ctx, db, c)
		return m, cx, cy, err
	case int(objects.Group):
		m, gx, gy, _, _, gErr := groupLocation(ctx, db, gameID, objID)
		return m, gx, gy, gErr
	default:
		return 0, 0, 0, fmt.Errorf("%w: unsupported mover type %d", errBadTarget, objType)
	}
}

// errBadTarget marks an object argument that names no place, as opposed to a failed lookup.
var errBadTarget = errors.New("bad target")

func resolveTargetCoords(ctx context.Context, db DB, gameID int64, v orders.Value, defaultMapID int64) (mapID, x, y int64, err error) {
	raw := strings.TrimSpace(v.String())
	if raw == "" {
		return 0, 0, 0, fmt.Errorf("%w: empty", errBadTarget)
	}
	// Check for area syntax "a#1/22/17" or "(22/17)" or "22/17".
	trimmed := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(raw), "a#"), "k#")
	trimmed = strings.Trim(trimmed, "()")
	if strings.Contains(trimmed, "/") {
		parts := strings.Split(trimmed, "/")
		if len(parts) == 2 {
			x, err1 := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
			y, err2 := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
			if err1 == nil && err2 == nil {
				return defaultMapID, x, y, nil
			}
		} else if len(parts) == 3 {
			m, err0 := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
			x, err1 := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
			y, err2 := strconv.ParseInt(strings.TrimSpace(parts[2]), 10, 64)
			if err0 == nil && err1 == nil && err2 == nil {
				return m, x, y, nil
			}
		}
	}

	tType, tID := parseObjectArg(v, int(objects.Habitation))
	if tID <= 0 {
		return 0, 0, 0, fmt.Errorf("%w: cannot parse %q", errBadTarget, raw)
	}
	switch tType {
	case int(objects.Character):
		return moverCoords(ctx, db, gameID, int(objects.Character), tID)
	case int(objects.Group):
		return moverCoords(ctx, db, gameID, int(objects.Group), tID)
	case int(objects.Habitation):
		err = db.QueryRowContext(ctx, `SELECT COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0) FROM habitations WHERE game_id = ? AND id = ?`, gameID, tID).Scan(&mapID, &x, &y)
		return
	case int(objects.Building):
		err = db.QueryRowContext(ctx, `SELECT COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0) FROM buildings WHERE game_id = ? AND id = ?`, gameID, tID).Scan(&mapID, &x, &y)
		return
	default:
		return 0, 0, 0, fmt.Errorf("%w: unsupported type %d", errBadTarget, tType)
	}
}

func relocateMoverToArea(ctx context.Context, db DB, gameID int64, objType int, objID, mapID, x, y int64, timeSpent float64) error {
	freshLoss := timeSpent * freshnessLossPerTravelDay
	switch objType {
	case int(objects.Character):
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
			    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?,
			    habitation_id = 0, building_id = 0,
			    soul_in_habitation_id = 0, soul_in_building_id = 0,
			    current_freshness = MAX(0, COALESCE(current_freshness, 1) - ?)
			WHERE game_id = ? AND id = ?
		`, mapID, x, y, mapID, x, y, freshLoss, gameID, objID); err != nil {
			return err
		}
	case int(objects.Group):
		if _, err := db.ExecContext(ctx, `
			UPDATE groups
			SET map_id = ?, x_coord_id = ?, y_coord_id = ?,
			    habitation_id = 0, building_id = 0
			WHERE game_id = ? AND id = ?
		`, mapID, x, y, gameID, objID); err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx, `
			UPDATE characters
			SET body_map_id = ?, body_x_coord_id = ?, body_y_coord_id = ?,
			    soul_map_id = ?, soul_x_coord_id = ?, soul_y_coord_id = ?,
			    habitation_id = 0, building_id = 0,
			    soul_in_habitation_id = 0, soul_in_building_id = 0,
			    current_freshness = MAX(0, COALESCE(current_freshness, 1) - ?)
			WHERE game_id = ? AND group_id = ? AND COALESCE(current_health, 0) > 0
		`, mapID, x, y, mapID, x, y, freshLoss, gameID, objID); err != nil {
			return err
		}
	}
	return ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, timeSpent)
}
