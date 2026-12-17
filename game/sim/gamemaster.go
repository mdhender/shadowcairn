package sim

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"app/game/objects"
	"app/game/orders"
)

// GamemasterBillPerMinute mirrors legacy morg_gamemaster.cn_GAMEMASTER_BILL_PER_MINUTE.
const GamemasterBillPerMinute = 0.25

// Creation origin constants for gamemaster_tasks.creation_origin_id.
const (
	CreationOriginSystem = 1
	CreationOriginPlayer = 2
	CreationOriginGM     = 3
)

// GamemasterTask represents a row in gamemaster_tasks (legacy tdta_gamemaster_task).
type GamemasterTask struct {
	ID                    int64   `json:"id"`
	GameID                int64   `json:"game_id"`
	CreationOriginID      int     `json:"creation_origin_id"`
	IngameReportID        int64   `json:"ingame_report_id"`
	SpecialActionStatusID int     `json:"special_action_execution_status_id"`
	ModuleDay             int     `json:"module_day"`
	TimeStamp             string  `json:"time_stamp"`
	TaskText              string  `json:"task_text"`
	TaskCompleted         bool    `json:"task_completed"`
	MinutesSpent          float64 `json:"minutes_spent"`
}

// NewGamemasterTask inserts a new row into gamemaster_tasks (legacy
// morg_gamemaster.New_Gamemaster_Task) and returns its assigned task ID.
func NewGamemasterTask(ctx context.Context, db DB, gameID int64, moduleDay, creationOriginID int, taskText string, ingameReportID int64, now time.Time) (int64, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	var maxID int64
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(id), 0) FROM gamemaster_tasks WHERE game_id = ?`,
		gameID,
	).Scan(&maxID); err != nil {
		return 0, fmt.Errorf("next gamemaster task id: %w", err)
	}
	nextID := maxID + 1
	ts := now.UTC().Format("2006-01-02 15:04:05")
	if _, err := db.ExecContext(ctx,
		`INSERT INTO gamemaster_tasks (game_id, id, creation_origin_id, ingame_report_id, special_action_execution_status_id, module_day, time_stamp, task_text, task_completed, minutes_spent)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, 0)`,
		gameID, nextID, creationOriginID, ingameReportID, orders.StatusPending, moduleDay, ts, taskText,
	); err != nil {
		return 0, fmt.Errorf("insert gamemaster task: %w", err)
	}
	return nextID, nil
}

// CompleteGamemasterTask marks a GM task completed and records minutes spent
// and the resulting execution status.
func CompleteGamemasterTask(ctx context.Context, db DB, gameID, taskID int64, minutesSpent float64, execStatus int) error {
	if execStatus == 0 {
		execStatus = orders.StatusSuccessful
	}
	if minutesSpent < 0 {
		minutesSpent = 0
	}
	res, err := db.ExecContext(ctx,
		`UPDATE gamemaster_tasks
		 SET task_completed = 1, minutes_spent = ?, special_action_execution_status_id = ?
		 WHERE game_id = ? AND id = ?`,
		minutesSpent, execStatus, gameID, taskID,
	)
	if err != nil {
		return fmt.Errorf("complete gamemaster task: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("complete gamemaster task: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("gamemaster task #%d not found in game %d", taskID, gameID)
	}
	return nil
}

// SpecialActionCost returns the legacy billing cost for a completed GM special action.
func SpecialActionCost(minutesSpent float64) float64 {
	if minutesSpent <= 0 {
		return 0
	}
	return math.Round(math.Round(minutesSpent)*GamemasterBillPerMinute*100) / 100
}

// ActionSpecialAction mirrors legacy morg_gamemaster.Special_Action (SPAC).
// Runtime args: [0]=character, [1]=description, [2]=days (optional).
func ActionSpecialAction(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SPAC missing actor"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	objType, objID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, objType, objID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if objID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: objType, ExecutorID: objID, Message: "invalid SPAC actor"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Type(objType), ID: objID}, objects.Object{}, specialActionCheck, env.Executor); !ok {
		return res
	}
	desc := "Special action requested by player"
	if len(args) > idx+1 && !args[idx+1].IsNull() {
		if s := strings.TrimSpace(args[idx+1].String()); s != "" {
			desc = s
		}
	}

	var taskID int64
	var completed bool
	var statusID int
	var minutes float64
	err = db.QueryRowContext(ctx,
		`SELECT id, COALESCE(task_completed, 0), COALESCE(special_action_execution_status_id, 0), COALESCE(minutes_spent, 0)
		 FROM gamemaster_tasks
		 WHERE game_id = ? AND ingame_report_id = ?
		 ORDER BY id DESC LIMIT 1`,
		gameID, env.Order.ExecutionReportID,
	).Scan(&taskID, &completed, &statusID, &minutes)
	if err != nil {
		text := fmt.Sprintf("SPAC (char #%d, pos #%d, day %d): %s",
			objID, env.PositionID, env.Executor.Day, desc)
		if _, insErr := NewGamemasterTask(ctx, db, gameID, env.Executor.Day, CreationOriginPlayer, text, env.Order.ExecutionReportID, time.Now().UTC()); insErr != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, ExecutorType: objType, ExecutorID: objID, Message: insErr.Error()}
		}
		return orders.ActionResult{
			Status:       orders.StatusBegun,
			ExecutorType: objType,
			ExecutorID:   objID,
			Message:      "special action queued for gamemaster",
		}
	}

	if !completed {
		return orders.ActionResult{
			Status:       orders.StatusBegun,
			ExecutorType: objType,
			ExecutorID:   objID,
			Message:      "special action awaiting gamemaster resolution",
		}
	}

	if statusID == 0 {
		statusID = orders.StatusSuccessful
	}
	return orders.ActionResult{
		Status:       statusID,
		ExecutorType: objType,
		ExecutorID:   objID,
	}
}
