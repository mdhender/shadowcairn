package setup

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// LoadLegacyCatalog loads what a game offered in the 2003–2006 Setup System
// from data/myr_setup.sqlite, to check the ported rules against real positions.
func LoadLegacyCatalog(ctx context.Context, legacyDB DB, gameID int64) (*Catalog, error) {
	cat := &Catalog{
		RaceStandards:  make(map[int]map[string]float64),
		SkillRelations: make(map[int]map[int]int),
	}
	g := []any{gameID}
	choices := func(dst *[]Choice, query string, extra func(*Choice) []any) error {
		return queryEach(ctx, legacyDB, query, g, func(rows *sql.Rows) error {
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

	attrCols := make([]string, len(AttributeNames))
	for i, name := range AttributeNames {
		attrCols[i] = "COALESCE(dn_" + name + ", 0)"
	}
	err := queryEach(ctx, legacyDB,
		`SELECT id_race, COALESCE(ds_race_name, ''), COALESCE(ds_race_name_german, ''), COALESCE(dn_setup_cost, 0), COALESCE(dn_morality, 0), `+
			strings.Join(attrCols, ", ")+` FROM tkey_stp_conf_race WHERE fi_game = ?`,
		g, func(rows *sql.Rows) error {
			var c Choice
			var morality float64
			vals := make([]float64, len(AttributeNames))
			dest := []any{&c.ID, &c.Name, &c.NameGerman, &c.Cost, &morality}
			for i := range vals {
				dest = append(dest, &vals[i])
			}
			if err := rows.Scan(dest...); err != nil {
				return err
			}
			std := map[string]float64{AttributeMorality: morality}
			for i, name := range AttributeNames {
				std[name] = vals[i]
			}
			cat.Races = append(cat.Races, c)
			cat.RaceStandards[c.ID] = std
			return nil
		})
	if err != nil {
		return nil, err
	}

	steps := []error{
		choices(&cat.SoldierTypes, `SELECT id_soldier_type, ds_soldier_type_name, COALESCE(ds_soldier_type_name_german, ''), dn_setup_cost, fi_race, COALESCE(fi_people_restriction, 0)
			FROM tkey_stp_conf_soldier_type WHERE fi_game = ?`, func(c *Choice) []any { return []any{&c.RaceID, &c.PeopleRestrictionID} }),
		choices(&cat.ExperienceLevels, `SELECT id_soldier_experience_level, ds_soldier_experience_level_name, COALESCE(ds_soldier_experience_level_name_german, ''), dn_setup_cost
			FROM tfix_stp_conf_soldier_experience_level WHERE fi_game = ?`, nil),
		choices(&cat.AgePhases, `SELECT id_age_phase, COALESCE(ds_age_phase_name, ''), COALESCE(ds_age_phase_name_german, ''), COALESCE(dn_setup_cost, 0)
			FROM tfix_stp_conf_age_phase WHERE fi_game = ?`, nil),
		choices(&cat.Peoples, `SELECT id_people, COALESCE(ds_people_name, ''), COALESCE(ds_people_name_german, ''), COALESCE(dn_setup_cost, 0), COALESCE(fi_language, 0)
			FROM tkey_stp_conf_people WHERE fi_game = ?`, func(c *Choice) []any { return []any{&c.LanguageID} }),
		choices(&cat.CharacterClasses, `SELECT id_character_class, COALESCE(ds_character_class_name, ''), COALESCE(ds_character_class_name_german, ''), COALESCE(dn_setup_cost, 0),
			LOWER(COALESCE(ds_character_class_name, '')) LIKE '%priest%'
			FROM tfix_stp_conf_character_class WHERE fi_game = ?`, func(c *Choice) []any { return []any{&c.Priest} }),
		choices(&cat.SocialClasses, `SELECT id_social_class, COALESCE(ds_social_class_general_name, ''), COALESCE(ds_social_class_general_name_german, ''), COALESCE(dn_setup_cost, 0)
			FROM tfix_stp_conf_social_class WHERE fi_game = ?`, nil),
		choices(&cat.Faiths, `SELECT id_faith, COALESCE(ds_faith_name, ''), COALESCE(ds_faith_name_german, ''), COALESCE(dn_setup_cost, 0)
			FROM tkey_stp_conf_faith WHERE fi_game = ?`, nil),
		choices(&cat.Skills, `SELECT id_skill, COALESCE(ds_skill_name, ''), COALESCE(ds_skill_name_german, ''), 0, COALESCE(db_literacy_needed, 0) != 0
			FROM tfix_stp_conf_skill WHERE fi_game = ?`, func(c *Choice) []any { return []any{&c.LiteracyNeeded} }),
		choices(&cat.Traits, `SELECT id_character_trait, COALESCE(ds_character_trait_name, ''), COALESCE(ds_character_trait_name_german, ''), COALESCE(dn_setup_cost, 0), COALESCE(fi_opposite_trait, 0)
			FROM tfix_stp_conf_character_trait WHERE fi_game = ?`, func(c *Choice) []any { return []any{&c.OppositeID} }),
		choices(&cat.Languages, `SELECT id_language, COALESCE(ds_language_name, ''), COALESCE(ds_language_name_german, ''), 0
			FROM tkey_stp_conf_language WHERE fi_game = ?`, nil),
		choices(&cat.SpellSymbols, `SELECT id_spell_symbol, COALESCE(ds_spell_symbol_name, ''), COALESCE(ds_spell_symbol_name, ''), COALESCE(dn_setup_cost, 0), COALESCE(fi_skill, 0)
			FROM tkey_stp_conf_spell_symbol WHERE fi_game = ?`, func(c *Choice) []any { return []any{&c.SkillID} }),
		choices(&cat.Items, `SELECT id_item, COALESCE(ds_item_name, ''), COALESCE(ds_item_name_german, ''), COALESCE(dn_price, 0), COALESCE(db_divisible, 0) != 0
			FROM tkey_stp_conf_item WHERE fi_game = ?`, func(c *Choice) []any { return []any{&c.Divisible} }),
		pairs(ctx, legacyDB, &cat.RaceSexes, `SELECT fi_race, fi_sex FROM trel_stp_conf_race_x_sex WHERE fi_game = ?`, gameID),
		pairs(ctx, legacyDB, &cat.RacePeoples, `SELECT fi_race, fi_people FROM trel_stp_conf_race_x_people WHERE fi_game = ?`, gameID),
		pairs(ctx, legacyDB, &cat.ClassSocialClasses, `SELECT fi_character_class, fi_social_class FROM trel_stp_conf_character_class_x_social_class WHERE fi_game = ?`, gameID),
		skillRelations(ctx, legacyDB, cat, `SELECT fi_character_class, fi_skill, COALESCE(fi_skill_class_relation, 0)
			FROM trel_stp_conf_skill_x_character_class WHERE fi_game = ?`, gameID),
	}
	for _, err := range steps {
		if err != nil {
			return nil, err
		}
	}
	return cat, nil
}

// LoadFromLegacySetupSQLite loads a real player setup position from
// data/myr_setup.sqlite into a PositionDraft, with the setup costs the
// legacy app stored, for verification against the ported rules.
func LoadFromLegacySetupSQLite(ctx context.Context, legacyDB DB, positionID int64) (*PositionDraft, error) {
	var pos PositionDraft
	var mainCharID sql.NullInt64
	var setupPoints, progression float64
	var scenarioStart, nextEntry int64
	err := legacyDB.QueryRowContext(ctx,
		`SELECT p.id_position, COALESCE(p.fi_game, 10), COALESCE(p.fi_account, 0),
		        COALESCE(p.ds_position_name, ''), COALESCE(p.ds_position_name_german, ''),
		        COALESCE(p.db_alternative_language, 0) != 0, COALESCE(p.db_submitted, 0) != 0,
		        COALESCE(p.dn_setup_points_used, 0), COALESCE(g.dn_setup_points, 100),
		        COALESCE(g.dl_scenario_date_start, 0), COALESCE(g.dl_next_entry_date_new_positions, 0),
		        COALESCE(g.dn_setup_point_progression, 0), p.fi_main_character
		 FROM tkey_stp_play_position p
		 LEFT JOIN tkey_stp_conf_game g ON g.id_game = p.fi_game
		 WHERE p.id_position = ?`,
		positionID,
	).Scan(&pos.ID, &pos.GameID, &pos.AccountID, &pos.Name, &pos.NameGerman,
		&pos.AlternativeLanguage, &pos.Submitted, &pos.SetupPointsUsed, &setupPoints,
		&scenarioStart, &nextEntry, &progression, &mainCharID)
	if err != nil {
		return nil, fmt.Errorf("load legacy setup position #%d: %w", positionID, err)
	}
	pos.MaxSetupPoints = MaxSetupPoints(setupPoints, scenarioStart, nextEntry, progression)

	err = queryEach(ctx, legacyDB,
		`SELECT CAST(fi_file_format AS TEXT) FROM trel_stp_play_position_x_file_format WHERE fi_position = ?`,
		[]any{positionID}, func(rows *sql.Rows) error {
			var f string
			if err := rows.Scan(&f); err != nil {
				return err
			}
			pos.ReportFormats = append(pos.ReportFormats, f)
			return nil
		})
	if err != nil {
		return nil, err
	}

	if !mainCharID.Valid || mainCharID.Int64 == 0 {
		return &pos, nil
	}
	mainID := mainCharID.Int64

	attrCols := make([]string, len(AttributeNames))
	for i, name := range AttributeNames {
		attrCols[i] = "COALESCE(dn_" + name + ", 0)"
	}
	err = queryEach(ctx, legacyDB,
		`SELECT id_character, COALESCE(ds_first_name, ''), COALESCE(ds_family_name, ''), COALESCE(ds_appellation, ''),
		        COALESCE(db_use_first_name, 0) != 0, COALESCE(db_use_family_name, 0) != 0, COALESCE(db_use_appellation_in_name, 0) != 0,
		        COALESCE(fi_race, 0), COALESCE(fi_sex, 0), COALESCE(fi_age_phase, 0),
		        COALESCE(fi_people, 0), COALESCE(fi_character_class, 0), COALESCE(fi_social_class, 0),
		        COALESCE(fi_faith, 0), COALESCE(db_fanatic, 0) != 0, COALESCE(fi_origin_region, 0), COALESCE(dn_class_level, 0),
		        COALESCE(dn_morality, 0), COALESCE(dn_monthly_pay, 0), COALESCE(dd_divine_grace, 0), COALESCE(dn_setup_cost, 0), `+
			strings.Join(attrCols, ", ")+`
		 FROM tkey_stp_play_character
		 WHERE id_character = ? OR fi_controlling_character = ?
		 ORDER BY id_character ASC`,
		[]any{mainID, mainID}, func(rows *sql.Rows) error {
			c := CharacterDraft{Attributes: make(map[string]float64, len(AttributeNames))}
			vals := make([]float64, len(AttributeNames))
			dest := []any{&c.ID, &c.FirstName, &c.FamilyName, &c.Appellation,
				&c.UseFirstName, &c.UseFamilyName, &c.UseAppellation,
				&c.RaceID, &c.SexID, &c.AgePhaseID,
				&c.PeopleID, &c.CharacterClassID, &c.SocialClassID,
				&c.FaithID, &c.Fanatic, &c.RealmID, &c.ClassLevel,
				&c.Morality, &c.MonthlyPay, &c.DivineGrace, &c.SetupCost}
			for i := range vals {
				dest = append(dest, &vals[i])
			}
			if err := rows.Scan(dest...); err != nil {
				return fmt.Errorf("scan legacy setup character: %w", err)
			}
			for i, name := range AttributeNames {
				c.Attributes[name] = vals[i]
			}
			c.IsMain = c.ID == mainID
			c.FirstName = strings.TrimSpace(c.FirstName)
			c.FamilyName = strings.TrimSpace(c.FamilyName)
			c.Appellation = strings.TrimSpace(c.Appellation)
			pos.Characters = append(pos.Characters, c)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("query legacy setup characters for position #%d: %w", positionID, err)
	}
	for i := range pos.Characters {
		if err := loadLegacyCharacterChoices(ctx, legacyDB, &pos.Characters[i]); err != nil {
			return nil, err
		}
	}

	err = queryEach(ctx, legacyDB,
		`SELECT g.id_group, COALESCE(g.ds_group_name, ''), COALESCE(g.ds_group_name_german, ''), COALESCE(g.dn_setup_cost, 0),
		        COALESCE((SELECT SUM(x.dd_amount * i.dn_price) FROM trel_stp_play_group_x_item x
		                  JOIN tkey_stp_conf_item i ON i.id_item = x.fi_item AND i.fi_game = ?
		                  WHERE x.fi_group = g.id_group AND x.dd_amount IS NOT NULL), 0)
		 FROM tkey_stp_play_group g WHERE g.fi_leading_character = ?`,
		[]any{pos.GameID, mainID}, func(rows *sql.Rows) error {
			var g GroupDraft
			var itemsPrice float64
			if err := rows.Scan(&g.ID, &g.Name, &g.NameGerman, &g.SetupCost, &itemsPrice); err != nil {
				return err
			}
			g.ItemsCost = itemsPrice * DefaultPricing().MoneyCost
			pos.Groups = append(pos.Groups, g)
			return nil
		})
	if err != nil {
		return nil, err
	}
	for i := range pos.Groups {
		g := &pos.Groups[i]
		err := queryEach(ctx, legacyDB,
			`SELECT u.id_soldier_unit, COALESCE(u.fi_soldier_type, 0), COALESCE(u.fi_experience_level, 0), COALESCE(u.dl_amount, 0),
			        COALESCE(t.dn_setup_cost, 0), COALESCE(l.dn_setup_cost, 0)
			 FROM tkey_stp_play_soldier_unit u
			 LEFT JOIN tkey_stp_conf_soldier_type t ON t.id_soldier_type = u.fi_soldier_type AND t.fi_game = ?
			 LEFT JOIN tfix_stp_conf_soldier_experience_level l ON l.id_soldier_experience_level = u.fi_experience_level AND l.fi_game = ?
			 WHERE u.fi_group = ?`,
			[]any{pos.GameID, pos.GameID, g.ID}, func(rows *sql.Rows) error {
				s := SoldierUnitDraft{SetupGroupID: g.ID}
				if err := rows.Scan(&s.ID, &s.SoldierTypeID, &s.ExperienceLevelID, &s.Amount, &s.TypeCost, &s.LevelCost); err != nil {
					return err
				}
				g.SoldierUnits = append(g.SoldierUnits, s)
				return nil
			})
		if err != nil {
			return nil, err
		}
	}

	err = queryEach(ctx, legacyDB,
		`SELECT id_habitation, COALESCE(ds_habitation_name, ''), COALESCE(dl_inhabitants, 0),
		        COALESCE(db_habitation_is_free_town, 0) != 0, COALESCE(db_habitation_gives_up_legal_charter, 0) != 0,
		        COALESCE(db_has_wall, 0) != 0, COALESCE(db_has_harbor, 0) != 0, COALESCE(dn_setup_cost, 0)
		 FROM tkey_stp_play_habitation WHERE fi_current_ruling_character = ?`,
		[]any{mainID}, func(rows *sql.Rows) error {
			var h HabitationDraft
			if err := rows.Scan(&h.ID, &h.Name, &h.Inhabitants, &h.IsFreeTown, &h.GivesUpLegalCharter, &h.HasWall, &h.HasHarbor, &h.SetupCost); err != nil {
				return err
			}
			pos.Habitations = append(pos.Habitations, h)
			return nil
		})
	if err != nil {
		return nil, err
	}

	err = queryEach(ctx, legacyDB,
		`SELECT id_estate, COALESCE(ds_estate_name, ''), COALESCE(fi_tillage_type, 0),
		        COALESCE(fi_special_produce, 0), COALESCE(dl_inhabitants, 0), COALESCE(dn_setup_cost, 0)
		 FROM tkey_stp_play_estate WHERE fi_current_ruling_character = ?`,
		[]any{mainID}, func(rows *sql.Rows) error {
			var e EstateDraft
			if err := rows.Scan(&e.ID, &e.Name, &e.TillageTypeID, &e.SpecialProduceID, &e.Inhabitants, &e.SetupCost); err != nil {
				return err
			}
			pos.Estates = append(pos.Estates, e)
			return nil
		})
	if err != nil {
		return nil, err
	}

	err = queryEach(ctx, legacyDB,
		`SELECT b.id_building, COALESCE(b.ds_building_name, ''), COALESCE(b.ds_building_name_german, ''), COALESCE(b.fi_building_type, 0),
		        COALESCE(t.dn_setup_cost, 0)
		 FROM tkey_stp_play_building b
		 LEFT JOIN tfix_stp_conf_building_type t ON t.id_building_type = b.fi_building_type AND t.fi_game = ?
		 WHERE b.fi_personal_possession = ?`,
		[]any{pos.GameID, mainID}, func(rows *sql.Rows) error {
			var b BuildingDraft
			if err := rows.Scan(&b.ID, &b.Name, &b.NameGerman, &b.BuildingTypeID, &b.SetupCost); err != nil {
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

func loadLegacyCharacterChoices(ctx context.Context, legacyDB DB, c *CharacterDraft) error {
	args := []any{c.ID}
	steps := []struct {
		query string
		scan  func(*sql.Rows) error
	}{
		{`SELECT fi_skill, COALESCE(dn_effective_skill_level, 1), COALESCE(db_granted_by_class_level, 0) != 0
		  FROM trel_stp_play_character_x_skill WHERE fi_character = ?`, func(rows *sql.Rows) error {
			var s CharacterSkill
			if err := rows.Scan(&s.SkillID, &s.Level, &s.GrantedByClassLevel); err != nil {
				return err
			}
			c.Skills = append(c.Skills, s)
			return nil
		}},
		{`SELECT fi_character_trait FROM trel_stp_play_character_x_character_trait WHERE fi_character = ?`, func(rows *sql.Rows) error {
			var t CharacterTrait
			if err := rows.Scan(&t.TraitID); err != nil {
				return err
			}
			c.Traits = append(c.Traits, t)
			return nil
		}},
		{`SELECT fi_language, COALESCE(db_fluent, 0) != 0 FROM trel_stp_play_character_x_language WHERE fi_character = ?`, func(rows *sql.Rows) error {
			var l CharacterLanguage
			if err := rows.Scan(&l.LanguageID, &l.Fluent); err != nil {
				return err
			}
			c.Languages = append(c.Languages, l)
			return nil
		}},
		{`SELECT fi_spell_symbol FROM trel_stp_play_character_x_spell_symbol WHERE fi_character = ?`, func(rows *sql.Rows) error {
			var s CharacterSpellSymbol
			if err := rows.Scan(&s.SpellSymbolID); err != nil {
				return err
			}
			c.SpellSymbols = append(c.SpellSymbols, s)
			return nil
		}},
		{`SELECT fi_item, COALESCE(dd_amount, 0) FROM trel_stp_play_character_x_item WHERE fi_character = ?`, func(rows *sql.Rows) error {
			var it CharacterItem
			if err := rows.Scan(&it.ItemID, &it.Amount); err != nil {
				return err
			}
			c.Items = append(c.Items, it)
			return nil
		}},
	}
	for _, step := range steps {
		if err := queryEach(ctx, legacyDB, step.query, args, step.scan); err != nil {
			return err
		}
	}
	return nil
}
