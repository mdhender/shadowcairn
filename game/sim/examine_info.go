package sim

import (
	"context"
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
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "examiner unavailable"}
	}

	m, x, y, habID, _, err := characterEffectiveLocation(ctx, db, c)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if len(args) > idx+1 && !args[idx+1].IsNull() {
		_, argHab := parseObjectArg(args[idx+1], int(objects.Habitation))
		if argHab > 0 {
			habID = argHab
		}
	}
	if habID <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "no habitation to examine"}
	}
	hab, err := LoadHabitation(ctx, db, gameID, habID)
	if err != nil || (hab.MapID > 0 && m > 0 && (hab.MapID != m || hab.X != x || hab.Y != y)) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "habitation not in current area"}
	}

	var bldCount int
	_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM buildings WHERE game_id = ? AND habitation_id = ?`, gameID, hab.ID).Scan(&bldCount)
	_ = ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, examineTimeCost))

	_ = insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s examined %s (%d inhabitants, %d building(s)).", c.NameEN, hab.Name, hab.Inhabitants, bldCount),
		fmt.Sprintf("%s untersuchte %s (%d Einwohner, %d Gebäude).", c.NameDE, hab.Name, hab.Inhabitants, bldCount),
	)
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
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "examiner unavailable"}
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
	if err != nil {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building not found"}
	}
	if bld.HabitationID > 0 && curHab > 0 && bld.HabitationID != curHab {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building in another habitation"}
	}
	if bld.HabitationID == 0 && bld.MapID > 0 && m > 0 && (bld.MapID != m || bld.X != x || bld.Y != y) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building in another area"}
	}

	_ = ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, examineTimeCost))
	_ = insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s examined %s (entry fee: %.1f).", c.NameEN, bld.NameEN, bld.EntryFee),
		fmt.Sprintf("%s untersuchte %s (Eintritt: %.1f).", c.NameDE, bld.NameDE, bld.EntryFee),
	)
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
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "examiner unavailable"}
	}

	var nameEN, nameDE string
	var weight, price float64
	var magical int
	err = db.QueryRowContext(ctx, `
		SELECT COALESCE(item_name, ''), COALESCE(item_name_german, item_name, ''),
		       COALESCE(weight, 0), COALESCE(price, 0), COALESCE(magical, 0)
		FROM items WHERE game_id = ? AND id = ?
	`, gameID, itemID).Scan(&nameEN, &nameDE, &weight, &price, &magical)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "item not found"}
	}

	_ = ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, examineTimeCost))
	magicEN, magicDE := "mundane", "profan"
	if magical != 0 {
		magicEN, magicDE = "magical", "magisch"
	}
	_ = insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s examined %s (weight %.1f, value %.1f, %s).", c.NameEN, nameEN, weight, price, magicEN),
		fmt.Sprintf("%s untersuchte %s (Gewicht %.1f, Wert %.1f, %s).", c.NameDE, nameDE, weight, price, magicDE),
	)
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
		if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "visitor unavailable"}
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
			if a, aErr := LoadArea(ctx, db, gameID, m, x, y); aErr == nil {
				regionID = a.RegionID
			}
		}

		rumorsLearned := 0
		if regionID > 0 {
			rows, qErr := db.QueryContext(ctx, `
				SELECT rumor_id FROM region_x_rumors
				WHERE game_id = ? AND region_id = ?
				  AND rumor_id NOT IN (SELECT rumor_id FROM character_x_rumors WHERE game_id = ? AND character_id = ?)
				ORDER BY rumor_id LIMIT 3
			`, gameID, regionID, gameID, charID)
			if qErr == nil {
				var candIDs []int64
				for rows.Next() {
					var rid int64
					if rows.Scan(&rid) == nil {
						candIDs = append(candIDs, rid)
					}
				}
				rows.Close()
				prob := UnopposedSkillTestProb(c.Charisma+days*2.0, 2.5)
				for _, rid := range candIDs {
					if rng.Rnd64() <= prob {
						_, _ = db.ExecContext(ctx, `
							INSERT OR IGNORE INTO character_x_rumors (game_id, character_id, rumor_id)
							VALUES (?, ?, ?)
						`, gameID, charID, rid)
						rumorsLearned++
					}
				}
			}
		}

		_ = ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days)
		_ = insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
			fmt.Sprintf("%s visited local taverns for %.2f day(s) and picked up %d new rumor(s).", c.NameEN, days, rumorsLearned),
			fmt.Sprintf("%s besuchte %.2f Tag(e) lokale Tavernen und hörte %d neue Gerüchte.", c.NameDE, days, rumorsLearned),
		)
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
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "visitor unavailable"}
	}
	bld, err := LoadBuilding(ctx, db, gameID, bldID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "building not found"}
	}
	days := 0.5
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
		days = args[idx+2].Float64()
	}
	if days > c.TimeLeft {
		days = c.TimeLeft
	}

	// Learn any stories linked to this building.
	rows, qErr := db.QueryContext(ctx, `SELECT story_id FROM building_x_stories WHERE game_id = ? AND building_id = ? ORDER BY story_id`, gameID, bldID)
	storiesLearned := 0
	if qErr == nil {
		var sids []int64
		for rows.Next() {
			var sid int64
			if rows.Scan(&sid) == nil {
				sids = append(sids, sid)
			}
		}
		rows.Close()
		for _, sid := range sids {
			res, _ := db.ExecContext(ctx, `INSERT OR IGNORE INTO character_x_stories (game_id, character_id, story_id) VALUES (?, ?, ?)`, gameID, charID, sid)
			if n, _ := res.RowsAffected(); n > 0 {
				storiesLearned++
			}
		}
	}

	_ = ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days)
	_ = insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s visited %s for %.2f day(s) (learned %d story/stories).", c.NameEN, bld.NameEN, days, storiesLearned),
		fmt.Sprintf("%s besuchte %s für %.2f Tag(e) (%d Geschichte(n) erfahren).", c.NameDE, bld.NameDE, days, storiesLearned),
	)
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionChat implements myr_CHAT (CHAT).
func ActionChat(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "CHAT missing speaker or target"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	_, targetID := parseObjectArg(args[idx+1], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || targetID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid speaker or target"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "speaker unavailable"}
	}
	target, err := LoadCharacterState(ctx, db, gameID, targetID)
	if err != nil || target.CurrentHealth <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "target unavailable"}
	}

	days := 0.25
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
		days = args[idx+2].Float64()
	}
	if days > c.TimeLeft {
		days = c.TimeLeft
	}

	_ = ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, days)
	_ = insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s spoke with %s for %.2f day(s).", c.NameEN, target.NameEN, days),
		fmt.Sprintf("%s unterhielt sich %.2f Tag(e) mit %s.", c.NameDE, days, target.NameDE),
	)
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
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
	if err != nil || speaker.CurrentHealth <= 0 || speaker.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: speakerID, Message: "speaker unavailable"}
	}
	listener, err := LoadCharacterState(ctx, db, gameID, listenerID)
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
	res1, _ := db.ExecContext(ctx, `
		INSERT OR IGNORE INTO character_x_rumors (game_id, character_id, rumor_id)
		SELECT game_id, ?, rumor_id FROM character_x_rumors WHERE game_id = ? AND character_id = ?
	`, listenerID, gameID, speakerID)
	res2, _ := db.ExecContext(ctx, `
		INSERT OR IGNORE INTO character_x_stories (game_id, character_id, story_id)
		SELECT game_id, ?, story_id FROM character_x_stories WHERE game_id = ? AND character_id = ?
	`, listenerID, gameID, speakerID)
	n1, _ := res1.RowsAffected()
	n2, _ := res2.RowsAffected()

	_ = ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), speakerID, days)
	parts := []string{fmt.Sprintf("%d rumor(s)", n1), fmt.Sprintf("%d story/stories", n2)}
	_ = insertCharacterEventReport(ctx, db, gameID, speakerID, env.Executor.Day,
		fmt.Sprintf("%s shared knowledge with %s (%s).", speaker.NameEN, listener.NameEN, strings.Join(parts, ", ")),
		fmt.Sprintf("%s teilte Wissen mit %s (%d Gerüchte, %d Geschichten).", speaker.NameDE, listener.NameDE, n1, n2),
	)
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: speakerID}
}
