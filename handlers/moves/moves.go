package moves

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game/calendar"
	"app/game/orders"
	"app/game/sim"
	"app/handlers/locale"
	"app/models"
)

type positionItem struct {
	ID                  int64  `json:"id"`
	GameID              int64  `json:"game_id"`
	Name                string `json:"name"`
	NameGerman          string `json:"name_german"`
	AlternativeLanguage bool   `json:"alternative_language"`
}

type orderParamSpec struct {
	Name         string `json:"name"`
	NameGerman   string `json:"name_german"`
	Optional     bool   `json:"optional"`
	DefaultValue string `json:"default_value"`
}

type orderBuilderItem struct {
	Code        string           `json:"code"`
	Name        string           `json:"name"`
	NameGerman  string           `json:"name_german"`
	HasDate     bool             `json:"has_date"`
	HasRetries  bool             `json:"has_retries"`
	HasRepeats  bool             `json:"has_repeats"`
	HasExecutor bool             `json:"has_executor"`
	Parameters  []orderParamSpec `json:"parameters"`
}

type submissionItem struct {
	ID              int64   `json:"id"`
	Status          string  `json:"status"`
	CompileAfterDay int64   `json:"compile_after_day"`
	CompiledOnDay   *int64  `json:"compiled_on_day"`
	OrderCount      float64 `json:"order_count"`
	SyntaxErrors    int64   `json:"syntax_errors"`
	BilledOrders    float64 `json:"billed_orders"`
	BilledAmount    float64 `json:"billed_amount"`
	ReportEnglish   string  `json:"report_english"`
	ReportGerman    string  `json:"report_german"`
	RejectionReason string  `json:"rejection_reason"`
}

type moveForm struct {
	RawMove string `json:"raw_move"`
	Lang    string `json:"lang"`
}

func (f *moveForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RawMove, rule.Required, rule.Min(1)),
	)
}

// Index lists all positions the signed-in user can submit moves for.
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
		items = append(items, positionItem{
			ID:                  p.ID,
			GameID:              p.GameID,
			Name:                deref(p.Name),
			NameGerman:          deref(p.NameGerman),
			AlternativeLanguage: p.AlternativeLanguage,
		})
	}
	return inertia.Render("Moves/Index", inertia.Props{
		"positions": items,
	})
}

// Show renders the interactive order builder, move editor, and compilation history for a position.
func Show(r *web.Request) *web.Response {
	gameID, posID, pos, errResp := loadAuthorizedPosition(r)
	if errResp != nil {
		return errResp
	}

	game, err := model.Find[models.Game](r, gameID)
	if err != nil {
		return web.Fail(err)
	}

	lang := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))
	if lang != "en" && lang != "de" {
		if pos.AlternativeLanguage {
			lang = "de"
		} else {
			lang = "en"
		}
	}

	sqlDB := db.From(r)
	builderOrders, err := loadOrderBuilderCatalog(r, sqlDB, gameID)
	if err != nil {
		return web.Fail(err)
	}

	subs, err := model.Query[models.MoveSubmission]().
		WhereEq("game_id", gameID).
		WhereEq("position_id", posID).
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	subItems := make([]submissionItem, 0, len(subs))
	for _, s := range subs {
		subItems = append(subItems, submissionItem{
			ID:              s.ID,
			Status:          s.Status,
			CompileAfterDay: s.CompileAfterDay,
			CompiledOnDay:   s.CompiledOnDay,
			OrderCount:      s.OrderCount,
			SyntaxErrors:    s.SyntaxErrors,
			BilledOrders:    s.BilledOrders,
			BilledAmount:    s.BilledAmount,
			ReportEnglish:   deref(s.ReportEnglish),
			ReportGerman:    deref(s.ReportGerman),
			RejectionReason: deref(s.RejectionReason),
		})
	}

	return inertia.Render("Moves/Show", inertia.Props{
		"game": inertia.Props{
			"id":                  game.ID,
			"current_module_date": game.CurrentModuleDate,
		},
		"position": positionItem{
			ID:                  pos.ID,
			GameID:              pos.GameID,
			Name:                deref(pos.Name),
			NameGerman:          deref(pos.NameGerman),
			AlternativeLanguage: pos.AlternativeLanguage,
		},
		"lang":        lang,
		"orders":      builderOrders,
		"submissions": subItems,
	})
}

