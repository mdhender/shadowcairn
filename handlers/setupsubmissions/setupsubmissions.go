package setupsubmissions

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/game/setup"
	"app/handlers/locale"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	setupID, draft, resp := authorizeSetup(r)
	if resp != nil {
		return resp
	}

	sqlDB := db.From(r)
	draft, cat, err := setup.SaveRecalculatedCosts(r, sqlDB, setupID)
	if err != nil {
		return web.Fail(err)
	}

	checks := setup.CheckPosition(draft, cat, setup.DefaultPricing())
	if setup.HasErrors(checks) {
		inertia.Flash(r, "toast", locale.Text(r, "Cannot submit: resolve all validation errors first.", "Einreichen nicht möglich: Behebe zuerst alle Fehler."))
		return web.RedirectRoute("setup.show", "setup", setupID)
	}

	nowStr := date.Now(r).UTC().Format("2006-01-02 15:04:05")
	if _, err := sqlDB.ExecContext(r, `UPDATE setup_positions SET submitted = 1, updated_at = ? WHERE id = ?`, nowStr, setupID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Position submitted for game import.", "Position zur Übernahme ins Spiel eingereicht."))
	return web.RedirectRoute("setup.show", "setup", setupID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}
	setupID, err := r.PathInt("setup")
	if err != nil {
		return web.Abort(404)
	}

	nowStr := date.Now(r).UTC().Format("2006-01-02 15:04:05")
	result, err := db.From(r).ExecContext(r,
		`UPDATE setup_positions SET submitted = 0, updated_at = ? WHERE id = ? AND submitted = 1 AND downloaded = 0`, nowStr, setupID)
	if err != nil {
		return web.Fail(err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return web.Fail(err)
	}
	if changed == 0 {
		return web.Abort(404)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Position returned to draft mode.", "Position ist wieder ein Entwurf."))
	return web.RedirectRoute("setup.show", "setup", setupID)
}

func authorizeSetup(r *web.Request) (int64, *setup.PositionDraft, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return 0, nil, web.Fail(auth.ErrUnauthenticated)
	}
	setupID, err := r.PathInt("setup")
	if err != nil {
		return 0, nil, web.Abort(404)
	}
	draft, err := setup.LoadDraft(r, db.From(r), setupID)
	if db.IsNotFound(err) {
		return 0, nil, web.Abort(404)
	}
	if err != nil {
		return 0, nil, web.Fail(err)
	}
	accounts, err := model.Query[models.Account]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return 0, nil, web.Fail(err)
	}
	for _, a := range accounts {
		if a.IsAdmin || a.ID == draft.AccountID {
			return setupID, draft, nil
		}
	}
	return 0, nil, web.Abort(403)
}
