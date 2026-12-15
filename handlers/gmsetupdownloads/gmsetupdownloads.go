package gmsetupdownloads

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/game/setup"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	setupID, err := r.PathInt("setup")
	if err != nil {
		return web.Abort(404)
	}

	res, err := setup.DownloadPosition(r, db.From(r), setupID, date.Now(r))
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(
		"Imported setup #%d into game #%d as position #%d (%d chars, %d groups, %d units, %d habitations, %d buildings).",
		res.SetupID, res.GameID, res.PositionID, res.CharactersImported, res.GroupsImported, res.SoldierUnits, res.Habitations, res.Buildings,
	))
	return web.RedirectRoute("gm.index")
}
