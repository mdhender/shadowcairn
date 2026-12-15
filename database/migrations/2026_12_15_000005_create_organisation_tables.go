package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOrganisationTables(ctx context.Context) error {
	if err := schema.Create(ctx, "scenarios", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.String("name")
		table.String("name_german").Nullable()
		table.String("subtitle").Nullable()
		table.String("subtitle_german").Nullable()
		table.Text("text").Nullable()
		table.Text("text_german").Nullable()
		table.String("year_name").Nullable()
		table.String("year_name_german").Nullable()
		table.Double("days_per_lunar_cycle").Default(27.3)
		table.Integer("starting_year").Default(501)
		table.Integer("starting_day").Default(1)
		table.Integer("days_per_year").Default(361)
		table.String("author").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.BigInteger("scenario_id").Default(1)
		table.Integer("simulation_status_id").Default(0)
		table.Boolean("test_mode").Default(false)
		table.String("real_date_start").Nullable()
		table.Integer("scenario_date_start").Default(1)
		table.Integer("current_module_date").Default(0)
		table.Boolean("postclimax").Default(false)
		table.Boolean("accept_new_positions").Default(false)
		table.Double("setup_points").Default(100)
		table.Integer("production_cycle").Default(3)
		table.Integer("simulation_cycle").Default(1)
		table.Integer("report_cycle").Default(5)
		table.Integer("move_cycle").Default(5)
		table.Integer("free_beginning_moves").Default(0)
		table.Double("move_line_cost").Default(0.06)
		table.Double("syntax_error_line_size").Default(0.1)
		table.Double("minimum_report_cost").Default(2.0)
		table.Double("minimum_move_cost").Default(3.0)
		table.String("gamemaster_name").Nullable()
		table.Text("global_message").Nullable()
		table.Text("global_message_german").Nullable()
		table.Timestamps()

		table.Index("scenario_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "accounts", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("login_name")
		table.String("email").Nullable()
		table.String("first_name").Nullable()
		table.String("last_name").Nullable()
		table.Boolean("is_test_player").Default(false)
		table.Boolean("is_admin").Default(false)
		table.Boolean("is_developer").Default(false)
		table.Integer("setup_language_id").Default(1)
		table.Double("balance").Default(0)
		table.Timestamps()

		table.Index("user_id")
		table.Index("login_name")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "positions", func(table *schema.Blueprint) {
		table.BigInteger("id")
		table.BigInteger("game_id")
		table.BigInteger("account_id").Nullable()
		table.String("name").Nullable()
		table.String("name_german").Nullable()
		table.BigInteger("main_character_id").Nullable()
		table.Boolean("free_mode").Default(false)
		table.Boolean("alternative_language").Default(false)
		table.Integer("default_retries").Default(0)
		table.Boolean("default_order_urgency").Default(false)
		table.Boolean("translate_messages").Default(false)
		table.Boolean("numeric_report").Default(false)
		table.Boolean("show_compiler_report").Default(true)
		table.Boolean("show_position_data").Default(true)
		table.Boolean("show_character_data").Default(true)
		table.Boolean("show_building_data").Default(true)
		table.Boolean("show_habitation_data").Default(true)
		table.Boolean("show_estate_data").Default(true)
		table.Boolean("show_group_data").Default(true)
		table.Boolean("group_events_by_object").Default(false)
		table.Boolean("sort_objects_by_id").Default(false)
		table.Boolean("hold_report_until_move_sent_in").Default(false)
		table.Boolean("submitted").Default(false)
		table.Timestamps()

		table.Primary("game_id", "id")
		table.Index("account_id")
	})
}
