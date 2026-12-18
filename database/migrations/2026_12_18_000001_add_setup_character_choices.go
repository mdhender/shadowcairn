package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addSetupCharacterChoices gives setup characters Mysticora's attributes and
// the per-character skills, traits, languages, spell symbols and items of the
// legacy Setup System (class.myrCharacter.php), and gives games the
// late-joiner budget of class.myrGame.php getMaxSetupPoints().
func addSetupCharacterChoices(ctx context.Context) error {
	if err := schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Integer("next_entry_date_new_positions").Default(0)
		table.Double("setup_point_progression").Default(0)
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "setup_characters", func(table *schema.Blueprint) {
		table.Double("class_level").Default(0).Change()
		for _, name := range []string{"size", "supernaturalism", "consistency", "loyalty", "agility", "beauty", "life", "quickness"} {
			table.Double(name).Default(3)
		}
		table.Double("morality").Default(5)
		table.Boolean("fanatic").Default(false)
		table.DropColumn("dexterity", "money")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_character_x_skills", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_character_id")
		table.Integer("skill_id")
		table.Double("level").Default(1)
		table.Boolean("granted_by_class_level").Default(false)
		table.Unique("setup_character_id", "skill_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_character_x_traits", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_character_id")
		table.Integer("character_trait_id")
		table.Unique("setup_character_id", "character_trait_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_character_x_languages", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_character_id")
		table.Integer("language_id")
		table.Boolean("fluent").Default(false)
		table.Unique("setup_character_id", "language_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "setup_character_x_spell_symbols", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_character_id")
		table.Integer("spell_symbol_id")
		table.Unique("setup_character_id", "spell_symbol_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "setup_character_x_items", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("setup_character_id")
		table.Integer("item_id")
		table.Double("amount").Default(0)
		table.Unique("setup_character_id", "item_id")
	})
}
