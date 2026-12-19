package setup

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// DB is the minimal database interface needed by game/setup.
type DB interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// queryEach runs query and calls scan once for each row.
func queryEach(ctx context.Context, db DB, query string, args []any, scan func(*sql.Rows) error) error {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// GameMaxSetupPoints returns a game's current setup budget, including the
// late-joiner bonus.
func GameMaxSetupPoints(ctx context.Context, db DB, gameID int64) (float64, error) {
	var points, progression float64
	var start, nextEntry int64
	err := db.QueryRowContext(ctx,
		`SELECT COALESCE(NULLIF(setup_points, 0), 100), COALESCE(scenario_date_start, 0),
		        COALESCE(next_entry_date_new_positions, 0), COALESCE(setup_point_progression, 0)
		 FROM games WHERE id = ?`,
		gameID,
	).Scan(&points, &start, &nextEntry, &progression)
	if err != nil {
		return 0, fmt.Errorf("load setup budget of game #%d: %w", gameID, err)
	}
	return MaxSetupPoints(points, start, nextEntry, progression), nil
}

var characterColumns = `id, setup_position_id, is_main, first_name, family_name, appellation,
	use_first_name, use_family_name, use_appellation,
	race_id, sex_id, age_phase_id, people_id, character_class_id, social_class_id,
	faith_id, fanatic, realm_id, class_level, morality, monthly_pay, divine_grace, setup_cost, ` +
	strings.Join(AttributeNames, ", ")

// LoadDraft loads a complete PositionDraft and all of its child entities from
// the app DB. Its budget is the game's current one.
func LoadDraft(ctx context.Context, db DB, setupID int64) (*PositionDraft, error) {
	var pos PositionDraft
	var formatsJSON string
	var importedID sql.NullInt64
	err := db.QueryRowContext(ctx,
		`SELECT id, game_id, account_id, COALESCE(name, ''), COALESCE(name_german, ''),
		        COALESCE(alternative_language, 0), COALESCE(submitted, 0), COALESCE(downloaded, 0),
		        imported_position_id, COALESCE(setup_points_used, 0), COALESCE(max_setup_points, 100),
		        COALESCE(report_formats_json, '["html"]')
		 FROM setup_positions WHERE id = ?`,
		setupID,
	).Scan(&pos.ID, &pos.GameID, &pos.AccountID, &pos.Name, &pos.NameGerman,
		&pos.AlternativeLanguage, &pos.Submitted, &pos.Downloaded,
		&importedID, &pos.SetupPointsUsed, &pos.MaxSetupPoints, &formatsJSON)
	if err != nil {
		return nil, fmt.Errorf("load setup position #%d: %w", setupID, err)
	}
	if importedID.Valid {
		v := importedID.Int64
		pos.ImportedPositionID = &v
	}
	_ = json.Unmarshal([]byte(formatsJSON), &pos.ReportFormats)
	if pos.MaxSetupPoints, err = GameMaxSetupPoints(ctx, db, pos.GameID); err != nil {
		return nil, err
	}

	pos.Characters = make([]CharacterDraft, 0)
	err = queryEach(ctx, db,
		`SELECT `+characterColumns+` FROM setup_characters WHERE setup_position_id = ? ORDER BY is_main DESC, id ASC`,
		[]any{setupID},
		func(rows *sql.Rows) error {
			c := CharacterDraft{Attributes: make(map[string]float64, len(AttributeNames))}
			attrs := make([]float64, len(AttributeNames))
			dest := []any{&c.ID, &c.SetupPositionID, &c.IsMain, &c.FirstName, &c.FamilyName, &c.Appellation,
				&c.UseFirstName, &c.UseFamilyName, &c.UseAppellation,
				&c.RaceID, &c.SexID, &c.AgePhaseID, &c.PeopleID, &c.CharacterClassID, &c.SocialClassID,
				&c.FaithID, &c.Fanatic, &c.RealmID, &c.ClassLevel, &c.Morality, &c.MonthlyPay, &c.DivineGrace, &c.SetupCost}
			for i := range attrs {
				dest = append(dest, &attrs[i])
			}
			if err := rows.Scan(dest...); err != nil {
				return err
			}
			for i, name := range AttributeNames {
				c.Attributes[name] = attrs[i]
			}
			pos.Characters = append(pos.Characters, c)
			return nil
		})
	if err != nil {
		return nil, err
	}
	for i := range pos.Characters {
		if err := loadCharacterChoices(ctx, db, &pos.Characters[i]); err != nil {
			return nil, err
		}
	}

	// Groups + soldier units
	pos.Groups = make([]GroupDraft, 0)
	err = queryEach(ctx, db,
		`SELECT id, setup_position_id, name, name_german, setup_cost
		 FROM setup_groups WHERE setup_position_id = ? ORDER BY id ASC`,
		[]any{setupID},
		func(rows *sql.Rows) error {
			g := GroupDraft{SoldierUnits: make([]SoldierUnitDraft, 0)}
			if err := rows.Scan(&g.ID, &g.SetupPositionID, &g.Name, &g.NameGerman, &g.SetupCost); err != nil {
				return err
			}
			pos.Groups = append(pos.Groups, g)
			return nil
		})
	if err != nil {
		return nil, err
	}
	for i := range pos.Groups {
		g := &pos.Groups[i]
		err := queryEach(ctx, db,
			`SELECT id, setup_group_id, soldier_type_id, experience_level_id, amount, type_cost, level_cost, setup_cost
			 FROM setup_soldier_units WHERE setup_group_id = ? ORDER BY id ASC`,
			[]any{g.ID},
			func(rows *sql.Rows) error {
				var s SoldierUnitDraft
				if err := rows.Scan(&s.ID, &s.SetupGroupID, &s.SoldierTypeID, &s.ExperienceLevelID, &s.Amount, &s.TypeCost, &s.LevelCost, &s.SetupCost); err != nil {
					return err
				}
				g.SoldierUnits = append(g.SoldierUnits, s)
				return nil
			})
		if err != nil {
			return nil, err
		}
	}

	pos.Habitations = make([]HabitationDraft, 0)
	err = queryEach(ctx, db,
		`SELECT id, setup_position_id, name, inhabitants, is_free_town, gives_up_legal_charter, has_wall, has_harbor, setup_cost
		 FROM setup_habitations WHERE setup_position_id = ? ORDER BY id ASC`,
		[]any{setupID},
		func(rows *sql.Rows) error {
			var h HabitationDraft
			if err := rows.Scan(&h.ID, &h.SetupPositionID, &h.Name, &h.Inhabitants, &h.IsFreeTown, &h.GivesUpLegalCharter, &h.HasWall, &h.HasHarbor, &h.SetupCost); err != nil {
				return err
			}
			pos.Habitations = append(pos.Habitations, h)
			return nil
		})
	if err != nil {
		return nil, err
	}

	pos.Estates = make([]EstateDraft, 0)
	err = queryEach(ctx, db,
		`SELECT id, setup_position_id, name, tillage_type_id, special_produce_id, inhabitants, setup_cost
		 FROM setup_estates WHERE setup_position_id = ? ORDER BY id ASC`,
		[]any{setupID},
		func(rows *sql.Rows) error {
			var e EstateDraft
			if err := rows.Scan(&e.ID, &e.SetupPositionID, &e.Name, &e.TillageTypeID, &e.SpecialProduceID, &e.Inhabitants, &e.SetupCost); err != nil {
				return err
			}
			pos.Estates = append(pos.Estates, e)
			return nil
		})
	if err != nil {
		return nil, err
	}

	pos.Buildings = make([]BuildingDraft, 0)
	err = queryEach(ctx, db,
		`SELECT id, setup_position_id, name, name_german, building_type_id, setup_cost
		 FROM setup_buildings WHERE setup_position_id = ? ORDER BY id ASC`,
		[]any{setupID},
		func(rows *sql.Rows) error {
			var b BuildingDraft
			if err := rows.Scan(&b.ID, &b.SetupPositionID, &b.Name, &b.NameGerman, &b.BuildingTypeID, &b.SetupCost); err != nil {
				return err
			}
			pos.Buildings = append(pos.Buildings, b)
			return nil
		})
	if err != nil {
		return nil, err
	}

	return &pos, nil
}

func loadCharacterChoices(ctx context.Context, db DB, c *CharacterDraft) error {
	args := []any{c.ID}
	c.Skills = make([]CharacterSkill, 0)
	if err := queryEach(ctx, db,
		`SELECT id, skill_id, level, granted_by_class_level FROM setup_character_x_skills WHERE setup_character_id = ? ORDER BY id`,
		args, func(rows *sql.Rows) error {
			var s CharacterSkill
			if err := rows.Scan(&s.ID, &s.SkillID, &s.Level, &s.GrantedByClassLevel); err != nil {
				return err
			}
			c.Skills = append(c.Skills, s)
			return nil
		}); err != nil {
		return err
	}
	c.Traits = make([]CharacterTrait, 0)
	if err := queryEach(ctx, db,
		`SELECT id, character_trait_id FROM setup_character_x_traits WHERE setup_character_id = ? ORDER BY id`,
		args, func(rows *sql.Rows) error {
			var t CharacterTrait
			if err := rows.Scan(&t.ID, &t.TraitID); err != nil {
				return err
			}
			c.Traits = append(c.Traits, t)
			return nil
		}); err != nil {
		return err
	}
	c.Languages = make([]CharacterLanguage, 0)
	if err := queryEach(ctx, db,
		`SELECT id, language_id, fluent FROM setup_character_x_languages WHERE setup_character_id = ? ORDER BY id`,
		args, func(rows *sql.Rows) error {
			var l CharacterLanguage
			if err := rows.Scan(&l.ID, &l.LanguageID, &l.Fluent); err != nil {
				return err
			}
			c.Languages = append(c.Languages, l)
			return nil
		}); err != nil {
		return err
	}
	c.SpellSymbols = make([]CharacterSpellSymbol, 0)
	if err := queryEach(ctx, db,
		`SELECT id, spell_symbol_id FROM setup_character_x_spell_symbols WHERE setup_character_id = ? ORDER BY id`,
		args, func(rows *sql.Rows) error {
			var s CharacterSpellSymbol
			if err := rows.Scan(&s.ID, &s.SpellSymbolID); err != nil {
				return err
			}
			c.SpellSymbols = append(c.SpellSymbols, s)
			return nil
		}); err != nil {
		return err
	}
	c.Items = make([]CharacterItem, 0)
	return queryEach(ctx, db,
		`SELECT id, item_id, amount FROM setup_character_x_items WHERE setup_character_id = ? ORDER BY id`,
		args, func(rows *sql.Rows) error {
			var it CharacterItem
			if err := rows.Scan(&it.ID, &it.ItemID, &it.Amount); err != nil {
				return err
			}
			c.Items = append(c.Items, it)
			return nil
		})
}

// LoadCatalog loads what a game offers in the Setup System from the app's
// reference tables (the game's setup_* rows and the catalogs they point to).
func LoadCatalog(ctx context.Context, db DB, gameID int64) (*Catalog, error) {
	cat := &Catalog{
		RaceStandards:  make(map[int]map[string]float64),
		SkillRelations: make(map[int]map[int]int),
	}
	g := []any{gameID}
	choices := func(dst *[]Choice, query string, extra func(*Choice) []any) error {
		*dst = make([]Choice, 0)
		return queryEach(ctx, db, query, g, func(rows *sql.Rows) error {
			var c Choice
			dest := []any{&c.ID, &c.Name, &c.NameGerman, &c.Cost}
			if extra != nil {
				dest = append(dest, extra(&c)...)
			}
			if err := rows.Scan(dest...); err != nil {
				return err
			}
			*dst = append(*dst, c)
			return nil
		})
	}

	attrCols := make([]string, 0, len(AttributeNames))
	for _, name := range AttributeNames {
		if name != attributeLoyalty {
			attrCols = append(attrCols, "COALESCE(r."+name+", 0)")
		}
	}
	err := queryEach(ctx, db,
		`SELECT r.id, COALESCE(r.race_name, ''), COALESCE(r.race_name_german, ''), COALESCE(s.setup_cost, 0), COALESCE(r.morality, 0), r.weight, `+strings.Join(attrCols, ", ")+`
		 FROM setup_races s JOIN races r ON r.game_id = s.game_id AND r.id = s.race_id
		 WHERE s.game_id = ? ORDER BY r.id`,
		g, func(rows *sql.Rows) error {
			var c Choice
			var morality, weight float64
			vals := make([]float64, len(attrCols))
			dest := []any{&c.ID, &c.Name, &c.NameGerman, &c.Cost, &morality, &weight}
			for i := range vals {
				dest = append(dest, &vals[i])
			}
			if err := rows.Scan(dest...); err != nil {
				return err
			}
			// SIMPLIFIED: the game's races table has no loyalty; game 10's
			// setup tables give every race a loyalty of 3.
			std := map[string]float64{attributeLoyalty: standardLoyalty, AttributeMorality: morality, "weight": weight}
			i := 0
			for _, name := range AttributeNames {
				if name != attributeLoyalty {
					std[name] = vals[i]
					i++
				}
			}
			cat.Races = append(cat.Races, c)
			cat.RaceStandards[c.ID] = std
			return nil
		})
	if err != nil {
		return nil, err
	}

	steps := []error{
		choices(&cat.Sexes,
			`SELECT DISTINCT x.id, COALESCE(x.sex, ''), COALESCE(x.sex_german, ''), 0
			 FROM setup_race_x_sexes s JOIN sexes x ON x.id = s.sex_id WHERE s.game_id = ? ORDER BY x.id`, nil),
		choices(&cat.AgePhases,
			`SELECT a.id, COALESCE(a.age_phase_name, ''), COALESCE(a.age_phase_name_german, ''), COALESCE(s.setup_cost, 0)
			 FROM setup_age_phases s JOIN age_phases a ON a.id = s.age_phase_id WHERE s.game_id = ? ORDER BY a.id`, nil),
		choices(&cat.Peoples,
			`SELECT p.id, COALESCE(p.people_name, ''), COALESCE(p.people_name_german, ''), COALESCE(s.setup_cost, 0), COALESCE(p.language_id, 0)
			 FROM setup_peoples s JOIN peoples p ON p.game_id = s.game_id AND p.id = s.people_id WHERE s.game_id = ? ORDER BY p.people_name`,
			func(c *Choice) []any { return []any{&c.LanguageID} }),
		choices(&cat.CharacterClasses,
			`SELECT k.id, COALESCE(k.character_class_name, ''), COALESCE(k.character_class_name_german, ''), COALESCE(s.setup_cost, 0),
			        LOWER(COALESCE(k.character_class_name, '')) LIKE '%priest%'
			 FROM setup_character_classes s JOIN character_classes k ON k.id = s.character_class_id WHERE s.game_id = ? ORDER BY k.character_class_name`,
			func(c *Choice) []any { return []any{&c.Priest} }),
		choices(&cat.SocialClasses,
			`SELECT k.id, COALESCE(k.social_class_general_name, ''), COALESCE(k.social_class_general_name_german, ''), COALESCE(s.setup_cost, 0)
			 FROM setup_social_classes s JOIN social_classes k ON k.id = s.social_class_id WHERE s.game_id = ? ORDER BY k.id`, nil),
		choices(&cat.SoldierTypes,
			`SELECT t.id, t.soldier_type_name, COALESCE(t.soldier_type_name_german, ''), s.setup_cost, t.race_id, COALESCE(t.people_restriction_id, 0)
			 FROM setup_soldier_types s JOIN soldier_types t ON t.game_id=s.game_id AND t.id=s.soldier_type_id WHERE s.game_id=? ORDER BY t.soldier_type_name`,
			func(c *Choice) []any { return []any{&c.RaceID, &c.PeopleRestrictionID} }),
		choices(&cat.ExperienceLevels,
			`SELECT l.id, l.soldier_experience_level_name, COALESCE(l.soldier_experience_level_name_german, ''), s.setup_cost
			 FROM setup_soldier_experience_level_rules s JOIN setup_soldier_experience_levels l ON l.id=s.soldier_experience_level_id WHERE s.game_id=? ORDER BY l.id`, nil),
		choices(&cat.Faiths,
			`SELECT f.id, COALESCE(f.faith_name, ''), COALESCE(f.faith_name_german, ''), COALESCE(s.setup_cost, 0)
			 FROM setup_faiths s JOIN faiths f ON f.game_id = s.game_id AND f.id = s.faith_id WHERE s.game_id = ? ORDER BY f.faith_name`, nil),
		choices(&cat.Skills,
			`SELECT k.id, COALESCE(k.skill_name, ''), COALESCE(k.skill_name_german, ''), 0, COALESCE(k.literacy_needed, 0)
			 FROM setup_skills s JOIN skills k ON k.id = s.skill_id WHERE s.game_id = ? ORDER BY k.skill_name`,
			func(c *Choice) []any { return []any{&c.LiteracyNeeded} }),
		choices(&cat.Traits,
			`SELECT t.id, COALESCE(t.character_trait_name, ''), COALESCE(t.character_trait_name_german, ''), COALESCE(s.setup_cost, 0), COALESCE(t.opposite_trait_id, 0)
			 FROM setup_character_traits s JOIN character_traits t ON t.id = s.character_trait_id WHERE s.game_id = ? ORDER BY s.setup_cost DESC, t.id`,
			func(c *Choice) []any { return []any{&c.OppositeID} }),
		choices(&cat.Languages,
			`SELECT l.id, COALESCE(l.language_name, ''), COALESCE(l.language_name_german, ''), 0
			 FROM setup_languages s JOIN languages l ON l.game_id = s.game_id AND l.id = s.language_id WHERE s.game_id = ? ORDER BY l.language_name`, nil),
		choices(&cat.SpellSymbols,
			`SELECT y.id, COALESCE(y.spell_symbol_name, ''), COALESCE(y.spell_symbol_name, ''), COALESCE(s.setup_cost, 0), COALESCE(y.skill_id, 0)
			 FROM setup_spell_symbols s JOIN spell_symbols y ON y.game_id = s.game_id AND y.id = s.spell_symbol_id WHERE s.game_id = ? ORDER BY y.spell_symbol_name`,
			func(c *Choice) []any { return []any{&c.SkillID} }),
		choices(&cat.Items,
			`SELECT i.id, COALESCE(i.item_name, ''), COALESCE(i.item_name_german, ''),
			        CASE WHEN COALESCE(i.money, 0) != 0 THEN COALESCE(i.money_value, 0) ELSE COALESCE(i.price, 0) END,
			        COALESCE(i.divisible, 0)
			 FROM setup_items s JOIN items i ON i.game_id = s.game_id AND i.id = s.item_id WHERE s.game_id = ? ORDER BY i.item_name`,
			func(c *Choice) []any { return []any{&c.Divisible} }),
		pairs(ctx, db, &cat.RaceSexes, `SELECT race_id, sex_id FROM setup_race_x_sexes WHERE game_id = ?`, gameID),
		pairs(ctx, db, &cat.RacePeoples, `SELECT race_id, people_id FROM setup_race_x_peoples WHERE game_id = ?`, gameID),
		pairs(ctx, db, &cat.ClassSocialClasses, `SELECT character_class_id, social_class_id FROM setup_character_class_x_social_classes WHERE game_id = ?`, gameID),
		skillRelations(ctx, db, cat,
			`SELECT character_class_id, skill_id, COALESCE(skill_class_relation_id, 0) FROM skill_x_character_classes WHERE game_id = ?`, gameID),
	}
	for _, err := range steps {
		if err != nil {
			return nil, err
		}
	}
	return cat, nil
}

func pairs(ctx context.Context, db DB, dst *[][2]int, query string, args ...any) error {
	*dst = make([][2]int, 0)
	return queryEach(ctx, db, query, args, func(rows *sql.Rows) error {
		var p [2]int
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			return err
		}
		*dst = append(*dst, p)
		return nil
	})
}

