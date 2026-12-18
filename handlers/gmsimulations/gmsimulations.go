package gmsimulations

import (
	"fmt"
	"path/filepath"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/game/sim"
	"app/handlers/locale"
	"app/models"
	"app/workflows"
)

type triggerForm struct {
	Sync        bool  `json:"sync"`
	SkipBackup  bool  `json:"skip_backup"`
	SkipReports bool  `json:"skip_reports"`
	Seed        int64 `json:"seed"`
}

// Store triggers a SimulateDay tick for a game, either asynchronously via
// workflows.SimulateDay (default) or synchronously when sync=true.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	gameID, err := r.PathInt("game")
	if err != nil || gameID <= 0 {
		return web.Abort(404)
	}

	var form triggerForm
	_ = r.BindInto(&form)

	if form.Sync {
		res, err := sim.RunDay(r, db.From(r), sim.CycleOptions{
			GameID:       gameID,
			SeedOverride: form.Seed,
			BackupDir:    filepath.Join("storage", "backups"),
			SkipBackup:   form.SkipBackup,
			SkipReports:  form.SkipReports,
			Now:          date.Now(r),
		})
		if err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", fmt.Sprintf(locale.Text(r, "Game %d simulated day %d (%d orders executed).", "Spiel %d hat Tag %d simuliert (%d Befehle ausgeführt)."), res.GameID, res.ModuleDate, res.Orders.Executed))
		return web.RedirectRoute("gm.index")
	}

	runID, err := workflow.Start(r, workflows.SimulateDay{
		GameID:       gameID,
		SeedOverride: form.Seed,
		BackupDir:    filepath.Join("storage", "backups"),
		SkipBackup:   form.SkipBackup,
		SkipReports:  form.SkipReports,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(locale.Text(r, "Started SimulateDay workflow %s for game %d.", "SimulateDay-Ablauf %s für Spiel %d gestartet."), runID, gameID))
	return web.RedirectRoute("gm.index")
}
