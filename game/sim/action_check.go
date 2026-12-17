package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"

	"app/game/objects"
	"app/game/orders"
	"app/game/text"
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

// ActionCheck holds the parameters a legacy action passes to
// Ensure_Correct_Action_Parameters. A minimum of 0 is not checked.
type ActionCheck struct {
	Acting, Target StatusCheck
	MinAge         float64
	MinAbleness    float64
	// AllowSameTarget is legacy's b_acting_and_target_must_differ = False.
	AllowSameTarget bool
	// The comparisons of acting and target (v_compare_*).
	Types, Positions, Owners, Groups Compare
	// SkipFind is legacy's b_call_find_routine = False: the actor need not
	// find its target or be in its place.
	SkipFind bool
	// LocationTypes is legacy's v_allowed_location_types: when set, the
	// location the caller gives with at must be one of these types.
	LocationTypes []objects.Type
	location      objects.Object
}

// at returns ac for an action at location, the gob_location its legacy
// routine passes to Ensure_Correct_Action_Parameters.
func (ac ActionCheck) at(location objects.Object) ActionCheck {
	ac.location = location
	return ac
}

// Compare is a comparison of mstd_character_actions_check (gci_CHECK_SAME_*,
// gci_CHECK_DIFFERENT_*).
type Compare int

const (
	CompareIrrelevant Compare = 0
	CompareSame       Compare = 1
	CompareDifferent  Compare = 2
)

