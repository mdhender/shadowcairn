package sim

import (
	"context"
	"fmt"

	"app/game/objects"
	"app/game/orders"
)

// Check is a condition of mstd_character_actions_check (gci_CHECK_*). For a
// group, the "one" conditions hold when at least one member meets them and the
// "all" conditions when every member does.
type Check int

const (
	CheckDoesntMatter Check = 0
	CheckMustBeTrue   Check = 1  // gci_CHECK_MUST_BE_TRUE_FOR_ONLY_ONE
	CheckTrueForAll   Check = 2  // gci_CHECK_MUST_BE_TRUE_FOR_ALL
	CheckMustBeFalse  Check = -1 // gci_CHECK_MUST_BE_FALSE_FOR_ONLY_ONE
	CheckFalseForAll  Check = -2 // gci_CHECK_MUST_BE_FALSE_FOR_ALL
)

// StatusCheck is legacy's Check_Parameter for one object.
//
// SIMPLIFIED: the spirit space and material body conditions are left out,
// since the port has no spirit space yet; legacy's Check_Constellation_Of_Spheres
// still stops in the debugger on every failure.
type StatusCheck struct {
	Imprisoned, Hospitalized, Dead, Enslaved, Traveling Check
	EmptyGroup                                          Check
}

// The acting parameters each legacy action passes to
// Ensure_Correct_Action_Parameters.
var (
	// msim_movement.Movement_Main, for MOV and MOVT.
	movementCheck = StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}
	// msim_enter_habitation.Simulation_Preparation_For_Entering and Exit_Habitation.
	habitationCheck = StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}
	// msim_enter_building.Enter_Building.
	enterBuildingCheck = StatusCheck{Imprisoned: CheckFalseForAll, Hospitalized: CheckFalseForAll, Dead: CheckFalseForAll, Enslaved: CheckFalseForAll, Traveling: CheckFalseForAll}
	// msim_enter_building.Exit_Building.
	exitBuildingCheck = StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse}
	// msim_dungeon_adventure.Dungeon_Main.
	exploreDungeonCheck = StatusCheck{Imprisoned: CheckFalseForAll, Hospitalized: CheckFalseForAll, Dead: CheckFalseForAll, Enslaved: CheckFalseForAll, EmptyGroup: CheckMustBeFalse}
)

// checkActionParameters implements the status part of
// mstd_character_actions_check.Ensure_Correct_Action_Parameters: acting and
// target must differ, groups must (not) be empty, and characters and groups
// must meet each status condition. Callers check the object types, the
// executor's position and its time first. ok is false with the user or system
// error to return when a condition fails or cannot be read.
//
// SIMPLIFIED: the minimum age and ableness checks, the type, position, owner
// and group comparisons, and the Find_Main step that moves the actor to its
// target are not ported yet; no caller wired so far asks for them.
func checkActionParameters(ctx context.Context, db DB, gameID int64, acting, target objects.Object, actingCheck, targetCheck StatusCheck) (orders.ActionResult, bool) {
	fail := func(msg string) (orders.ActionResult, bool) {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(acting.Type), ExecutorID: acting.ID, Message: msg}, false
	}
	broken := func(err error) (orders.ActionResult, bool) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}, false
	}
	if acting.ID > 0 && acting == target {
		return fail("acting and target are the same")
	}
	for _, side := range []struct {
		obj   objects.Object
		check StatusCheck
		role  string
	}{{acting, actingCheck, "acting"}, {target, targetCheck, "target"}} {
		if side.obj.Type != objects.Group || side.check.EmptyGroup == CheckDoesntMatter {
			continue
		}
		size, err := groupSize(ctx, db, gameID, side.obj.ID)
		if err != nil {
			return broken(err)
		}
		if !conditionOK(side.check.EmptyGroup, size == 0) {
			if size == 0 {
				return fail(side.role + " group is empty")
			}
			return fail(side.role + " group is not empty")
		}
	}
	for _, side := range []struct {
		obj   objects.Object
		check StatusCheck
	}{{acting, actingCheck}, {target, targetCheck}} {
		msg, err := checkStatuses(ctx, db, gameID, side.obj, side.check)
		if err != nil {
			return broken(err)
		}
		if msg != "" {
			return fail(msg)
		}
	}
	return orders.ActionResult{}, true
}

