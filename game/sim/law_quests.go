package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"app/game/objects"
	"app/game/orders"
)

// WarrantInfo holds a character's warrant record in a region (mstd_warrant_and_justice).
type WarrantInfo struct {
	CharacterID   int64
	RegionID      int64
	MinorOffenses int
	MajorOffenses int
	Bounty        float64
}

// GetWarrant loads a character's warrant in regionID.
func GetWarrant(ctx context.Context, db DB, gameID, charID, regionID int64) (WarrantInfo, error) {
	var w WarrantInfo
	err := db.QueryRowContext(ctx, `
		SELECT character_id, region_id, COALESCE(minor_offenses, 0), COALESCE(major_offenses, 0), COALESCE(bounty, 0)
		FROM warrants
		WHERE game_id = ? AND character_id = ? AND region_id = ?
	`, gameID, charID, regionID).Scan(&w.CharacterID, &w.RegionID, &w.MinorOffenses, &w.MajorOffenses, &w.Bounty)
	return w, err
}

// IssueWarrant records or increments a warrant against charID in regionID.
func IssueWarrant(ctx context.Context, db DB, gameID, charID, regionID int64, minorDelta, majorDelta int, bountyDelta float64) error {
	if charID <= 0 || regionID <= 0 {
		return nil
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO warrants (game_id, character_id, region_id, minor_offenses, major_offenses, bounty)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(game_id, character_id, region_id) DO UPDATE SET
			minor_offenses = COALESCE(warrants.minor_offenses, 0) + excluded.minor_offenses,
			major_offenses = COALESCE(warrants.major_offenses, 0) + excluded.major_offenses,
			bounty = COALESCE(warrants.bounty, 0) + excluded.bounty
	`, gameID, charID, regionID, minorDelta, majorDelta, bountyDelta)
	return err
}

// RecordDeedCommitted records that charID completed deedID on moduleDay (mstd_deed).
func RecordDeedCommitted(ctx context.Context, db DB, gameID, deedID, charID int64, moduleDay int) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO standard_deeds (game_id, deed_id, character_id, date_committed, times_committed)
		VALUES (?, ?, ?, ?, 1)
		ON CONFLICT(game_id, deed_id, character_id) DO UPDATE SET
			date_committed = excluded.date_committed,
			times_committed = COALESCE(standard_deeds.times_committed, 0) + 1
	`, gameID, deedID, charID, moduleDay)
	return err
}

// ActionQueryQuest implements myr_QUery_QUest (QUQU) / msim_query_quest.
// Runtime args: [0]=querier (char), [1]=quest giver (char/building), [2]=optional topic.
func ActionQueryQuest(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "QUQU missing querier or quest giver"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	giverType, giverID := parseObjectArg(args[idx+1], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || giverID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid QUQU querier or giver"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "querier unavailable"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{Type: objects.Type(giverType), ID: giverID}, questCheck, env.Executor); !ok {
		return res
	}
	// Searching for the target took time.
	if c.TimeLeft, err = GetGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	var count int
	switch giverType {
	case int(objects.Building):
		err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM building_rewarding_deeds WHERE game_id = ? AND building_id = ?`, gameID, giverID).Scan(&count)
	default:
		err = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM character_rewarding_deeds WHERE game_id = ? AND character_id = ? AND COALESCE(momentarily_forgotten, 0) = 0`, gameID, giverID).Scan(&count)
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, 0.25)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s inquired about quests from #%d (%d quest(s) available).", c.NameEN, giverID, count),
		fmt.Sprintf("%s erkundigte sich bei Nr. %d nach Aufträgen (%d Auftrag/Aufträge verfügbar).", c.NameDE, giverID, count),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}

// ActionClaimReward implements myr_CLaim_ReWard (CLRW) / msim_quest.
// Runtime args: [0]=claimant (char), [1]=rewarder (char/building), [2]=optional deed/prisoner.
func ActionClaimReward(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "CLRW missing claimant or rewarder"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	rewarderType, rewarderID := parseObjectArg(args[idx+1], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || rewarderID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid CLRW claimant or rewarder"}
	}
	c, err := LoadCharacterState(ctx, db, gameID, charID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || c.CurrentHealth <= 0 || c.TimeLeft <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "claimant unavailable"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{Type: objects.Type(rewarderType), ID: rewarderID}, questCheck, env.Executor); !ok {
		return res
	}
	// Searching for the target took time.
	if c.TimeLeft, err = GetGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	// Find a rewarding deed offered by rewarder.
	var deedID int64
	if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Int64() > 0 {
		deedID = args[idx+2].Int64()
	} else if rewarderType == int(objects.Building) {
		err = db.QueryRowContext(ctx, `SELECT deed_id FROM building_rewarding_deeds WHERE game_id = ? AND building_id = ? ORDER BY deed_id LIMIT 1`, gameID, rewarderID).Scan(&deedID)
	} else {
		err = db.QueryRowContext(ctx, `SELECT deed_id FROM character_rewarding_deeds WHERE game_id = ? AND character_id = ? ORDER BY deed_id LIMIT 1`, gameID, rewarderID).Scan(&deedID)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), charID, math.Min(c.TimeLeft, 0.25)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if deedID <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "no rewardable deed found"}
	}

	// Grant any item rewards from deed_rewards.
	rows, err := db.QueryContext(ctx, `
		SELECT item_id, COALESCE(amount, 0) + COALESCE(fraction, 0)
		FROM deed_rewards WHERE game_id = ? AND deed_id = ?
	`, gameID, deedID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	defer rows.Close()
	type rew struct {
		itemID int64
		qty    float64
	}
	var list []rew
	for rows.Next() {
		var r rew
		if err := rows.Scan(&r.itemID, &r.qty); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if r.qty > 0 {
			list = append(list, r)
		}
	}
	if err := rows.Err(); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	rewardsGranted := 0
	for _, r := range list {
		if err := AddItemToCharacter(ctx, db, gameID, charID, r.itemID, r.qty); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		rewardsGranted++
	}

	// Apply prestige & divine grace from deeds table.
	var prestige int64
	var grace float64
	err = db.QueryRowContext(ctx, `SELECT COALESCE(prestige_gained, 0), COALESCE(divine_grace_gained, 0) FROM deeds WHERE game_id = ? AND id = ?`, gameID, deedID).Scan(&prestige, &grace)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if prestige != 0 || grace != 0 {
		if _, err := db.ExecContext(ctx, `
			UPDATE characters SET prestige = COALESCE(prestige, 0) + ?, divine_grace = COALESCE(divine_grace, 0) + ?
			WHERE game_id = ? AND id = ?
		`, prestige, grace, gameID, charID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}
	if err := RecordDeedCommitted(ctx, db, gameID, deedID, charID, env.Executor.Day); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}

	if err := insertCharacterEventReport(ctx, db, gameID, charID, env.Executor.Day,
		fmt.Sprintf("%s claimed reward for deed #%d (%d item reward(s)).", c.NameEN, deedID, rewardsGranted),
		fmt.Sprintf("%s erhielt die Belohnung für Tat Nr. %d (%d Gegenstandsbelohnung(en)).", c.NameDE, deedID, rewardsGranted),
	); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: charID}
}