// The parameters each legacy action passes to Ensure_Correct_Action_Parameters.
var (
	// msim_movement.Movement_Main, for MOV and MOVT.
	movementCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, LocationTypes: []objects.Type{objects.Area}}
	// msim_enter_habitation.Simulation_Preparation_For_Entering and Exit_Habitation.
	enterHabitationCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, LocationTypes: []objects.Type{objects.Area}}
	exitHabitationCheck  = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, LocationTypes: []objects.Type{objects.Habitation}}
	// msim_enter_building.Enter_Building.
	enterBuildingCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckFalseForAll, Hospitalized: CheckFalseForAll, Dead: CheckFalseForAll, Enslaved: CheckFalseForAll, Traveling: CheckFalseForAll}, SkipFind: true, LocationTypes: []objects.Type{objects.Area, objects.Habitation, objects.Estate}}
	// msim_enter_building.Exit_Building.
	exitBuildingCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse}}
	// msim_dungeon_adventure.Dungeon_Main.
	exploreDungeonCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckFalseForAll, Hospitalized: CheckFalseForAll, Dead: CheckFalseForAll, Enslaved: CheckFalseForAll, EmptyGroup: CheckMustBeFalse}, SkipFind: true}

	// msim_character_actions_healing.Rest and Treat_Wounds.
	restCheck        = ActionCheck{Acting: StatusCheck{Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}}
	treatWoundsCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}}
	// msim_character_actions_training.Train.
	trainCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, AllowSameTarget: true}
	// msim_character_actions.Odd_Jobs, Forage and Craft_Item.
	oddJobsCheck   = ActionCheck{Acting: mostRestrictive, MinAge: 5, MinAbleness: 0.1, LocationTypes: []objects.Type{objects.Habitation}}
	forageCheck    = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, MinAge: 10, MinAbleness: 0.1, LocationTypes: []objects.Type{objects.Area}}
	craftItemCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, MinAbleness: 0.05, SkipFind: true}
	// msim_organizational_actions.Join_Group and Leave_Group, mstd_group.Create_Group.
	groupMembershipCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse}}
	// mstd_group.Appoint_Leader.
	appointLeaderCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse}, MinAge: 6, MinAbleness: 0.05, SkipFind: true}
	// msim_message.Send_Message.
	sendMessageCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}, MinAge: 5, MinAbleness: 0.1, SkipFind: true}
	// msim_duty.Assign_Duty and Relieve_Duty.
	assignDutyCheck  = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckMustBeFalse, Enslaved: CheckMustBeFalse}, MinAge: 5, MinAbleness: 0.05}
	relieveDutyCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse}, MinAge: 5, MinAbleness: 0.01}
	// msim_set_parameter.SETC_Param_Init and msim_combat.Set_Combat_Tactic.
	aliveCheck = ActionCheck{Acting: StatusCheck{Dead: CheckMustBeFalse}}
	// msim_character_actions_examine.Examine_Habitation, Examine_Building,
	// Examine_Item and Market_Prices.
	examineHabitationCheck = ActionCheck{Acting: mostRestrictive, LocationTypes: []objects.Type{objects.Habitation}}
	examineBuildingCheck   = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, MinAbleness: 0.1, LocationTypes: []objects.Type{objects.Estate, objects.Habitation, objects.Area, objects.Building}}
	examineItemCheck       = ActionCheck{Acting: StatusCheck{Dead: CheckMustBeFalse}, MinAbleness: 0.1, SkipFind: true}
	marketPricesCheck      = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}}
	// msim_character_actions_information.Taverns_Init_All, Visit_Building,
	// Chat and Reveal_Knowledge.
	tavernsCheck         = ActionCheck{Acting: StatusCheck{Imprisoned: CheckFalseForAll, Hospitalized: CheckFalseForAll, Dead: CheckFalseForAll, Enslaved: CheckFalseForAll, EmptyGroup: CheckMustBeFalse}}
	visitBuildingCheck   = ActionCheck{Acting: StatusCheck{Imprisoned: CheckFalseForAll, Hospitalized: CheckFalseForAll, Dead: CheckFalseForAll, Enslaved: CheckFalseForAll, Traveling: CheckFalseForAll, EmptyGroup: CheckMustBeFalse}}
	chatCheck            = ActionCheck{Acting: StatusCheck{Dead: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse}}
	revealKnowledgeCheck = ActionCheck{Acting: StatusCheck{Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse}, AllowSameTarget: true}
	// msim_organizational_actions.Combine_Soldier_Units.
	combineSoldierUnitsCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse}, SkipFind: true, Positions: CompareSame, Groups: CompareSame, Owners: CompareSame}
	// msim_organizational_actions_transfer.Transfer_Item, Destroy_Item and
	// Transfer_Soldier_Unit.
	transferItemCheck    = ActionCheck{Acting: StatusCheck{Imprisoned: CheckFalseForAll, Dead: CheckMustBeFalse, Traveling: CheckFalseForAll, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse, Traveling: CheckFalseForAll}, MinAbleness: 0.1}
	destroyItemCheck     = ActionCheck{Acting: StatusCheck{Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, MinAge: 1, MinAbleness: 0.05}
	transferSoldierCheck = ActionCheck{MinAbleness: 0.1}
	// msim_economy.Buy and Sell.
	buyCheck  = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, LocationTypes: []objects.Type{objects.Habitation, objects.Area}}
	sellCheck = ActionCheck{Acting: mostRestrictive, LocationTypes: []objects.Type{objects.Habitation}}
	// msim_quest.Query_Quest and Claim_Reward.
	questCheck = ActionCheck{Acting: StatusCheck{Dead: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}}
	// msim_magic_generator_spell_symbol.Cast_Spell_Kernel and Cast_Item_Spell_Kernel.
	castSpellCheck = ActionCheck{MinAbleness: 0.01, AllowSameTarget: true}
	// msim_chart.Chart.
	chartCheck = ActionCheck{Acting: mostRestrictive, LocationTypes: []objects.Type{objects.Area}}
	// morg_gamemaster.Special_Action.
	specialActionCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}}

	// msim_character_actions_criminal.
	stealCheck       = ActionCheck{Acting: StatusCheck{Dead: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent}
	spyCheck         = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent}
	assassinateCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent}
	escapeCheck      = ActionCheck{Acting: StatusCheck{Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Traveling: CheckMustBeFalse}}
	freeCheck        = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse, Traveling: CheckMustBeFalse}}
	rescueCheck      = ActionCheck{Acting: mostRestrictive, Target: StatusCheck{Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}}
	// msim_combat.Attack, for ATK and AMBU. Legacy's Ambush was a stub that
	// gave a system error; the port runs AMBU as an attack, so it checks as one.
	attackCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}}
	// msim_combat.Plunder_Player_Order. A position plunders only its own
	// holdings, as the rules table's PLND targets say.
	plunderCheck = ActionCheck{Acting: mostRestrictive, Positions: CompareSame}
	// Strip_Prisoner, for STRP.
	stripPrisonerCheck = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckTrueForAll, Dead: CheckMustBeFalse, Traveling: CheckMustBeFalse}, SkipFind: true}
	// Kidnap, Capture and Arrest, by order code.
	captureChecks = map[string]ActionCheck{
		"KIDN": {Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent},
		"CAPT": {Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent},
		"ARR":  {Acting: mostRestrictive, Target: StatusCheck{Dead: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent},
	}

	// msim_character_actions_diplomatic.
	hireCheck    = ActionCheck{Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}}
	dismissCheck = ActionCheck{Acting: StatusCheck{Dead: CheckMustBeFalse}}
	// Befriend, Convince, Bribe, Threaten and Seduce, by order code.
	diplomaticChecks = map[string]ActionCheck{
		"BFR":  {Acting: StatusCheck{Dead: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent},
		"CONV": {Acting: StatusCheck{Dead: CheckMustBeFalse}, Target: StatusCheck{Dead: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent},
		"BRB":  {Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse}, Target: StatusCheck{Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent},
		"THRT": {Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Target: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse}, Positions: CompareDifferent, Groups: CompareDifferent},
		"SEDC": {Acting: StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse}, Target: StatusCheck{Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse}, MinAge: 15, MinAbleness: 0.4},
	}
)

