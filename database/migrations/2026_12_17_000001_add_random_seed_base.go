package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addRandomSeedBase adds the secret seed each day's seed is derived from.
// It stays out of models.Game so that no page shows it.
func addRandomSeedBase(ctx context.Context) error {
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.BigInteger("random_seed_base").Default(0)
	})
}
