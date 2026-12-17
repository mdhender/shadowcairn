package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"app/game/objects"
	"app/game/orders"
)

// ActionMove implements myr_MOVe (MOV).
// Runtime args: [0]=mover (char/group), [1]=directions, [2]=minimum speed, ..., [8]=use_roads.
func ActionMove(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	return travelOrder(ctx, env, args, func(objType int, objID, mapID, x, y int64) (string, *orders.ActionResult) {
		dirs, err := ParseDirections(args[env.Order.FirstRuntimeParamIndex+1].String())
		if err != nil {
			return "", &orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: err.Error()}
		}
		steps := make([]byte, len(dirs))
		for i, d := range dirs {
			steps[i] = byte('0' + d)
		}
		return string(steps), nil
	})
}

// ActionMoveTo implements myr_MOVe_To (MOVT): on the first day it lays a
// straight line of steps to the target's area, which MOV's travel follows.
// Runtime args: [0]=mover (char/group), [1]=target (area, habitation, building, character, group), [2]=minimum speed, ..., [8]=use_roads.
func ActionMoveTo(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	return travelOrder(ctx, env, args, func(objType int, objID, mapID, x, y int64) (string, *orders.ActionResult) {
		tMap, tx, ty, err := resolveTargetCoords(ctx, env.Executor.DB, env.Executor.GameID, args[env.Order.FirstRuntimeParamIndex+1], mapID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, errBadTarget) {
			return "", &orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || tMap != mapID {
			return "", &orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "target coordinates not reachable on current map"}
		}
		if x == tx && y == ty {
			// Text 914: the executor is already at the target.
			return "", &orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
		}
		return drawLineSteps(x, y, tx, ty), nil
	})
}