// Store compiles and persists a submitted move for the authorized position.
func Store(r *web.Request) *web.Response {
	gameID, posID, pos, errResp := loadAuthorizedPosition(r)
	if errResp != nil {
		return errResp
	}

	var form moveForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	lang := strings.ToLower(strings.TrimSpace(form.Lang))
	if lang != "en" && lang != "de" {
		if pos.AlternativeLanguage {
			lang = "de"
		} else {
			lang = "en"
		}
	}

	// The driver begins with BEGIN IMMEDIATE, so the transaction holds the write
	// lock from the game-lock check to the last insert: a simulation day cannot
	// start in between, and its MAX(id)+1 picks cannot collide with ours.
	var outcome *orders.SubmissionOutcome
	var refused *web.Response
	err := db.Transaction(r, func(ctx context.Context) error {
		var err error
		outcome, refused, err = submit(ctx, gameID, posID, form.RawMove, lang)
		return err
	})
	if refused != nil {
		return refused
	}
	if err != nil {
		return web.Fail(err)
	}

	switch outcome.Status {
	case "compiled":
		inertia.Flash(r, "notice", fmt.Sprintf(locale.Text(r, "Compiled %d order(s) with %d syntax error(s).", "%d Befehl(e) mit %d Syntaxfehler(n) übersetzt."), len(outcome.Compiled.Orders), outcome.Compiled.SyntaxErrors))
	case "postponed":
		inertia.Flash(r, "notice", fmt.Sprintf(locale.Text(r, "Move postponed until day %d.", "Zug auf Tag %d verschoben."), outcome.Verify.PostponeUntilDay))
	default:
		inertia.Flash(r, "notice", locale.Text(r, "Move rejected: ", "Zug abgelehnt: ")+outcome.Verify.Reason)
	}

	return web.Redirect(fmt.Sprintf("/games/%d/positions/%d/moves?lang=%s", gameID, posID, lang))
}

// submit reloads the game and position, refuses the move while the game's
// simulation is running, and compiles and stores it. It returns a response
// for a refused move; an error with it rolls back the writes made so far.
func submit(ctx context.Context, gameID, posID int64, rawText, lang string) (*orders.SubmissionOutcome, *web.Response, error) {
	game, err := model.Find[models.Game](ctx, gameID)
	if err != nil {
		return nil, nil, err
	}
	if game.SimulationStatusID != sim.StatusIdle {
		var errs validation.Errors
		errs.Add("raw_move", "Game simulation is currently running; please submit your move once the tick finishes.")
		return nil, web.InvalidErrors(errs), nil
	}
	pos, err := model.Query[models.Position]().WhereEq("game_id", gameID).WhereEq("id", posID).First(ctx)
	if err != nil {
		return nil, nil, err
	}
	scen, err := model.Find[models.Scenario](ctx, game.ScenarioID)
	if err != nil {
		return nil, nil, err
	}

	var ownerAcct models.Account
	if pos.AccountID != nil && *pos.AccountID > 0 {
		ownerAcct, err = model.Find[models.Account](ctx, *pos.AccountID)
		if err != nil {
			return nil, nil, err
		}
	}

	sqlDB := db.From(ctx)
	cat, err := orders.LoadCatalog(ctx, sqlDB)
	if err != nil {
		return nil, nil, err
	}
	months, err := calendar.LoadMonths(ctx, sqlDB)
	if err != nil {
		return nil, nil, err
	}
	cal := calendar.Calendar{
		Months:    months,
		StartDay:  int(scen.StartingDay),
		StartYear: int(scen.StartingYear),
	}
	comp := &orders.Compiler{Catalog: cat, Calendar: cal}

	rawMove := ensureMoveFraming(rawText, gameID, posID, ownerAcct, lang == "de")

	gameInfo := orders.GameInfo{
		ID:                  game.ID,
		CurrentModuleDate:   int(game.CurrentModuleDate),
		ScenarioDateStart:   int(game.ScenarioDateStart),
		MoveCycle:           int(game.MoveCycle),
		TestMode:            game.TestMode,
		FreeBeginningMoves:  int(game.FreeBeginningMoves),
		MoveLineCost:        game.MoveLineCost,
		SyntaxErrorLineSize: game.SyntaxErrorLineSize,
		MinimumMoveCost:     game.MinimumMoveCost,
	}
	posInfo := orders.PositionInfo{
		ID:                         pos.ID,
		GameID:                     pos.GameID,
		AccountID:                  derefInt64(pos.AccountID),
		HolidaySubstituteAccountID: derefInt64(pos.HolidaySubstituteAccountID),
		FreeMode:                   pos.FreeMode,
		AlternativeLanguage:        lang == "de",
		DefaultRetries:             int(pos.DefaultRetries),
		DefaultOrderUrgency:        pos.DefaultOrderUrgency,
		MovesSentIn:                int(pos.MovesSentIn),
		LastMoveGameDate:           int(pos.LastMoveGameDate),
		LowAccountWarningSent:      pos.LowAccountWarningSent,
		EarlyMoveConfirmed:         pos.EarlyMoveConfirmed,
	}
	acctInfo := orders.AccountInfo{
		ID:                     ownerAcct.ID,
		LoginName:              ownerAcct.LoginName,
		FirstName:              deref(ownerAcct.FirstName),
		LastName:               deref(ownerAcct.LastName),
		HeaderPassword:         deref(ownerAcct.HeaderPassword),
		IsTestPlayer:           ownerAcct.IsTestPlayer,
		Balance:                ownerAcct.Balance,
		CreditLimit:            ownerAcct.CreditLimit,
		AllowHolidaySubstitute: ownerAcct.AllowHolidaySubstitute,
		HolidayStart:           deref(ownerAcct.HolidayStart),
		HolidayEnd:             deref(ownerAcct.HolidayEnd),
	}

	outcome, err := orders.CompileAndStore(ctx, sqlDB, comp, rawMove, orders.VerifyWebAuthenticated, gameInfo, posInfo, acctInfo, acctInfo, time.Now())
	if err != nil {
		var errs validation.Errors
		errs.Add("raw_move", err.Error())
		return nil, web.InvalidErrors(errs), err
	}
	return outcome, nil, nil
}