// mostRestrictive is legacy's Most_Restrictive_Check_Parameter.
var mostRestrictive = StatusCheck{Imprisoned: CheckMustBeFalse, Hospitalized: CheckMustBeFalse, Dead: CheckMustBeFalse, Enslaved: CheckMustBeFalse, Traveling: CheckMustBeFalse, EmptyGroup: CheckMustBeFalse}

// checkActionParameters implements
// mstd_character_actions_check.Ensure_Correct_Action_Parameters after its
// acting and target type checks: the location must be of an allowed type,
// acting and target must differ, groups must (not) be empty,
// characters and groups must be old and able enough, they must meet each
// status condition, acting and target must compare as asked, and unless
// SkipFind the actor must find its target in its own place. Callers check the
// object types, the executor's position and its time first. ok is false with
// the user or system error to return when a condition fails or cannot be read.
//
// The search draws from exec's RNG on its day; checks that skip it may pass
// a nil exec.
func checkActionParameters(ctx context.Context, db DB, gameID int64, acting, target objects.Object, ac ActionCheck, exec *orders.Executor) (orders.ActionResult, bool) {
	fail := func(msg string) (orders.ActionResult, bool) {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(acting.Type), ExecutorID: acting.ID, Message: msg}, false
	}
	broken := func(err error) (orders.ActionResult, bool) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}, false
	}
	sides := []struct {
		obj   objects.Object
		check StatusCheck
		role  string
	}{{acting, ac.Acting, "acting"}, {target, ac.Target, "target"}}
	// Check_GOB_OK's existence test, for the types read below.
	for _, side := range sides {
		table := map[objects.Type]string{objects.Character: "characters", objects.Group: "groups"}[side.obj.Type]
		if table == "" || side.obj.ID <= 0 {
			continue
		}
		var n int
		if err := db.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE game_id = ? AND id = ?`, table), gameID, side.obj.ID).Scan(&n); err != nil {
			return broken(err)
		}
		if n == 0 {
			return fail(side.role + " does not exist")
		}
	}
	if len(ac.LocationTypes) > 0 {
		msg, err := checkLocation(ctx, db, gameID, acting, ac.location, ac.LocationTypes)
		if err != nil {
			return broken(err)
		}
		if msg != "" {
			return fail(msg)
		}
	}
	if !ac.AllowSameTarget && acting.ID > 0 && acting == target {
		return fail("acting and target are the same")
	}
	for _, side := range sides {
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
	for _, limit := range []struct {
		value float64
		what  string
		of    func(context.Context, DB, int64, int64) (float64, error)
	}{{ac.MinAge, "old", standardAge}, {ac.MinAbleness, "able", CurrentAbleness}} {
		if limit.value <= 0 {
			continue
		}
		for _, side := range sides {
			enough, err := anyCharacterReaches(ctx, db, gameID, side.obj, limit.value, limit.of)
			if err != nil {
				return broken(err)
			}
			if !enough {
				return fail(fmt.Sprintf("%s is not %s enough", side.role, limit.what))
			}
		}
	}
	for _, side := range sides {
		msg, err := checkStatuses(ctx, db, gameID, side.obj, side.check)
		if err != nil {
			return broken(err)
		}
		if msg != "" {
			return fail(msg)
		}
	}
	msg, err := compareActingAndTarget(ctx, db, gameID, acting, target, ac)
	if err != nil {
		return broken(err)
	}
	if msg != "" {
		return fail(msg)
	}
	if !ac.SkipFind && acting.Type != objects.None && acting.ID > 0 && target.Type != objects.None && target.ID > 0 {
		found, err := checkSamePhysicalLocation(ctx, db, gameID, exec, acting, target)
		if err != nil {
			return broken(err)
		}
		if !found {
			return fail("the target was not found")
		}
	}
	return orders.ActionResult{}, true
}

// checkLocation implements Check_GOB_OK for the location of an action: it
// must exist and be of one of the allowed types. Like legacy, it names the
// place unless that is a character, group, soldier unit or building of
// another player, which it calls only by its type.
func checkLocation(ctx context.Context, db DB, gameID int64, acting, location objects.Object, allowed []objects.Type) (string, error) {
	if location.Type == objects.None {
		return "there is no location to carry out the order", nil // cl_TEXT_NO_GAME_OBJECT_IS_INVALID_AS_LOCATION
	}
	r, err := objects.LoadResolver(ctx, db, gameID)
	if err != nil {
		return "", err
	}
	exists, err := r.Exists(ctx, location)
	if err != nil || (exists && slices.Contains(allowed, location.Type)) {
		return "", err
	}
	name := "this " + r.TypeName(location.Type, text.English, false, false)
	if exists {
		hidden := false
		switch location.Type {
		case objects.SoldierUnit, objects.Character, objects.Group, objects.Building:
			own, err := r.PositionOf(ctx, acting)
			if err != nil {
				return "", err
			}
			theirs, err := r.PositionOf(ctx, location)
			if err != nil {
				return "", err
			}
			hidden = theirs != own
		}
		if !hidden {
			if name, err = r.NameOf(ctx, location, text.English, false); err != nil {
				return "", err
			}
		}
	}
	if location.Type == objects.Group {
		return "being a member of the group " + name + ", it was impossible to follow the order", nil // cl_TEXT_GROUP_IS_WRONG_GAME_OBJECT_TYPE_AS_LOCATION
	}
	return "the order cannot be carried out in " + name, nil // cl_TEXT_WRONG_GAME_OBJECT_TYPE_AS_LOCATION
}

// compareActingAndTarget implements Check_Game_Object_Types, Check_Position,
// Check_Owner and Check_Groups, in that order.
func compareActingAndTarget(ctx context.Context, db DB, gameID int64, acting, target objects.Object, ac ActionCheck) (string, error) {
	// Check_Groups compares characters and groups only.
	bothInGroups := isCharacterOrGroup(acting) && isCharacterOrGroup(target)
	for _, cmp := range []struct {
		c       Compare
		applies bool
		what    string
		same    func() (bool, error)
	}{
		{ac.Types, true, "of the same type", func() (bool, error) { return acting.Type == target.Type, nil }},
		{ac.Positions, true, "of the same player", func() (bool, error) { return samePosition(ctx, db, gameID, acting, target) }},
		{ac.Owners, true, "of the same owner", func() (bool, error) { return sameOwner(ctx, db, gameID, acting, target) }},
		{ac.Groups, bothInGroups, "in the same group", func() (bool, error) { return sameTopGroup(ctx, db, gameID, acting, target) }},
	} {
		if cmp.c == CompareIrrelevant || !cmp.applies {
			continue
		}
		same, err := cmp.same()
		if err != nil {
			return "", err
		}
		if cmp.c == CompareSame && !same {
			return "acting and target are not " + cmp.what, nil
		}
		if cmp.c == CompareDifferent && same {
			return "acting and target are " + cmp.what, nil
		}
	}
	return "", nil
}

func isCharacterOrGroup(obj objects.Object) bool {
	return obj.Type == objects.Character || obj.Type == objects.Group
}

// samePosition implements mstd_game_object.Belongs_to_Same_Game_Position: the
// same object, or two objects of one player position.
func samePosition(ctx context.Context, db DB, gameID int64, a, b objects.Object) (bool, error) {
	if a == b {
		return true, nil
	}
	r, err := objects.LoadResolver(ctx, db, gameID)
	if err != nil {
		return false, err
	}
	pa, err := r.PositionOf(ctx, a)
	if err != nil {
		return false, err
	}
	pb, err := r.PositionOf(ctx, b)
	return pa != 0 && pa == pb, err
}

// sameOwner implements mstd_game_object.Has_Same_Owner. Like Is_Same_GObject,
// it counts two ownerless objects as having the same owner.
//
// SIMPLIFIED: ownerOf follows Owner_Of for characters, groups and soldier
// units, the only types a wired action compares owners of.
func sameOwner(ctx context.Context, db DB, gameID int64, a, b objects.Object) (bool, error) {
	oa, err := ownerOf(ctx, db, gameID, a)
	if err != nil {
		return false, err
	}
	ob, err := ownerOf(ctx, db, gameID, b)
	return oa == ob, err
}

// ownerOf returns the ID of the character owning a character (its controlling
// character), a group (its leader) or a soldier unit, or 0.
func ownerOf(ctx context.Context, db DB, gameID int64, obj objects.Object) (int64, error) {
	query := map[objects.Type]string{
		objects.Character:   `SELECT COALESCE(controlling_character_id, 0) FROM characters WHERE game_id = ? AND id = ?`,
		objects.Group:       `SELECT COALESCE(leading_character_id, 0) FROM groups WHERE game_id = ? AND id = ?`,
		objects.SoldierUnit: `SELECT COALESCE(owning_character_id, 0) FROM soldier_units WHERE game_id = ? AND id = ?`,
	}[obj.Type]
	if query == "" {
		return 0, nil
	}
	var id int64
	err := db.QueryRowContext(ctx, query, gameID, obj.ID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// sameTopGroup implements mstd_character.Belongs_To_Same_Parent_Group: both
// objects are in the same outermost group.
//
// INTENT: legacy passes both ids to Parent_Group_Of as character ids, so a
// group acting in Kidnap, Capture or Arrest was looked up as the character
// with its id. The check compares the groups the actors are in, so a group
// starts from itself here.
func sameTopGroup(ctx context.Context, db DB, gameID int64, a, b objects.Object) (bool, error) {
	ga, err := topGroupOf(ctx, db, gameID, a)
	if err != nil {
		return false, err
	}
	gb, err := topGroupOf(ctx, db, gameID, b)
	return ga != 0 && ga == gb, err
}

// topGroupOf implements mstd_game_object.Parent_Group_Of: the outermost group
// around a character (where its soul is, when separated) or a group, or 0.
func topGroupOf(ctx context.Context, db DB, gameID int64, obj objects.Object) (int64, error) {
	var group int64
	switch obj.Type {
	case objects.Character:
		err := db.QueryRowContext(ctx, `
			SELECT CASE WHEN COALESCE(separated_soul, 0) <> 0 THEN COALESCE(soul_in_group_id, 0) ELSE COALESCE(group_id, 0) END
			FROM characters WHERE game_id = ? AND id = ?`, gameID, obj.ID).Scan(&group)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	case objects.Group:
		group = obj.ID
	}
	for seen := 0; group > 0 && seen < 100; seen++ {
		var parent int64
		err := db.QueryRowContext(ctx, `SELECT COALESCE(parent_group_id, 0) FROM groups WHERE game_id = ? AND id = ?`, gameID, group).Scan(&parent)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && parent <= 0) {
			return group, nil
		}
		if err != nil {
			return 0, err
		}
		group = parent
	}
	return group, nil
}

// anyCharacterReaches implements Have_Minimum_Age and Have_Minimum_Ableness:
// a character must reach the minimum itself, a group through at least one
// soul in it or a direct subgroup. Other objects always reach it.
func anyCharacterReaches(ctx context.Context, db DB, gameID int64, obj objects.Object, minimum float64, of func(context.Context, DB, int64, int64) (float64, error)) (bool, error) {
	var ids []int64
	switch obj.Type {
	case objects.Character:
		ids = []int64{obj.ID}
	case objects.Group:
		rows, err := db.QueryContext(ctx, `
			SELECT c.id FROM characters c JOIN groups g ON g.game_id = c.game_id AND g.id = c.soul_in_group_id
			WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?) ORDER BY c.id`, gameID, obj.ID, obj.ID)
		if err != nil {
			return false, err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return false, err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return false, err
		}
	default:
		return true, nil
	}
	for _, id := range ids {
		v, err := of(ctx, db, gameID, id)
		if err != nil {
			return false, err
		}
		if v >= minimum {
			return true, nil
		}
	}
	return false, nil
}

// standardAge implements mstd_character.Age_Of(id, True): the age scaled to a
// race that matures at gcn_STANDARD_MATURITY_AGE, 15.
func standardAge(ctx context.Context, db DB, gameID, charID int64) (float64, error) {
	var age, maturity float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(c.age, 0), COALESCE(r.maturity_age, 0)
		FROM characters c LEFT JOIN races r ON r.game_id = c.game_id AND r.id = c.race_id
		WHERE c.game_id = ? AND c.id = ?`, gameID, charID).Scan(&age, &maturity)
	if maturity == 0 {
		return age, err
	}
	return age * 15 / maturity, err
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
