package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/workflow"
)

func addSimulationAndWorkflowTables(ctx context.Context) error {
	if err := workflow.CreateTables(ctx); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Boolean("current_module_date_updated").Default(true)
		table.BigInteger("random_seed_used").Default(0)
		table.Integer("last_production_module_date").Default(0)
		table.DateTime("locked_at").Nullable()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "game_move_logs", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("game_id")
		table.Integer("game_date")
		table.Integer("moves_sent_out").Default(0)
		table.Timestamps()

		table.Unique("game_id", "game_date")
	})
}
