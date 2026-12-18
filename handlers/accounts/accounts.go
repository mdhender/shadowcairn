package accounts

import (
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game/orders"
	"app/handlers/locale"
	"app/models"
)

type accountView struct {
	ID                     int64   `json:"id"`
	LoginName              string  `json:"login_name"`
	Email                  string  `json:"email"`
	FirstName              string  `json:"first_name"`
	LastName               string  `json:"last_name"`
	IsAdmin                bool    `json:"is_admin"`
	IsTestPlayer           bool    `json:"is_test_player"`
	SetupLanguageID        int64   `json:"setup_language_id"`
	Balance                float64 `json:"balance"`
	CreditLimit            float64 `json:"credit_limit"`
	BalanceOK              bool    `json:"balance_ok"`
	AllowHolidaySubstitute bool    `json:"allow_holiday_substitute"`
	HolidayStart           string  `json:"holiday_start"`
	HolidayEnd             string  `json:"holiday_end"`
}

type positionSummary struct {
	ID                         int64  `json:"id"`
	GameID                     int64  `json:"game_id"`
	Name                       string `json:"name"`
	NameGerman                 string `json:"name_german"`
	FreeMode                   bool   `json:"free_mode"`
	MovesSentIn                int64  `json:"moves_sent_in"`
	HolidaySubstituteAccountID *int64 `json:"holiday_substitute_account_id"`
}

type transactionView struct {
	ID              int64   `json:"id"`
	GameID          *int64  `json:"game_id"`
	PositionID      *int64  `json:"position_id"`
	TransactionType int64   `json:"transaction_type"`
	TypeLabel       string  `json:"type_label"`
	Amount          float64 `json:"amount"`
	NewBalance      float64 `json:"new_balance"`
	Remark          string  `json:"remark"`
	Reported        bool    `json:"reported"`
	CreatedAt       string  `json:"created_at"`
}

type updateAccountForm struct {
	FirstName              string `json:"first_name"`
	LastName               string `json:"last_name"`
	SetupLanguageID        int64  `json:"setup_language_id"`
	HeaderPassword         string `json:"header_password"`
	AllowHolidaySubstitute bool   `json:"allow_holiday_substitute"`
	HolidayStart           string `json:"holiday_start"`
	HolidayEnd             string `json:"holiday_end"`
	PositionID             int64  `json:"position_id"`
	PositionGameID         int64  `json:"position_game_id"`
	HolidaySubstituteID    int64  `json:"holiday_substitute_account_id"`
}

func (f *updateAccountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FirstName, rule.Max(100)),
		rule.Field(&f.LastName, rule.Max(100)),
		rule.Field(&f.HeaderPassword, rule.Max(64)),
		rule.Field(&f.HolidayStart, rule.Max(10)),
		rule.Field(&f.HolidayEnd, rule.Max(10)),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	acct, err := loadOrCreateUserAccount(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageAccount(&acct)); err != nil {
		return web.Fail(err)
	}

	positions, err := model.Query[models.Position]().
		WhereEq("account_id", acct.ID).
		OrderBy("game_id").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	txs, err := model.Query[models.AccountTransaction]().
		WhereEq("account_id", acct.ID).
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	german := acct.SetupLanguageID == 2
	txViews := make([]transactionView, 0, len(txs))
	for _, tx := range txs {
		created := ""
		if tx.CreatedAt != nil {
			created = tx.CreatedAt.UTC().Format("2006-01-02 15:04")
		}
		txViews = append(txViews, transactionView{
			ID:              tx.ID,
			GameID:          tx.GameID,
			PositionID:      tx.PositionID,
			TransactionType: tx.TransactionType,
			TypeLabel:       orders.TransactionTypeName(int(tx.TransactionType), german),
			Amount:          tx.Amount,
			NewBalance:      tx.NewBalance,
			Remark:          deref(tx.Remark),
			Reported:        tx.Reported,
			CreatedAt:       created,
		})
	}

	posViews := make([]positionSummary, 0, len(positions))
	for _, p := range positions {
		posViews = append(posViews, positionSummary{
			ID:                         p.ID,
			GameID:                     p.GameID,
			Name:                       deref(p.Name),
			NameGerman:                 deref(p.NameGerman),
			FreeMode:                   p.FreeMode,
			MovesSentIn:                p.MovesSentIn,
			HolidaySubstituteAccountID: p.HolidaySubstituteAccountID,
		})
	}

	return inertia.Render("Account/Show", inertia.Props{
		"account": accountView{
			ID:                     acct.ID,
			LoginName:              acct.LoginName,
			Email:                  deref(acct.Email),
			FirstName:              deref(acct.FirstName),
			LastName:               deref(acct.LastName),
			IsAdmin:                acct.IsAdmin,
			IsTestPlayer:           acct.IsTestPlayer,
			SetupLanguageID:        acct.SetupLanguageID,
			Balance:                acct.Balance,
			CreditLimit:            acct.CreditLimit,
			BalanceOK:              acct.Balance >= acct.CreditLimit,
			AllowHolidaySubstitute: acct.AllowHolidaySubstitute,
			HolidayStart:           deref(acct.HolidayStart),
			HolidayEnd:             deref(acct.HolidayEnd),
		},
		"positions":    posViews,
		"transactions": txViews,
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	var form updateAccountForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	acct, err := loadOrCreateUserAccount(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageAccount(&acct)); err != nil {
		return web.Fail(err)
	}

	acct.FirstName = optionalString(form.FirstName)
	acct.LastName = optionalString(form.LastName)
	if form.SetupLanguageID == 1 || form.SetupLanguageID == 2 {
		acct.SetupLanguageID = form.SetupLanguageID
	}
	if strings.TrimSpace(form.HeaderPassword) != "" {
		pw := strings.TrimSpace(form.HeaderPassword)
		acct.HeaderPassword = &pw
	}
	acct.AllowHolidaySubstitute = form.AllowHolidaySubstitute
	acct.HolidayStart = optionalString(form.HolidayStart)
	acct.HolidayEnd = optionalString(form.HolidayEnd)

	if err := model.Save(r, &acct); err != nil {
		return web.Fail(err)
	}

	if form.PositionID > 0 && form.PositionGameID > 0 {
		pos, err := model.Query[models.Position]().
			WhereEq("game_id", form.PositionGameID).
			WhereEq("id", form.PositionID).
			WhereEq("account_id", acct.ID).
			First(r)
		if err != nil {
			return web.Fail(err)
		}
		if form.HolidaySubstituteID > 0 {
			subID := form.HolidaySubstituteID
			pos.HolidaySubstituteAccountID = &subID
		} else {
			pos.HolidaySubstituteAccountID = nil
		}
		if err := model.Save(r, &pos); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", locale.Text(r, "Account settings updated.", "Kontoeinstellungen gespeichert."))
	return web.RedirectRoute("account.show")
}

func loadOrCreateUserAccount(r *web.Request, user *models.User) (models.Account, error) {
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
		LoginName:       fmt.Sprintf("user_%d", user.ID),
		Email:           &email,
		SetupLanguageID: 1,
	}
	if err := model.Create(r, &acct); err != nil {
		return models.Account{}, err
	}
	return acct, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func optionalString(s string) *string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