// conditionOK implements Check_Condition_OK for one value.
func conditionOK(c Check, value bool) bool {
	switch c {
	case CheckMustBeTrue, CheckTrueForAll:
		return value
	case CheckMustBeFalse, CheckFalseForAll:
		return !value
	}
	return true
}

// groupSize implements mstd_group.Group_Size with its defaults: the souls in
// the group or a direct subgroup plus the soldiers of their soldier units.
func groupSize(ctx context.Context, db DB, gameID, groupID int64) (int64, error) {
	var n int64
	err := db.QueryRowContext(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM characters c JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
		   WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?))
		+ (SELECT COALESCE(SUM(su.amount), 0) FROM soldier_units su JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
		   WHERE su.game_id = ? AND (g.id = ? OR g.parent_group_id = ?))`,
		gameID, groupID, groupID, gameID, groupID, groupID).Scan(&n)
	return n, err
}

// The flag expressions of Are_All_Flag_Status for characters and, through
// Field_Name_for_Soldier_Units, for soldier units.
var statusFlags = []struct {
	name, character, soldiers string
	check                     func(StatusCheck) Check
}{
	{"imprisoned", "COALESCE(c.imprisoned, 0) <> 0", "COALESCE(su.prisoners, 0) <> 0", func(s StatusCheck) Check { return s.Imprisoned }},
	{"hospitalized", "COALESCE(c.hospitalized, 0) <> 0", "COALESCE(su.freshness, 0) = 0", func(s StatusCheck) Check { return s.Hospitalized }},
	{"dead", "COALESCE(c.current_health, 0) <= 0", "COALESCE(su.unwounded, 0) <= 0", func(s StatusCheck) Check { return s.Dead }},
	{"enslaved", "COALESCE(c.enslaved, 0) <> 0", "COALESCE(su.prisoners, 0) <> 0", func(s StatusCheck) Check { return s.Enslaved }},
}

// checkStatuses implements Check_All_Parameters and Check_Some_Status for a
// character or group with at least one person. Legacy runs every condition
// and reports the last one that fails, so this does too.
func checkStatuses(ctx context.Context, db DB, gameID int64, obj objects.Object, sc StatusCheck) (string, error) {
	if obj.ID <= 0 || (obj.Type != objects.Character && obj.Type != objects.Group) {
		return "", nil
	}
	if obj.Type == objects.Group {
		size, err := groupSize(ctx, db, gameID, obj.ID)
		if err != nil || size < 1 {
			return "", err
		}
	}
	var msg string
	for _, f := range statusFlags {
		c := f.check(sc)
		if c == CheckDoesntMatter {
			continue
		}
		all, some, err := statusOf(ctx, db, gameID, obj, f.character, f.soldiers)
		if err != nil {
			return "", err
		}
		if m := statusFailure(obj, c, all, some, f.name); m != "" {
			msg = m
		}
	}
	if sc.Traveling != CheckDoesntMatter {
		moving, err := isTraveling(ctx, db, gameID, obj)
		if err != nil {
			return "", err
		}
		if m := statusFailure(obj, sc.Traveling, moving, moving, "traveling"); m != "" {
			msg = m
		}
	}
	return msg, nil
}

func statusFailure(obj objects.Object, c Check, all, some bool, state string) string {
	if obj.Type != objects.Group {
		switch {
		case (c == CheckMustBeTrue || c == CheckTrueForAll) && !all:
			return "the character is not " + state
		case (c == CheckMustBeFalse || c == CheckFalseForAll) && all:
			return "the character is " + state
		}
		return ""
	}
	switch {
	case c == CheckTrueForAll && !all:
		return "not all of the group's members are " + state
	case c == CheckMustBeFalse && all:
		return "all of the group's members are " + state
	case c == CheckMustBeTrue && !some:
		return "none of the group's members is " + state
	case c == CheckFalseForAll && some:
		return "one of the group's members is " + state
	}
	return ""
}

// statusOf implements mstd_character_actions.Are_All_Flag_Status: whether all
// and whether any of the souls in a group or its direct subgroups, and of its
// soldier units, have the flag.
//
// INTENT: the 2003-11-03 rewrite of Are_All_Flag_Status, which added
// subgroups and soldier units to the 2003-03-31 Are_All_Dead and its siblings,
// lost the flag for the group's own members to AND/OR precedence and reads
// soldier units through fi_in_group, a column tkey_soldier_unit does not have.
// The earlier version tested each member's flag, and the function exists to
// test flags, so this tests the flag of every member and finds soldier units
// through their group (fi_group), as Group_Size does.
func statusOf(ctx context.Context, db DB, gameID int64, obj objects.Object, characterFlag, soldierFlag string) (all, some bool, err error) {
	var n, flagged int64
	switch obj.Type {
	case objects.Character:
		err = db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*), COALESCE(SUM(%s), 0) FROM characters c WHERE c.game_id = ? AND c.id = ?`, characterFlag),
			gameID, obj.ID).Scan(&n, &flagged)
	case objects.Group:
		err = db.QueryRowContext(ctx, fmt.Sprintf(`
			SELECT COUNT(*), COALESCE(SUM(flag), 0) FROM (
			  SELECT (%s) AS flag FROM characters c JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
			  WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?)
			  UNION ALL
			  SELECT (%s) FROM soldier_units su JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
			  WHERE su.game_id = ? AND (g.id = ? OR g.parent_group_id = ?))`, characterFlag, soldierFlag),
			gameID, obj.ID, obj.ID, gameID, obj.ID, obj.ID).Scan(&n, &flagged)
	}
	return flagged == n, flagged > 0, err
}