// travelOrder is the part myr_MOVe and myr_MOVe_To share: one travel day's
// worth of the time left, and a tdta_movement record that carries the steps
// still to take and the options to the next day while the order is Begun.
// begin works out the steps on the journey's first day, or ends the order.
//
// SIMPLIFIED: a character gets one event line a day instead of
// Movement_Main's travel report.
func travelOrder(ctx context.Context, env *orders.ExecEnv, args []orders.Value, begin func(objType int, objID, mapID, x, y int64) (string, *orders.ActionResult)) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: env.Order.OrderCode + " missing mover or destination"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	if objID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: env.Order.OrderCode + " invalid mover"}
	}
	fail := func(err error) orders.ActionResult {
		return orders.ActionResult{Status: orders.StatusSystemError, ExecutorType: objType, ExecutorID: objID, Message: err.Error()}
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return fail(err)
	}
	if ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "mover does not belong to position"}
	}
	today, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
	if err != nil {
		return fail(err)
	}
	if today <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
	}
	mover := objects.Object{Type: objects.Type(objType), ID: objID}
	location, err := locationOf(ctx, db, gameID, mover)
	if err != nil {
		return fail(err)
	}
	if res, ok := checkActionParameters(ctx, db, gameID, mover, objects.Object{}, movementCheck.at(location), env.Executor); !ok {
		return res
	}
	mapID, x, y, err := moverCoords(ctx, db, gameID, objType, objID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, errBadTarget) {
		return fail(err)
	}
	if err != nil || mapID <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "mover has no valid map coordinates"}
	}

	charID, groupID := objID, int64(0)
	if mover.Type == objects.Group {
		charID, groupID = 0, objID
	}
	var recordID int64
	var steps string
	minSpeed, useRoads := float64(defaultMinimumSpeed), true
	err = db.QueryRowContext(ctx, `SELECT id, COALESCE(step_directions, ''), COALESCE(minimum_speed, ?), COALESCE(use_roads, 1) FROM movements WHERE game_id = ? AND COALESCE(character_id, 0) = ? AND COALESCE(group_id, 0) = ?`,
		defaultMinimumSpeed, gameID, charID, groupID).Scan(&recordID, &steps, &minSpeed, &useRoads)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		var res *orders.ActionResult
		if steps, res = begin(objType, objID, mapID, x, y); res != nil {
			return *res
		}
		if len(args) > idx+2 && !args[idx+2].IsNull() {
			minSpeed = args[idx+2].Float64()
		}
		if len(args) > idx+8 && !args[idx+8].IsNull() {
			useRoads = args[idx+8].Bool()
		}
	case err != nil:
		return fail(err)
	}

	days := today * workingHours / travelHours
	nonTravel := max(days-1, 0)
	days = min(days, 1)

	p, err := loadParty(ctx, db, gameID, mover)
	if err != nil {
		return fail(err)
	}
	season, err := seasonOf(ctx, db, gameID, env.Executor.Day)
	if err != nil {
		return fail(err)
	}
	area, err := loadTravelArea(ctx, db, gameID, season, mapID, x, y)
	if err != nil {
		return fail(err)
	}
	j := &journey{party: p, gameID: gameID, season: season, area: area, daysLeft: days, minSpeed: minSpeed, useRoads: useRoads}
	position := `SELECT COALESCE(half_axis, 1), COALESCE(traverse_point, 0) FROM characters WHERE game_id = ? AND id = ?`
	if mover.Type == objects.Group {
		position = `SELECT COALESCE(half_axis, 1), COALESCE(traverse_point, 0) FROM groups WHERE game_id = ? AND id = ?`
	}
	if err := db.QueryRowContext(ctx, position, gameID, objID).Scan(&j.halfAxis, &j.traverse); err != nil {
		return fail(err)
	}

	left, status, err := j.travelMain(ctx, db, steps)
	if err != nil {
		return fail(err)
	}
	if err := saveJourney(ctx, db, gameID, mover, j, status == orders.StatusBegun); err != nil {
		return fail(err)
	}
	if status == orders.StatusBegun {
		if recordID == 0 {
			if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM movements WHERE game_id = ?`, gameID).Scan(&recordID); err != nil {
				return fail(err)
			}
			if _, err := db.ExecContext(ctx, `INSERT INTO movements (game_id, id, character_id, group_id, order_to_be_executed_id, minimum_speed, use_roads) VALUES (?, ?, NULLIF(?, 0), NULLIF(?, 0), ?, ?, ?)`,
				gameID, recordID, charID, groupID, env.Order.ID, minSpeed, useRoads); err != nil {
				return fail(err)
			}
		}
		if _, err := db.ExecContext(ctx, `UPDATE movements SET step_directions = NULLIF(?, '') WHERE game_id = ? AND id = ?`, left, gameID, recordID); err != nil {
			return fail(err)
		}
	} else if recordID > 0 {
		if _, err := db.ExecContext(ctx, `DELETE FROM movements WHERE game_id = ? AND id = ?`, gameID, recordID); err != nil {
			return fail(err)
		}
	}
	used := today - (j.daysLeft+nonTravel)*travelHours/workingHours
	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, used); err != nil {
		return fail(err)
	}

	if objType == int(objects.Character) && (j.entered > 0 || status == orders.StatusBegun) {
		c, err := LoadCharacterState(ctx, db, gameID, objID)
		if err != nil {
			return fail(err)
		}
		if err := insertCharacterEventReport(ctx, db, gameID, objID, env.Executor.Day,
			fmt.Sprintf("%s traveled %d area(s) to (%d/%d).", c.NameEN, j.entered, j.area.X, j.area.Y),
			fmt.Sprintf("%s reiste %d Gebiet(e) nach (%d/%d).", c.NameDE, j.entered, j.area.X, j.area.Y),
		); err != nil {
			return fail(err)
		}
	}
	return orders.ActionResult{Status: status, ExecutorType: objType, ExecutorID: objID, Message: j.userErr}
}

// saveJourney moves the party to the area and point on a half-axis it
// reached (Relocate_GObject_with_Text and Set_Subarea_Location) and records
// whether it is still on its way (Save_Current_Speed).
func saveJourney(ctx context.Context, db DB, gameID int64, mover objects.Object, j *journey, underway bool) error {
	if j.entered > 0 {
		if err := relocateMoverToArea(ctx, db, gameID, mover, j.area.MapID, j.area.X, j.area.Y); err != nil {
			return err
		}
	}
	moving, speed := false, defaultMinimumSpeed
	if underway {
		moving, speed = true, int(math.RoundToEven(j.speed))
	}
	if mover.Type == objects.Group {
		_, err := db.ExecContext(ctx, `
			UPDATE groups SET half_axis = ?, traverse_point = ?, move_direction = ?, is_fleet = 0, currently_moving = ?, speed_selected = ?
			WHERE game_id = ? AND id = ?`, j.halfAxis, j.traverse, j.halfAxis, moving, speed, gameID, mover.ID)
		return err
	}
	_, err := db.ExecContext(ctx, `
		UPDATE characters SET
		    half_axis = CASE WHEN COALESCE(separated_soul, 0) = 0 THEN ?1 ELSE half_axis END,
		    traverse_point = CASE WHEN COALESCE(separated_soul, 0) = 0 THEN ?2 ELSE traverse_point END,
		    move_direction = CASE WHEN COALESCE(separated_soul, 0) = 0 THEN ?1 ELSE move_direction END,
		    is_fleet = CASE WHEN COALESCE(separated_soul, 0) = 0 THEN 0 ELSE is_fleet END,
		    currently_moving = CASE WHEN COALESCE(separated_soul, 0) = 0 THEN ?3 ELSE currently_moving END,
		    speed_selected = CASE WHEN COALESCE(separated_soul, 0) = 0 THEN ?4 ELSE speed_selected END,
		    soul_half_axis = ?1, soul_traverse_point = ?2, soul_move_direction = ?1, soul_traversing_edge = 0,
		    soul_currently_moving = ?3, soul_speed_selected = ?4
		WHERE game_id = ?5 AND id = ?6`, j.halfAxis, j.traverse, moving, speed, gameID, mover.ID)
	return err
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

// relocateMoverToArea puts a character, or a group and its living members,
// into an area, out of any habitation or building. Travel does not tire
// anyone: legacy's movement never changes freshness.
func relocateMoverToArea(ctx context.Context, db DB, gameID int64, mover objects.Object, mapID, x, y int64) error {
	if mover.Type == objects.Character {
		_, err := db.ExecContext(ctx, `
			UPDATE characters
			SET body_map_id = ?1, body_x_coord_id = ?2, body_y_coord_id = ?3,
			    soul_map_id = ?1, soul_x_coord_id = ?2, soul_y_coord_id = ?3,
			    habitation_id = 0, building_id = 0, soul_in_habitation_id = 0, soul_in_building_id = 0
			WHERE game_id = ?4 AND id = ?5`, mapID, x, y, gameID, mover.ID)
		return err
	}
	if _, err := db.ExecContext(ctx, `
		UPDATE groups SET map_id = ?, x_coord_id = ?, y_coord_id = ?, habitation_id = 0, building_id = 0
		WHERE game_id = ? AND id = ?`, mapID, x, y, gameID, mover.ID); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `
		UPDATE characters
		SET body_map_id = ?1, body_x_coord_id = ?2, body_y_coord_id = ?3,
		    soul_map_id = ?1, soul_x_coord_id = ?2, soul_y_coord_id = ?3,
		    habitation_id = 0, building_id = 0, soul_in_habitation_id = 0, soul_in_building_id = 0
		WHERE game_id = ?4 AND group_id = ?5 AND COALESCE(current_health, 0) > 0`, mapID, x, y, gameID, mover.ID)
	return err
}
