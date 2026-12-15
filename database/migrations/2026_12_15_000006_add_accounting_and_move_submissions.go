package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAccountingAndMoveSubmissions(ctx context.Context) error {
	if err := schema.Alter(ctx, "accounts", func(table *schema.Blueprint) {
		table.Double("credit_limit").Default(0)
		table.String("header_password").Nullable()
		table.Boolean("allow_holiday_substitute").Default(false)
		table.String("holiday_start").Nullable()
		table.String("holiday_end").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "positions", func(table *schema.Blueprint) {
		table.BigInteger("holiday_substitute_account_id").Nullable()
		table.Integer("moves_sent_in").Default(0)
		table.Integer("last_move_game_date").Default(0)
		table.Boolean("low_account_warning_sent").Default(false)
		table.Boolean("early_move_confirmed").Default(false)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "account_transactions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("account_id")
		table.BigInteger("game_id").Nullable()
		table.BigInteger("position_id").Nullable()
		table.Integer("transaction_type")
		table.Double("amount")
		table.Double("new_balance")
		table.String("remark").Nullable()
		table.Boolean("reported").Default(false)
		table.Timestamps()

		table.Index("account_id", "reported")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "move_submissions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("game_id")
		table.BigInteger("position_id")
		table.BigInteger("account_id")
		table.String("status")
		table.Integer("compile_after_day").Default(0)
		table.Integer("compiled_on_day").Nullable()
		table.Text("raw_move")
		table.Double("order_count").Default(0)
		table.Integer("syntax_errors").Default(0)
		table.Double("billed_orders").Default(0)
		table.Double("billed_amount").Default(0)
		table.Text("report_english").Nullable()
		table.Text("report_german").Nullable()
		table.Text("rejection_reason").Nullable()
		table.Timestamps()

		table.Index("game_id", "position_id", "status")
	})
}
