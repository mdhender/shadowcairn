package gmsetupdownloads

import (
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/game/setup"
	"app/handlers/locale"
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
	if errors.Is(err, setup.ErrPositionLimit) {
		return web.Abort(409)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(
		locale.Text(r,
			"Imported setup #%d into game #%d as position #%d (%d chars, %d groups, %d units, %d habitations, %d buildings).",
			"Aufbau #%d in Spiel #%d als Position #%d übernommen (%d Charaktere, %d Gruppen, %d Trupps, %d Städte, %d Gebäude).",
		),
		res.SetupID, res.GameID, res.PositionID, res.CharactersImported, res.GroupsImported, res.SoldierUnits, res.Habitations, res.Buildings,
	))
	return web.RedirectRoute("gm.index")
}
