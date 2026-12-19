package setuppositions

import (
	"encoding/json"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game/setup"
	"app/handlers/locale"
	"app/models"
)

// A draft reserves the player's place. Older live positions may have no setup row.
const occupiedGames = `SELECT game_id FROM setup_positions WHERE account_id = ?
	UNION ALL SELECT game_id FROM positions WHERE account_id = ?`

type setupListItem struct {
	ID              int64   `json:"id"`
	GameID          int64   `json:"game_id"`
	Name            string  `json:"name"`
	NameGerman      string  `json:"name_german"`
	Submitted       bool    `json:"submitted"`
	Downloaded      bool    `json:"downloaded"`
	SetupPointsUsed float64 `json:"setup_points_used"`
	MaxSetupPoints  float64 `json:"max_setup_points"`
}

type gameOption struct {
	ID                 int64   `json:"id"`
	SetupPoints        float64 `json:"setup_points"`
	AcceptNewPositions bool    `json:"accept_new_positions"`
}

type createSetupForm struct {
	GameID              int64  `json:"game_id"`
	Name                string `json:"name"`
	NameGerman          string `json:"name_german"`
	AlternativeLanguage *bool  `json:"alternative_language"`
}

func (f *createSetupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.GameID, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.NameGerman, rule.Max(120)),
	)
}

type updateSetupForm struct {
	Name                string `json:"name"`
	NameGerman          string `json:"name_german"`
	AlternativeLanguage *bool  `json:"alternative_language"`
	ReportFormat        string `json:"report_format"`
}

func (f *updateSetupForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.NameGerman, rule.Max(120)),
	)
}

func Index(r *web.Request) *web.Response {
	acct, err := resolveUserAccount(r)
	if err != nil {
		return web.Fail(err)
	}

	sqlDB := db.From(r)
	query := `SELECT id, game_id, COALESCE(name, ''), COALESCE(name_german, ''),
	                 COALESCE(submitted, 0), COALESCE(downloaded, 0),
	                 COALESCE(setup_points_used, 0), COALESCE(max_setup_points, 100)
	          FROM setup_positions`
	var args []any
	if !acct.IsAdmin {
		query += ` WHERE account_id = ?`
		args = append(args, acct.ID)
	}
	query += ` ORDER BY id DESC`

	rows, err := sqlDB.QueryContext(r, query, args...)
	if err != nil {
		return web.Fail(err)
	}
	defer rows.Close()

	items := make([]setupListItem, 0)
	for rows.Next() {
		var it setupListItem
		if err := rows.Scan(&it.ID, &it.GameID, &it.Name, &it.NameGerman, &it.Submitted, &it.Downloaded, &it.SetupPointsUsed, &it.MaxSetupPoints); err != nil {
			return web.Fail(err)
		}
		items = append(items, it)
	}

	available := model.Query[models.Game]().OrderBy("id")
	if !acct.IsAdmin {
		available = available.WhereEq("accept_new_positions", true).WhereRaw("id NOT IN ("+occupiedGames+")", acct.ID, acct.ID)
	}
	games, err := available.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	opts := make([]gameOption, 0, len(games))
	for _, g := range games {
		pts := g.SetupPoints
		if pts <= 0 {
			pts = 100
		}
		opts = append(opts, gameOption{
			ID:                 g.ID,
			SetupPoints:        pts,
			AcceptNewPositions: g.AcceptNewPositions,
		})
	}

	return inertia.Render("Setup/Index", inertia.Props{
		"positions": items,
		"games":     opts,
		"is_admin":  acct.IsAdmin,
	})
}

