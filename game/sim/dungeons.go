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

// DungeonInfo holds core dungeon fields (msim_dungeon_adventure).
type DungeonInfo struct {
	ID           int64
	NameEN       string
	NameDE       string
	HabitationID int64
	BuildingID   int64
	MapID        int64
	X            int64
	Y            int64
	Hiddeness    float64
}

// LoadDungeon loads a dungeon by ID.
func LoadDungeon(ctx context.Context, db DB, gameID, dungeonID int64) (DungeonInfo, error) {
	var d DungeonInfo
	err := db.QueryRowContext(ctx, `
		SELECT id, COALESCE(dungeon_name, ''), COALESCE(dungeon_name_german, dungeon_name, ''),
		       COALESCE(habitation_id, 0), COALESCE(building_id, 0),
		       COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0),
		       COALESCE(hiddeness, 0)
		FROM dungeons
		WHERE game_id = ? AND id = ?
	`, gameID, dungeonID).Scan(&d.ID, &d.NameEN, &d.NameDE, &d.HabitationID, &d.BuildingID, &d.MapID, &d.X, &d.Y, &d.Hiddeness)
	return d, err
}

type dungeonLoot struct {
	itemID    int64
	amount    int64
	hiddeness float64
}

func dungeonLevelLoot(ctx context.Context, db DB, gameID, dungeonID, levelID int64) ([]dungeonLoot, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT item_id, COALESCE(amount, 0), COALESCE(hiddeness, 0)
		FROM dungeon_level_x_items
		WHERE game_id = ? AND dungeon_id = ? AND dungeon_level_id = ? AND COALESCE(amount, 0) > 0
		ORDER BY item_id LIMIT 5
	`, gameID, dungeonID, levelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []dungeonLoot
	for rows.Next() {
		var it dungeonLoot
		if err := rows.Scan(&it.itemID, &it.amount, &it.hiddeness); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// makeExploreDungeonAction implements myr_EXplore_DUngeon (EXDU) / msim_dungeon_adventure.
// Runtime args: [0]=explorer (char/group), [1]=dungeon, [2]=days (optional).
func makeExploreDungeonAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "EXDU missing explorer or dungeon"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		objType, objID := parseObjectArg(args[idx], int(objects.Character))
		_, dungeonID := parseObjectArg(args[idx+1], int(objects.Dungeon))
		if objID <= 0 || dungeonID <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "EXDU invalid explorer or dungeon"}
		}
		ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "explorer does not belong to position"}
		}
		avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if avail <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{Type: objects.Dungeon, ID: dungeonID}, exploreDungeonCheck, StatusCheck{}); !ok {
			return res
		}

		dng, err := LoadDungeon(ctx, db, gameID, dungeonID)
		if errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "dungeon not found"}
		}
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		days := 1.0
		if len(args) > idx+2 && !args[idx+2].IsNull() && args[idx+2].Float64() > 0 {
			days = args[idx+2].Float64()
		}
		if days > avail {
			days = avail
		}

		// Determine first available dungeon level.
		var levelID int64 = 1
		if err := db.QueryRowContext(ctx, `
			SELECT COALESCE(MIN(dungeon_level_id), 1) FROM dungeon_levels WHERE game_id = ? AND dungeon_id = ?
		`, gameID, dungeonID).Scan(&levelID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		var charID, groupID int64
		var reportCharID int64
		var nameEN, nameDE string
		perception := 3.0
		advSkill := 0.0
		switch objType {
		case int(objects.Character):
			charID = objID
			reportCharID = objID
			c, err := LoadCharacterState(ctx, db, gameID, objID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err != nil {
				return orders.ActionResult{Status: orders.StatusUserError, Message: "explorer unavailable"}
			}
			perception = c.Perception
			if advSkill, err = EffectiveSkillLevel(ctx, db, gameID, c.ID, SkillAdventuring); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			nameEN, nameDE = c.NameEN, c.NameDE
			if _, err := db.ExecContext(ctx, `
				UPDATE characters
				SET dungeon_id = ?, dungeon_level_id = ?, soul_in_dungeon_id = ?, soul_in_dungeon_level_id = ?,
				    current_freshness = MAX(0, COALESCE(current_freshness, 1) - ?)
				WHERE game_id = ? AND id = ?
			`, dungeonID, levelID, dungeonID, levelID, days*0.2, gameID, objID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		case int(objects.Group):
			groupID = objID
			if _, err := db.ExecContext(ctx, `UPDATE groups SET dungeon_id = ?, dungeon_level_id = ? WHERE game_id = ? AND id = ?`, dungeonID, levelID, gameID, objID); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if _, err := db.ExecContext(ctx, `
				UPDATE characters
				SET dungeon_id = ?, dungeon_level_id = ?, soul_in_dungeon_id = ?, soul_in_dungeon_level_id = ?,
				    current_freshness = MAX(0, COALESCE(current_freshness, 1) - ?)
				WHERE game_id = ? AND group_id = ? AND COALESCE(current_health, 0) > 0
			`, dungeonID, levelID, dungeonID, levelID, days*0.2, gameID, objID); err != nil {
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
				nameEN, nameDE = c.NameEN, c.NameDE
			}
		default:
			return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported EXDU explorer"}
		}

		// Record active dungeon adventure.
		if _, err := db.ExecContext(ctx, `
			INSERT INTO dungeon_adventures (game_id, dungeon_id, character_id, group_id, module_date_begin, time_limit, node_occupied)
			VALUES (?, ?, ?, ?, ?, ?, 1)
			ON CONFLICT(game_id, dungeon_id, character_id, group_id) DO UPDATE SET
				node_occupied = COALESCE(dungeon_adventures.node_occupied, 0) + 1
		`, gameID, dungeonID, charID, groupID, env.Executor.Day, int(math.Ceil(days))); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		// Check for loot items on this dungeon level.
		items, err := dungeonLevelLoot(ctx, db, gameID, dungeonID, levelID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		lootFound := 0
		for _, it := range items {
			prob := UnopposedSkillTestProb(perception+advSkill*0.5+days, 1.5+it.hiddeness)
			if rng.Rnd64() <= prob {
				take := min64(it.amount, 5)
				if _, err := db.ExecContext(ctx, `
					UPDATE dungeon_level_x_items SET amount = amount - ?
					WHERE game_id = ? AND dungeon_id = ? AND dungeon_level_id = ? AND item_id = ?
				`, take, gameID, dungeonID, levelID, it.itemID); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				if err := AddItemToGOB(ctx, db, gameID, objType, objID, it.itemID, float64(take)); err != nil {
					return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
				}
				lootFound++
			}
		}

		if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, days); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if reportCharID > 0 {
			if _, err := GainSkillExperience(ctx, db, gameID, reportCharID, SkillAdventuring, days*3.0); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, reportCharID, env.Executor.Day,
				fmt.Sprintf("%s explored %s (level %d) for %.2f day(s) and found %d treasure stack(s).", nameEN, dng.NameEN, levelID, days, lootFound),
				fmt.Sprintf("%s erkundete %s (Ebene %d) für %.2f Tag(e) und fand %d Schatzfund(e).", nameDE, dng.NameDE, levelID, days, lootFound),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		}

		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
	}
}

// ActionExitDungeon implements myr_EXIt_Dungeon (EXID) / msim_dungeon_adventure.
func ActionExitDungeon(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "EXID missing explorer"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if objID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "invalid EXID explorer"}
	}
	avail, err := GetGOBTimeLeft(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if avail <= 0 {
		return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: objType, ExecutorID: objID, Message: "not enough time left"}
	}

	var stmts []string
	switch objType {
	case int(objects.Character):
		stmts = []string{
			`UPDATE characters SET dungeon_id = 0, dungeon_level_id = 0, soul_in_dungeon_id = 0, soul_in_dungeon_level_id = 0
			WHERE game_id = ? AND id = ?`,
			`DELETE FROM dungeon_adventures WHERE game_id = ? AND character_id = ?`,
		}
	case int(objects.Group):
		stmts = []string{
			`UPDATE groups SET dungeon_id = 0, dungeon_level_id = 0 WHERE game_id = ? AND id = ?`,
			`UPDATE characters SET dungeon_id = 0, dungeon_level_id = 0, soul_in_dungeon_id = 0, soul_in_dungeon_level_id = 0
			WHERE game_id = ? AND group_id = ?`,
			`DELETE FROM dungeon_adventures WHERE game_id = ? AND group_id = ?`,
		}
	default:
		return orders.ActionResult{Status: orders.StatusUserError, Message: "unsupported EXID explorer"}
	}
	for _, stmt := range stmts {
		if _, err := db.ExecContext(ctx, stmt, gameID, objID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}

	if err := ReduceGOBTimeLeft(ctx, db, gameID, objType, objID, math.Min(avail, 0.25)); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: objType, ExecutorID: objID}
}
