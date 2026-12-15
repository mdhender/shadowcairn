package gm

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/game/sim"
	"app/models"
)

type gameView struct {
	ID                 int64   `json:"id"`
	ScenarioID         int64   `json:"scenario_id"`
	CurrentModuleDate  int64   `json:"current_module_date"`
	SimulationStatusID int64   `json:"simulation_status_id"`
	AcceptNewPositions bool    `json:"accept_new_positions"`
	SetupPoints        float64 `json:"setup_points"`
	Locked             bool    `json:"locked"`
}

type simLogView struct {
	ID        int64  `json:"id"`
	GameID    int64  `json:"game_id"`
	ModuleDay int    `json:"module_day"`
	TimeStamp string `json:"time_stamp"`
	IsError   bool   `json:"is_error"`
	ErrorCode int    `json:"error_code"`
	EntryText string `json:"entry_text"`
	Procedure string `json:"procedure"`
}

type moveLogView struct {
	ID           int64  `json:"id"`
	GameID       int64  `json:"game_id"`
	GameDate     int    `json:"game_date"`
	MovesSentOut int    `json:"moves_sent_out"`
	CreatedAt    string `json:"created_at"`
}

type dashboardQuery struct {
	GameID int64 `query:"game_id"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	var q dashboardQuery
	_ = r.QueryInto(&q)

	games, err := model.Query[models.Game]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	gameViews := make([]gameView, 0, len(games))
	for _, g := range games {
		gameViews = append(gameViews, gameView{
			ID:                 g.ID,
			ScenarioID:         g.ScenarioID,
			CurrentModuleDate:  g.CurrentModuleDate,
			SimulationStatusID: g.SimulationStatusID,
			AcceptNewPositions: g.AcceptNewPositions,
			SetupPoints:        g.SetupPoints,
			Locked:             g.LockedAt != nil || g.SimulationStatusID == sim.StatusRunning,
		})
	}

	sqlDB := db.From(r)
	tasks, err := loadTasks(r, sqlDB, q.GameID)
	if err != nil {
		return web.Fail(err)
	}
	simLogs, err := loadSimLogs(r, sqlDB, q.GameID)
	if err != nil {
		return web.Fail(err)
	}
	moveLogs, err := loadMoveLogs(r, sqlDB, q.GameID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("GM/Dashboard", inertia.Props{
		"selected_game_id": q.GameID,
		"games":            gameViews,
		"tasks":            tasks,
		"simulation_logs":  simLogs,
		"game_move_logs":   moveLogs,
	})
}

func loadTasks(r *web.Request, sqlDB sim.DB, gameID int64) ([]sim.GamemasterTask, error) {
	query := `SELECT game_id, id, COALESCE(creation_origin_id, 0), COALESCE(ingame_report_id, 0),
	                 COALESCE(special_action_execution_status_id, 0), COALESCE(module_day, 0),
	                 COALESCE(time_stamp, ''), COALESCE(task_text, ''),
	                 COALESCE(task_completed, 0), COALESCE(minutes_spent, 0)
	          FROM gamemaster_tasks`
	var args []any
	if gameID > 0 {
		query += ` WHERE game_id = ?`
		args = append(args, gameID)
	}
	query += ` ORDER BY task_completed ASC, game_id ASC, id DESC LIMIT 100`

	rows, err := sqlDB.QueryContext(r, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]sim.GamemasterTask, 0)
	for rows.Next() {
		var t sim.GamemasterTask
		if err := rows.Scan(&t.GameID, &t.ID, &t.CreationOriginID, &t.IngameReportID,
			&t.SpecialActionStatusID, &t.ModuleDay, &t.TimeStamp, &t.TaskText,
			&t.TaskCompleted, &t.MinutesSpent); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func loadSimLogs(r *web.Request, sqlDB sim.DB, gameID int64) ([]simLogView, error) {
	query := `SELECT id, game_id, COALESCE(module_day, 0), COALESCE(time_stamp, ''),
	                 COALESCE(error, 0), COALESCE(error_code, 0),
	                 COALESCE(entry_text, ''), COALESCE(procedure, '')
	          FROM simulation_logs`
	var args []any
	if gameID > 0 {
		query += ` WHERE game_id = ?`
		args = append(args, gameID)
	}
	query += ` ORDER BY id DESC LIMIT 100`

	rows, err := sqlDB.QueryContext(r, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]simLogView, 0)
	for rows.Next() {
		var l simLogView
		if err := rows.Scan(&l.ID, &l.GameID, &l.ModuleDay, &l.TimeStamp, &l.IsError, &l.ErrorCode, &l.EntryText, &l.Procedure); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func loadMoveLogs(r *web.Request, sqlDB sim.DB, gameID int64) ([]moveLogView, error) {
	query := `SELECT id, game_id, game_date, moves_sent_out, COALESCE(created_at, '')
	          FROM game_move_logs`
	var args []any
	if gameID > 0 {
		query += ` WHERE game_id = ?`
		args = append(args, gameID)
	}
	query += ` ORDER BY game_date DESC, id DESC LIMIT 50`

	rows, err := sqlDB.QueryContext(r, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]moveLogView, 0)
	for rows.Next() {
		var l moveLogView
		if err := rows.Scan(&l.ID, &l.GameID, &l.GameDate, &l.MovesSentOut, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