func Store(r *web.Request) *web.Response {
	acct, err := resolveUserAccount(r)
	if err != nil {
		return web.Fail(err)
	}

	var form createSetupForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if !acct.IsAdmin {
		open, err := model.Query[models.Game]().WhereEq("id", form.GameID).WhereEq("accept_new_positions", true).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !open {
			var errs validation.Errors
			errs.Add("game_id", locale.Text(r, "This game is currently not accepting any new positions.",
				"Dieses Spiel akzeptiert derzeit keine neuen Positionen."))
			return web.InvalidErrors(errs)
		}
	}

	maxPts, err := setup.GameMaxSetupPoints(r, db.From(r), form.GameID)
	if err != nil {
		return web.Abort(422)
	}

	nowStr := date.Now(r).UTC().Format("2006-01-02 15:04:05")
	sqlDB := db.From(r)
	res, err := sqlDB.ExecContext(r,
		`INSERT INTO setup_positions (game_id, account_id, name, name_german, alternative_language, submitted, downloaded, setup_points_used, max_setup_points, report_formats_json, created_at, updated_at)
		 SELECT ?, ?, ?, ?, COALESCE(?, ?), 0, 0, 0, ?, '["html"]', ?, ?
		 WHERE ? OR ? NOT IN (`+occupiedGames+`)`,
		form.GameID, acct.ID, strings.TrimSpace(form.Name), strings.TrimSpace(form.NameGerman), form.AlternativeLanguage, acct.SetupLanguageID == 2, maxPts, nowStr, nowStr,
		acct.IsAdmin, form.GameID, acct.ID, acct.ID,
	)
	if err != nil {
		return web.Fail(err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return web.Fail(err)
	} else if n == 0 {
		var errs validation.Errors
		errs.Add("game_id", locale.Text(r, "You already have a position in this game.", "Du hast bereits eine Position in diesem Spiel."))
		return web.InvalidErrors(errs)
	}
	setupID, err := res.LastInsertId()
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("setup.show", "setup", setupID)
}

func Show(r *web.Request) *web.Response {
	acct, err := resolveUserAccount(r)
	if err != nil {
		return web.Fail(err)
	}
	setupID, err := r.PathInt("setup")
	if err != nil {
		return web.Abort(404)
	}

	draft, err := setup.LoadDraft(r, db.From(r), setupID)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !acct.IsAdmin && draft.AccountID != acct.ID {
		return web.Abort(403)
	}

	cat, err := setup.LoadCatalog(r, db.From(r), draft.GameID)
	if err != nil {
		return web.Fail(err)
	}
	pricing := setup.DefaultPricing()
	setup.RecalculatePositionCost(draft, cat, pricing)
	checks := setup.CheckPosition(draft, cat, pricing)

	return inertia.Render("Setup/Show", inertia.Props{
		"draft":      draft,
		"catalog":    cat,
		"checks":     checks,
		"has_errors": setup.HasErrors(checks),
		"is_admin":   acct.IsAdmin,
	})
}

func Update(r *web.Request) *web.Response {
	acct, err := resolveUserAccount(r)
	if err != nil {
		return web.Fail(err)
	}
	setupID, err := r.PathInt("setup")
	if err != nil {
		return web.Abort(404)
	}

	draft, err := setup.LoadDraft(r, db.From(r), setupID)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !acct.IsAdmin && draft.AccountID != acct.ID {
		return web.Abort(403)
	}

	var form updateSetupForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	formats := draft.ReportFormats
	if f := strings.TrimSpace(form.ReportFormat); f != "" {
		formats = []string{f}
	}
	formatsJSON, _ := json.Marshal(formats)
	nowStr := date.Now(r).UTC().Format("2006-01-02 15:04:05")
	if _, err := db.From(r).ExecContext(r,
		`UPDATE setup_positions SET name = ?, name_german = ?, alternative_language = COALESCE(?, alternative_language), report_formats_json = ?, updated_at = ? WHERE id = ?`,
		strings.TrimSpace(form.Name), strings.TrimSpace(form.NameGerman), form.AlternativeLanguage, string(formatsJSON), nowStr, setupID,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Position details updated.", "Positionsangaben gespeichert."))
	return web.RedirectRoute("setup.show", "setup", setupID)
}

func Destroy(r *web.Request) *web.Response {
	acct, err := resolveUserAccount(r)
	if err != nil {
		return web.Fail(err)
	}
	setupID, err := r.PathInt("setup")
	if err != nil {
		return web.Abort(404)
	}

	draft, err := setup.LoadDraft(r, db.From(r), setupID)
	if db.IsNotFound(err) {
		return web.Abort(404)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !acct.IsAdmin && draft.AccountID != acct.ID {
		return web.Abort(403)
	}

	sqlDB, err := db.From(r).Begin(r)
	if err != nil {
		return web.Fail(err)
	}
	defer sqlDB.Rollback(r)
	if _, err := sqlDB.ExecContext(r, `DELETE FROM setup_soldier_units WHERE setup_group_id IN (SELECT id FROM setup_groups WHERE setup_position_id = ?)`, setupID); err != nil {
		return web.Fail(err)
	}
	for _, table := range []string{"setup_character_x_skills", "setup_character_x_traits", "setup_character_x_languages", "setup_character_x_spell_symbols", "setup_character_x_items"} {
		if _, err := sqlDB.ExecContext(r, `DELETE FROM `+table+` WHERE setup_character_id IN (SELECT id FROM setup_characters WHERE setup_position_id = ?)`, setupID); err != nil {
			return web.Fail(err)
		}
	}
	for _, table := range []string{"setup_groups", "setup_characters", "setup_habitations", "setup_estates", "setup_buildings"} {
		if _, err := sqlDB.ExecContext(r, `DELETE FROM `+table+` WHERE setup_position_id = ?`, setupID); err != nil {
			return web.Fail(err)
		}
	}
	if _, err := sqlDB.ExecContext(r, `DELETE FROM setup_positions WHERE id = ?`, setupID); err != nil {
		return web.Fail(err)
	}
	if err := sqlDB.Commit(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Setup draft deleted.", "Aufbau-Entwurf gelöscht."))
	return web.RedirectRoute("setup.index")
}

func resolveUserAccount(r *web.Request) (models.Account, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return models.Account{}, auth.ErrUnauthenticated
	}
	accounts, err := model.Query[models.Account]().WhereEq("user_id", user.ID).OrderBy("id").Get(r)
	if err != nil {
		return models.Account{}, err
	}
	if len(accounts) > 0 {
		return accounts[0], nil
	}
	email := user.Email
	acct := models.Account{
		UserID:          &user.ID,
		LoginName:       user.Email,
		Email:           &email,
		SetupLanguageID: 1,
	}
	if err := model.Create(r, &acct); err != nil {
		return models.Account{}, err
	}
	return acct, nil
}