// isTraveling implements Are_All_Traveling through
// msim_movement.Current_Speed_Of(gob, True) > 0: a character in a group
// travels with its group, a group with its parent group, and a character on
// its own by its soul's movement.
func isTraveling(ctx context.Context, db DB, gameID int64, obj objects.Object) (bool, error) {
	var moving bool
	var err error
	switch obj.Type {
	case objects.Character:
		err = db.QueryRowContext(ctx, `
			SELECT CASE WHEN COALESCE(c.group_id, 0) > 0 THEN
			         COALESCE((SELECT COALESCE(p.currently_moving, 0) <> 0 AND COALESCE(p.speed_selected, 0) > 0
			                   FROM groups g LEFT JOIN groups p ON p.game_id = g.game_id AND p.id = COALESCE(NULLIF(g.parent_group_id, 0), g.id)
			                   WHERE g.game_id = c.game_id AND g.id = c.group_id), 0)
			       ELSE COALESCE(c.soul_currently_moving, 0) <> 0 AND COALESCE(c.soul_speed_selected, 0) > 0 END
			FROM characters c WHERE c.game_id = ? AND c.id = ?`, gameID, obj.ID).Scan(&moving)
	case objects.Group:
		err = db.QueryRowContext(ctx, `
			SELECT COALESCE(p.currently_moving, 0) <> 0 AND COALESCE(p.speed_selected, 0) > 0
			FROM groups g JOIN groups p ON p.game_id = g.game_id AND p.id = COALESCE(NULLIF(g.parent_group_id, 0), g.id)
			WHERE g.game_id = ? AND g.id = ?`, gameID, obj.ID).Scan(&moving)
	}
	return moving, err
}
