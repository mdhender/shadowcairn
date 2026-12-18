package reportdeliveries

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/web"

	gamereports "app/game/reports"
	"app/game/text"
	"app/handlers/locale"
	"app/mails"
	"app/models"
)

// Store generates a position's turn report and queues an email delivery to the
// position's account email (falling back to the signed-in user's email).
func Store(r *web.Request) *web.Response {
	gameID, err := r.PathInt("game")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	posID, err := r.PathInt("position")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	pos, err := model.Query[models.Position]().
		WhereEq("game_id", gameID).
		WhereEq("id", posID).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewPosition(&pos)); err != nil {
		return web.Fail(err)
	}

	var lang text.Lang
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang"))) {
	case "de", "german", "deutsch":
		lang = text.German
	case "en", "english":
		lang = text.English
	}

	report, err := gamereports.Generate(r, db.From(r), gameID, posID, gamereports.GenerateOptions{Lang: lang})
	if err != nil {
		return web.Fail(err)
	}

	recipient := ""
	if pos.AccountID != nil {
		if acct, err := model.Query[models.Account]().WhereEq("id", *pos.AccountID).First(r); err == nil && acct.Email != nil && strings.TrimSpace(*acct.Email) != "" {
			recipient = strings.TrimSpace(*acct.Email)
		}
	}
	if recipient == "" {
		if user := models.CurrentUser(r); user != nil {
			recipient = strings.TrimSpace(user.Email)
		}
	}
	if recipient == "" {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	if err := mail.To(mail.Addr(recipient)).Queue(r, mails.PositionReport{Report: report}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(locale.Text(r, "Report queued for delivery to %s.", "Auswertung wird an %s verschickt."), recipient))
	return web.Redirect(fmt.Sprintf("/games/%d/positions/%d/report", gameID, posID))
}
