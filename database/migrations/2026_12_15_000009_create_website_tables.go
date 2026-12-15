package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWebsiteTables(ctx context.Context) error {
	if err := schema.Create(ctx, "news_posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.String("title_german").Default("")
		table.Text("body")
		table.Text("body_german").Default("")
		table.String("category").Default("news")
		table.BigInteger("game_id").Nullable()
		table.DateTime("published_at").Nullable()
		table.Timestamps()

		table.Index("category", "published_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "faq_entries", func(table *schema.Blueprint) {
		table.ID()
		table.String("category").Default("general")
		table.String("question")
		table.String("question_german").Default("")
		table.Text("answer")
		table.Text("answer_german").Default("")
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("category", "sort_order")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "bug_reports", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id")
		table.BigInteger("game_id").Nullable()
		table.String("title")
		table.Text("description")
		table.String("category").Default("gameplay")
		table.String("severity").Default("medium")
		table.String("status").Default("open")
		table.Text("resolution_notes").Default("")
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("user_id")
	})
}
