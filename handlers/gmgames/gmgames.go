package gmgames

import (
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game/setup"
	"app/handlers/locale"
	"app/models"
)

type initGameForm struct {
	GameID          int64   `json:"game_id"`
	ScenarioID      int64   `json:"scenario_id"`
	GamemasterName  string  `json:"gamemaster_name"`
	SetupPoints     float64 `json:"setup_points"`
	MapWidth        int     `json:"map_width"`
	MapHeight       int     `json:"map_height"`
	StarterTownName string  `json:"starter_town_name"`
	StarterEstate   string  `json:"starter_estate"`
}

func (f *initGameForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GameID, rule.Required),
		rule.Field(&f.ScenarioID, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	var form initGameForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	res, err := setup.InitializeGame(r, db.From(r), setup.InitGameOptions{
		GameID:          form.GameID,
		ScenarioID:      form.ScenarioID,
		GamemasterName:  strings.TrimSpace(form.GamemasterName),
		SetupPoints:     form.SetupPoints,
		MapWidth:        form.MapWidth,
		MapHeight:       form.MapHeight,
		StarterTownName: strings.TrimSpace(form.StarterTownName),
		StarterEstate:   strings.TrimSpace(form.StarterEstate),
		Now:             date.Now(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", fmt.Sprintf(locale.Text(r, "Initialized game #%d with %d areas.", "Spiel #%d mit %d Feldern angelegt."), res.GameID, res.AreasCreated))
	return web.RedirectRoute("gm.index")
}
