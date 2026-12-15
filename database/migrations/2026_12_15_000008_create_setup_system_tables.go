package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSetupSystemTables(ctx context.Context) error {
	if err := schema.Create(ctx, "setup_positions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("game_id")
		table.BigInteger("account_id")
		table.String("name").Default("")
		table.String("name_german").Default("")
		table.Boolean("alternative_language").Default(false)
		table.Boolean("submitted").Default(false)
		table.Boolean("downloaded").Default(false)
		table.BigInteger("imported_position_id").Nullable()
		table.Double("setup_points_used").Default(0)
		table.Double("max_setup_points").Default(100)
		table.Text("report_formats_json").Default(`["html"]`)
		table.Timestamps()

		table.Index("game_id", "account_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_characters", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_position_id")
		table.Boolean("is_main").Default(false)
		table.String("first_name").Default("")
		table.String("family_name").Default("")
		table.String("appellation").Default("")
		table.Boolean("use_first_name").Default(true)
		table.Boolean("use_family_name").Default(false)
		table.Boolean("use_appellation").Default(false)
		table.Integer("race_id").Default(1)
		table.Integer("sex_id").Default(1)
		table.Integer("age_phase_id").Default(3)
		table.Integer("people_id").Default(1)
		table.Integer("character_class_id").Default(1)
		table.Integer("social_class_id").Default(1)
		table.Integer("faith_id").Default(0)
		table.Integer("realm_id").Default(0)
		table.Integer("class_level").Default(1)
		table.Double("strength").Default(10)
		table.Double("dexterity").Default(10)
		table.Double("constitution").Default(10)
		table.Double("intelligence").Default(10)
		table.Double("charisma").Default(10)
		table.Double("willpower").Default(10)
		table.Double("perception").Default(10)
		table.Double("age").Default(20)
		table.Double("money").Default(0)
		table.Double("monthly_pay").Default(0)
		table.Double("divine_grace").Default(0)
		table.Double("setup_cost").Default(0)
		table.Timestamps()

		table.Index("setup_position_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_groups", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_position_id")
		table.String("name").Default("")
		table.String("name_german").Default("")
		table.Double("setup_cost").Default(0)
		table.Timestamps()

		table.Index("setup_position_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_soldier_units", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_group_id")
		table.Integer("soldier_type_id").Default(1)
		table.Integer("experience_level_id").Default(1)
		table.Integer("amount").Default(1)
		table.Double("type_cost").Default(0.5)
		table.Double("level_cost").Default(0.5)
		table.Double("setup_cost").Default(0)
		table.Timestamps()

		table.Index("setup_group_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_habitations", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_position_id")
		table.String("name").Default("")
		table.Integer("inhabitants").Default(200)
		table.Boolean("is_free_town").Default(false)
		table.Boolean("gives_up_legal_charter").Default(false)
		table.Boolean("has_wall").Default(false)
		table.Boolean("has_harbor").Default(false)
		table.Double("setup_cost").Default(0)
		table.Timestamps()

		table.Index("setup_position_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_estates", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_position_id")
		table.String("name").Default("")
		table.Integer("tillage_type_id").Default(1)
		table.Integer("special_produce_id").Default(0)
		table.Integer("inhabitants").Default(100)
		table.Double("setup_cost").Default(0)
		table.Timestamps()

		table.Index("setup_position_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "setup_buildings", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_position_id")
		table.String("name").Default("")
		table.String("name_german").Default("")
		table.Integer("building_type_id").Default(1)
		table.Double("setup_cost").Default(0)
		table.Timestamps()

		table.Index("setup_position_id")
	})
}