func skillRelations(ctx context.Context, db DB, cat *Catalog, query string, args ...any) error {
	return queryEach(ctx, db, query, args, func(rows *sql.Rows) error {
		var class, skill, relation int
		if err := rows.Scan(&class, &skill, &relation); err != nil {
			return err
		}
		if cat.SkillRelations[class] == nil {
			cat.SkillRelations[class] = make(map[int]int)
		}
		cat.SkillRelations[class][skill] = relation
		return nil
	})
}

// SaveRecalculatedCosts recomputes all setup costs for setupID and persists them.
func SaveRecalculatedCosts(ctx context.Context, db DB, setupID int64) (*PositionDraft, *Catalog, error) {
	pos, err := LoadDraft(ctx, db, setupID)
	if err != nil {
		return nil, nil, err
	}
	cat, err := LoadCatalog(ctx, db, pos.GameID)
	if err != nil {
		return nil, nil, err
	}
	RecalculatePositionCost(pos, cat, DefaultPricing())

	for _, c := range pos.Characters {
		if _, err := db.ExecContext(ctx, `UPDATE setup_characters SET setup_cost = ? WHERE id = ?`, c.SetupCost, c.ID); err != nil {
			return nil, nil, err
		}
	}
	for _, g := range pos.Groups {
		if _, err := db.ExecContext(ctx, `UPDATE setup_groups SET setup_cost = ? WHERE id = ?`, g.SetupCost, g.ID); err != nil {
			return nil, nil, err
		}
		for _, s := range g.SoldierUnits {
			if _, err := db.ExecContext(ctx, `UPDATE setup_soldier_units SET type_cost = ?, level_cost = ?, setup_cost = ? WHERE id = ?`, s.TypeCost, s.LevelCost, s.SetupCost, s.ID); err != nil {
				return nil, nil, err
			}
		}
	}
	for _, h := range pos.Habitations {
		if _, err := db.ExecContext(ctx, `UPDATE setup_habitations SET setup_cost = ? WHERE id = ?`, h.SetupCost, h.ID); err != nil {
			return nil, nil, err
		}
	}
	for _, e := range pos.Estates {
		if _, err := db.ExecContext(ctx, `UPDATE setup_estates SET setup_cost = ? WHERE id = ?`, e.SetupCost, e.ID); err != nil {
			return nil, nil, err
		}
	}
	for _, b := range pos.Buildings {
		if _, err := db.ExecContext(ctx, `UPDATE setup_buildings SET setup_cost = ? WHERE id = ?`, b.SetupCost, b.ID); err != nil {
			return nil, nil, err
		}
	}
	if _, err := db.ExecContext(ctx, `UPDATE setup_positions SET setup_points_used = ?, max_setup_points = ? WHERE id = ?`,
		pos.SetupPointsUsed, pos.MaxSetupPoints, pos.ID); err != nil {
		return nil, nil, err
	}
	return pos, cat, nil
}