func loadAuthorizedPosition(r *web.Request) (int64, int64, models.Position, *web.Response) {
	gameID, err := r.PathInt("game")
	if err != nil {
		return 0, 0, models.Position{}, web.Abort(http.StatusNotFound)
	}
	posID, err := r.PathInt("position")
	if err != nil {
		return 0, 0, models.Position{}, web.Abort(http.StatusNotFound)
	}
	pos, err := model.Query[models.Position]().
		WhereEq("game_id", gameID).
		WhereEq("id", posID).
		First(r)
	if err != nil {
		return 0, 0, models.Position{}, web.Fail(err)
	}
	if err := auth.Authorize(r, models.SubmitPositionOrders(&pos)); err != nil {
		return 0, 0, models.Position{}, web.Fail(err)
	}
	return gameID, posID, pos, nil
}

func ensureMoveFraming(raw string, gameID, posID int64, acct models.Account, german bool) string {
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "begin_mys(") || strings.Contains(lower, "beginne_mys(") {
		return raw
	}
	name := acct.LoginName
	if name == "" {
		name = "Player"
	}
	if german {
		return fmt.Sprintf("beginne_Mys(%d,%d,%q,%d,\"web\")\n%s\nbeende_Mys()\n", gameID, posID, name, acct.ID, strings.TrimSpace(raw))
	}
	return fmt.Sprintf("begin_Mys(%d,%d,%q,%d,\"web\")\n%s\nend_Mys()\n", gameID, posID, name, acct.ID, strings.TrimSpace(raw))
}

func loadOrderBuilderCatalog(ctx context.Context, sqlDB orders.Queryer, gameID int64) ([]orderBuilderItem, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT id, COALESCE(order_name, ''), COALESCE(order_name_german, ''),
		       date_parameter, retry_parameter, repeat_parameter, executor_parameter
		FROM orders
		WHERE order_type_id IN (4, 5) AND COALESCE(basic_routine, '') != ''
		ORDER BY order_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []orderBuilderItem
	byCode := map[string]int{}
	for rows.Next() {
		var item orderBuilderItem
		if err := rows.Scan(&item.Code, &item.Name, &item.NameGerman, &item.HasDate, &item.HasRetries, &item.HasRepeats, &item.HasExecutor); err != nil {
			return nil, err
		}
		item.Parameters = []orderParamSpec{}
		byCode[item.Code] = len(list)
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	pRows, err := sqlDB.QueryContext(ctx, `
		SELECT x.order_code_id, x.order_additional_parameter_id,
		       COALESCE(p.order_additional_parameter_german, x.order_additional_parameter_id),
		       x.optional, COALESCE(p.default_value, '')
		FROM order_x_order_parameters x
		LEFT JOIN order_additional_parameters p ON p.id = x.order_additional_parameter_id
		WHERE x.game_id = ? OR x.game_id = 0
		ORDER BY x.order_code_id, x.sequence`, gameID)
	if err != nil {
		return nil, err
	}
	defer pRows.Close()

	for pRows.Next() {
		var code string
		var p orderParamSpec
		if err := pRows.Scan(&code, &p.Name, &p.NameGerman, &p.Optional, &p.DefaultValue); err != nil {
			return nil, err
		}
		if idx, ok := byCode[code]; ok {
			list[idx].Parameters = append(list[idx].Parameters, p)
		}
	}
	return list, pRows.Err()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt64(n *int64) int64 {
	if n == nil {
		return 0
	}
	return *n
}
