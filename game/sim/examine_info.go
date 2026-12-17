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
	"app/game/random"
)

const (
	examineTimeCost = 0.25
)

// ActionExamineHabitation implements myr_EXAmine_Habitation (EXAH).
func ActionExamineHabitation(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXAH missing examiner"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid examiner"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "examiner unavailable"}
	}
	examiner := objects.Object{Type: objects.Character, ID: charID}
	var location objects.Object
	if len(args) > idx+1 && !args[idx+1].IsNull() {
		if _, argHab := parseObjectArg(args[idx+1], int(objects.Habitation)); argHab > 0 {
			location = objects.New(objects.Habitation, argHab)
		}
	}
	if location.IsZero() {
		if location, err = locationOfUntil(ctx, db, gameID, examiner, objects.Habitation); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, examiner, objects.Object{}, examineHabitationCheck.at(location), env.Executor); !ok {
		return res
	}
	habID := location.ID

	m, x, y, _, _, err := characterEffectiveLocation(ctx, db, c)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	hab, err := LoadHabitation(ctx, db, gameID, habID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || (hab.MapID > 0 && m > 0 && (hab.MapID != m || hab.X != x || hab.Y != y)) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "habitation not in current area"}
	}

	var bldCount int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM buildings WHERE game_id = ? AND habitation_id = ?`, gameID, hab.ID).Scan(&bldCount); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, examineTimeCost)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s examined %s (%d inhabitants, %d building(s)).", c.NameEN, hab.Name, hab.Inhabitants, bldCount),
		fmt.Sprintf("%s untersuchte %s (%d Einwohner, %d Gebäude).", c.NameDE, hab.Name, hab.Inhabitants, bldCount),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionExamineBuilding implements myr_EXAmine_Building (EXAB).
func ActionExamineBuilding(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXAB missing examiner"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid examiner"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "examiner unavailable"}
	}
	examiner := objects.Object{Type: objects.Character, ID: charID}
	location, err := physicalLocationOf(ctx, db, gameID, examiner, false)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, examiner, objects.Object{}, examineBuildingCheck.at(location), env.Executor); !ok {
		return res
	}

	m, x, y, curHab, bldID, err := characterEffectiveLocation(ctx, db, c)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if len(args) > idx+1 && !args[idx+1].IsNull() {
		_, argBld := parseObjectArg(args[idx+1], int(objects.Building))
		if argBld > 0 {
			bldID = argBld
		}
	}
	if bldID <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "no building to examine"}
	}
	bld, err := LoadBuilding(ctx, db, gameID, bldID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if bld.HabitationID > 0 && curHab > 0 && bld.HabitationID != curHab {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building in another habitation"}
	}
	if bld.HabitationID == 0 && bld.MapID > 0 && m > 0 && (bld.MapID != m || bld.X != x || bld.Y != y) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building in another area"}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, examineTimeCost)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s examined %s (entry fee: %.1f).", c.NameEN, bld.NameEN, bld.EntryFee),
		fmt.Sprintf("%s untersuchte %s (Eintritt: %.1f).", c.NameDE, bld.NameDE, bld.EntryFee),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionExamineItem implements myr_EXAmine_Item (EXAI).
func ActionExamineItem(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXAI missing examiner or item"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	_, itemID := parseObjectArg(args[idx+1], int(objects.Item))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || itemID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid examiner or item"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "examiner unavailable"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{Type: objects.Item, ID: itemID}, examineItemCheck, env.Executor); !ok {
		return res
	}

	var nameEN, nameDE string
	var weight, price float64
	var magical int
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(item_name, ''), COALESCE(item_name_german, item_name, ''),
		       COALESCE(weight, 0), COALESCE(price, 0), COALESCE(magical, 0)
		FROM items WHERE game_id = ? AND id = ?
	`, gameID, itemID).Scan(&nameEN, &nameDE, &weight, &price, &magical)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "item not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, examineTimeCost)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	magicEN, magicDE := "mundane", "profan"
	if magical != 0 {
		magicEN, magicDE = "magical", "magisch"
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s examined %s (weight %.1f, value %.1f, %s).", c.NameEN, nameEN, weight, price, magicEN),
		fmt.Sprintf("%s untersuchte %s (Gewicht %.1f, Wert %.1f, %s).", c.NameDE, nameDE, weight, price, magicDE),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// makeVisitTavernsAction implements myr_Visit_TAVerns (VTAV).
func makeVisitTavernsAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "VTAV missing visitor"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, charID := parseObjectArg(args[idx], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if charID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid visitor"}
		}
		c, err := LoadCharacterState(ctx, db, gameID, charID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "visitor unavailable"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{}, tavernsCheck, env.Executor); !ok {
			return res
		}
		days := 0.5
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > c.TimeLeft {
			days = c.TimeLeft
		}

		// Look for regional rumors in the character's current area.
		m, x, y, _, _, err := characterEffectiveLocation(ctx, db, c)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		var regionID int64
		if m > 0 {
			a, err := LoadArea(ctx, db, gameID, m, x, y)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			regionID = a.RegionID
		}

		rumorsLearned := 0
		if regionID > 0 {
			candIDs, err := queryIDs(ctx, db, `
				SELECT rumor_id FROM region_x_rumors
				WHERE game_id = ? AND region_id = ?
				  AND rumor_id NOT IN (SELECT rumor_id FROM character_x_rumors WHERE game_id = ? AND character_id = ?)
				ORDER BY rumor_id LIMIT 3
			`, gameID, regionID, gameID, charID)
			if err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			prob := UnopposedSkillTestProb(c.Charisma+days*2.0, 2.5)
			for _, rid := range candIDs {
				if rng.Rnd64() <= prob {
					if _, err := db.ExecContext(ctx, `
						INSERT OR IGNORE INTO character_x_rumors (game_id, character_id, rumor_id)
						VALUES (?, ?, ?)
					`, gameID, charID, rid); err != nil {
						return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
					}
					rumorsLearned++
				}
			}
		}

		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
			fmt.Sprintf("%s visited local taverns for %.2f day(s) and picked up %d new rumor(s).", c.NameEN, days, rumorsLearned),
			fmt.Sprintf("%s besuchte %.2f Tag(e) lokale Tavernen und hörte %d neue Gerüchte.", c.NameDE, days, rumorsLearned),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
	}
}

