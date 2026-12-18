package gmtasks

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game/orders"
	"app/game/sim"
	"app/handlers/locale"
	"app/models"
)

type storeTaskForm struct {
	GameID    int64  `json:"game_id"`
	ModuleDay int    `json:"module_day"`
	TaskText  string `json:"task_text"`
}

func (f *storeTaskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GameID, rule.Required),
		rule.Field(&f.TaskText, rule.Required, rule.Max(2000)),
	)
}

type updateTaskForm struct {
	MinutesSpent    float64 `json:"minutes_spent"`
	ExecutionStatus int     `json:"special_action_execution_status_id"`
}

func (f *updateTaskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MinutesSpent, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	var form storeTaskForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sqlDB := db.From(r)
	day := form.ModuleDay
	if day == 0 {
		if st, err := sim.LoadGameStatus(r, sqlDB, form.GameID); err == nil {
			day = st.CurrentModuleDate
		}
	}

	if _, err := sim.NewGamemasterTask(r, sqlDB, form.GameID, day, sim.CreationOriginGM, strings.TrimSpace(form.TaskText), 0, date.Now(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Gamemaster task created.", "Spielleiter-Aufgabe angelegt."))
	return web.RedirectRoute("gm.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	gameID, err := r.PathInt("game")
	if err != nil {
		return web.Abort(404)
	}
	taskID, err := r.PathInt("task")
	if err != nil {
		return web.Abort(404)
	}

	var form updateTaskForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	status := form.ExecutionStatus
	if status == 0 {
		status = orders.StatusSuccessful
	}

	if err := sim.CompleteGamemasterTask(r, db.From(r), gameID, taskID, form.MinutesSpent, status); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Gamemaster task completed.", "Spielleiter-Aufgabe erledigt."))
	return web.RedirectRoute("gm.index")
}
