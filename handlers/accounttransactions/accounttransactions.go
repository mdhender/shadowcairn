package accounttransactions

import (
	"math"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/game/orders"
	"app/handlers/locale"
	"app/models"
)

type storeTransactionForm struct {
	TransactionType int     `json:"transaction_type"`
	Amount          float64 `json:"amount"`
	GameID          int64   `json:"game_id"`
	PositionID      int64   `json:"position_id"`
	Remark          string  `json:"remark"`
}

func (f *storeTransactionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TransactionType, rule.In(
			orders.TxPayment,
			orders.TxMoveCost,
			orders.TxReportCost,
			orders.TxGamemasterAction,
			orders.TxOtherCosts,
			orders.TxBonus,
		)),
		rule.Field(&f.Amount, rule.Required),
		rule.Field(&f.Remark, rule.Max(255)),
	)
}

// Store records an admin-entered billing ledger transaction on an account.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdminAccess()); err != nil {
		return web.Fail(err)
	}

	acct, err := model.FromRoute[models.Account](r, "account")
	if err != nil {
		return web.Fail(err)
	}

	var form storeTransactionForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	signed := math.Abs(form.Amount)
	switch form.TransactionType {
	case orders.TxMoveCost, orders.TxReportCost, orders.TxGamemasterAction, orders.TxOtherCosts:
		signed = -signed
	}

	if _, err := orders.ChangeAccount(
		r,
		db.From(r),
		acct.ID,
		form.TransactionType,
		signed,
		strings.TrimSpace(form.Remark),
		form.GameID,
		form.PositionID,
	); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", locale.Text(r, "Transaction recorded.", "Buchung erfasst."))
	return web.RedirectRoute("account.show")
}