// ActionVisitBuilding implements myr_Visit_BUIlding (VBUI).
func ActionVisitBuilding(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "VBUI missing visitor or building"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	_, bldID := parseObjectArg(args[idx+1], int(objects.Building))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || bldID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid visitor or building"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "visitor unavailable"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{Type: objects.Building, ID: bldID}, visitBuildingCheck, env.Executor); !ok {
		return res
	}
	// Searching for the target took time.
	if c.TimeLeft, err = GetGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	bld, err := LoadBuilding(ctx, db, gameID, bldID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	days := 0.5
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
		days = args[idx+2].Float64()
	}
	if days > c.TimeLeft {
		days = c.TimeLeft
	}

	// Learn any stories linked to this building.
	sids, err := queryIDs(ctx, db, `SELECT story_id FROM building_x_stories WHERE game_id = ? AND building_id = ? ORDER BY story_id`, gameID, bldID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	var storiesLearned int64
	for _, sid := range sids {
		res, err := db.ExecContext(ctx, `INSERT OR IGNORE INTO character_x_stories (game_id, character_id, story_id) VALUES (?, ?, ?)`, gameID, charID, sid)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		n, err := res.RowsAffected()
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		storiesLearned += n
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s visited %s for %.2f day(s) (learned %d story/stories).", c.NameEN, bld.NameEN, days, storiesLearned),
		fmt.Sprintf("%s besuchte %s für %.2f Tag(e) (%d Geschichte(n) erfahren).", c.NameDE, bld.NameDE, days, storiesLearned),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionChat implements myr_CHAT (CHAT). Without a target, or with one that
// names no character, the speaker chats with a random local, as legacy Chat
// did for target 0.
func ActionChat(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "CHAT missing speaker"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	var targetID int64
	if len(args) > idx+1 {
		_, targetID = parseObjectArg(args[idx+1], int(objects.Character))
	}
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid speaker"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "speaker unavailable"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{Type: objects.Character, ID: targetID}, chatCheck, env.Executor); !ok {
		return res
	}
	// Searching for the target took time.
	if c.TimeLeft, err = GetGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	partnerEN, partnerDE := "a local", "einem Einheimischen"
	if targetID > 0 {
		target, err := LoadCharacterState(ctx, db, gameID, targetID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || target.CurrentHealth <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "target unavailable"}
		}
		partnerEN, partnerDE = target.NameEN, target.NameDE
	} else {
		settled, err := inSettlement(ctx, db, gameID, c)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if !settled {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "no one found to talk to"}
		}
	}

	days := 0.25
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
		days = args[idx+2].Float64()
	}
	if days > c.TimeLeft {
		days = c.TimeLeft
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s spoke with %s for %.2f day(s).", c.NameEN, partnerEN, days),
		fmt.Sprintf("%s unterhielt sich %.2f Tag(e) mit %s.", c.NameDE, days, partnerDE),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// inSettlement reports whether a character is in a habitation or on an
// estate, where legacy Chat found a random local to talk to. It follows legacy
// Location_Of_Until(character, estate, dungeon, habitation, area): each object
// is located by the first of its location columns that is set, in Location_Of's
// order, until an estate, habitation, dungeon or area is reached.
func inSettlement(ctx context.Context, db DB, gameID int64, c CharacterState) (bool, error) {
	queries := map[objects.Type]string{
		objects.Character: `SELECT COALESCE(body_map_id, 0), COALESCE(habitation_id, 0), COALESCE(building_id, 0),
		                           COALESCE(dungeon_id, 0), COALESCE(group_id, 0)
		                    FROM characters WHERE game_id = ? AND id = ?`,
		objects.Group: `SELECT COALESCE(parent_group_id, 0), COALESCE(map_id, 0), COALESCE(habitation_id, 0),
		                       COALESCE(building_id, 0), COALESCE(dungeon_id, 0)
		                FROM groups WHERE game_id = ? AND id = ?`,
		objects.Building: `SELECT COALESCE(map_id, 0), COALESCE(habitation_id, 0), COALESCE(estate_id, 0)
		                   FROM buildings WHERE game_id = ? AND id = ?`,
	}
	// The types each query's columns lead to, in the order Location_Of checks them.
	next := map[objects.Type][]objects.Type{
		objects.Character: {objects.Area, objects.Habitation, objects.Building, objects.Dungeon, objects.Group},
		objects.Group:     {objects.Group, objects.Area, objects.Habitation, objects.Building, objects.Dungeon},
		objects.Building:  {objects.Area, objects.Habitation, objects.Estate},
	}

	t, id := objects.Character, c.ID
	for range 16 { // groups can nest; the bound stops a cycle in bad data
		switch t {
		case objects.Habitation, objects.Estate:
			return true, nil
		case objects.Character, objects.Group, objects.Building:
		default:
			return false, nil
		}
		cols := make([]int64, len(next[t]))
		dest := make([]any, len(cols))
		for i := range cols {
			dest[i] = &cols[i]
		}
		err := db.QueryRowContext(ctx, queries[t], gameID, id).Scan(dest...)
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		if err != nil {
			return false, fmt.Errorf("locate game object type %d #%d: %w", t, id, err)
		}
		from := t
		t, id = objects.None, 0
		for i, v := range cols {
			if v > 0 {
				t, id = next[from][i], v
				break
			}
		}
	}
	return false, nil
}

// ActionRevealKnowledge implements myr_ReVeal_KNowledge (RVKN).
func ActionRevealKnowledge(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "RVKN missing speaker or listener"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, speakerID := parseObjectArg(args[idx], int(objects.Character))
	_, listenerID := parseObjectArg(args[idx+1], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), speakerID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if speakerID <= 0 || listenerID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: speakerID, Message: "invalid speaker or listener"}
	}
	speaker, err := LoadCharacterState(ctx, db, gameID, speakerID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || speaker.CurrentHealth <= 0 || speaker.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: speakerID, Message: "speaker unavailable"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: speakerID}, objects.Object{Type: objects.Character, ID: listenerID}, revealKnowledgeCheck, env.Executor); !ok {
		return res
	}
	// Searching for the target took time.
	if speaker.TimeLeft, err = GetGOBTimeLeft(ctx, db, gameID, int(objects.Character), speakerID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	listener, err := LoadCharacterState(ctx, db, gameID, listenerID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || listener.CurrentHealth <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: speakerID, Message: "listener unavailable"}
	}

	days := 0.25
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
		days = args[idx+2].Float64()
	}
	if days > speaker.TimeLeft {
		days = speaker.TimeLeft
	}

	// Copy speaker's known rumors and stories to listener.
	var copied [2]int64
	for i, query := range []string{`
		INSERT OR IGNORE INTO character_x_rumors (game_id, character_id, rumor_id)
		SELECT game_id, ?, rumor_id FROM character_x_rumors WHERE game_id = ? AND character_id = ?
	`, `
		INSERT OR IGNORE INTO character_x_stories (game_id, character_id, story_id)
		SELECT game_id, ?, story_id FROM character_x_stories WHERE game_id = ? AND character_id = ?
	`} {
		res, err := db.ExecContext(ctx, query, listenerID, gameID, speakerID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if copied[i], err = res.RowsAffected(); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}
	n1, n2 := copied[0], copied[1]

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), speakerID, days); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	parts := []string{fmt.Sprintf("%d rumor(s)", n1), fmt.Sprintf("%d story/stories", n2)}
	if err := insertCharacterEventReport(ctx, db, gameID, speakerID, env.Executor.Day,
		fmt.Sprintf("%s shared knowledge with %s (%s).", speaker.NameEN, listener.NameEN, strings.Join(parts, ", ")),
		fmt.Sprintf("%s teilte Wissen mit %s (%d Gerüchte, %d Geschichten).", speaker.NameDE, listener.NameDE, n1, n2),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: speakerID}
}
