package reports

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	gamereports "app/game/reports"
	"app/game/text"
	"app/models"
)

type positionItem struct {
	ID                  int64  `json:"id"`
	GameID              int64  `json:"game_id"`
	Name                string `json:"name"`
	NameGerman          string `json:"name_german"`
	AlternativeLanguage bool   `json:"alternative_language"`
}

// Index lists all positions the signed-in user is authorized to view.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	accounts, err := model.Query[models.Account]().WhereEq("user_id", user.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	isAdmin := false
	accountIDs := make([]int64, 0, len(accounts))
	for _, acct := range accounts {
		if acct.IsAdmin {
			isAdmin = true
		}
		accountIDs = append(accountIDs, acct.ID)
	}

	var positions []models.Position
	switch {
	case isAdmin:
		positions, err = model.Query[models.Position]().OrderBy("game_id").OrderBy("id").Get(r)
	case len(accountIDs) > 0:
		positions, err = model.Query[models.Position]().WhereIn("account_id", accountIDs).OrderBy("game_id").OrderBy("id").Get(r)
	}
	if err != nil {
		return web.Fail(err)
	}

	items := make([]positionItem, 0, len(positions))
	for _, p := range positions {
		var name, nameDE string
		if p.Name != nil {
			name = *p.Name
		}
		if p.NameGerman != nil {
			nameDE = *p.NameGerman
		}
		items = append(items, positionItem{
			ID:                  p.ID,
			GameID:              p.GameID,
			Name:                name,
			NameGerman:          nameDE,
			AlternativeLanguage: p.AlternativeLanguage,
		})
	}

	return inertia.Render("Reports/Index", inertia.Props{
		"positions": items,
	})
}

// Show generates and renders the turn report for one game position.
func Show(r *web.Request) *web.Response {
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

	opts := gamereports.GenerateOptions{
		Lang: parseLangParam(r.URL.Query().Get("lang")),
	}
	report, err := gamereports.Generate(r, db.From(r), gameID, posID, opts)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/Show", inertia.Props{
		"report": report,
	})
}

func parseLangParam(raw string) text.Lang {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "de", "german", "deutsch":
		return text.German
	case "en", "english":
		return text.English
	default:
		return ""
	}
}
