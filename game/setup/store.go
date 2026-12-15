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

// LoadDraft loads a complete PositionDraft and all of its child entities from the app DB.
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

	// Characters
	cRows, err := db.QueryContext(ctx,
		`SELECT id, setup_position_id, is_main, first_name, family_name, appellation,
		        use_first_name, use_family_name, use_appellation,
		        race_id, sex_id, age_phase_id, people_id, character_class_id, social_class_id,
		        faith_id, realm_id, class_level, strength, dexterity, constitution, intelligence,
		        charisma, willpower, perception, age, money, monthly_pay, divine_grace, setup_cost
		 FROM setup_characters WHERE setup_position_id = ? ORDER BY is_main DESC, id ASC`,
		setupID,
	)
	if err != nil {
		return nil, err
	}
	defer cRows.Close()
	pos.Characters = make([]CharacterDraft, 0)
	for cRows.Next() {
		var c CharacterDraft
		if err := cRows.Scan(&c.ID, &c.SetupPositionID, &c.IsMain, &c.FirstName, &c.FamilyName, &c.Appellation,
			&c.UseFirstName, &c.UseFamilyName, &c.UseAppellation,
			&c.RaceID, &c.SexID, &c.AgePhaseID, &c.PeopleID, &c.CharacterClassID, &c.SocialClassID,
			&c.FaithID, &c.RealmID, &c.ClassLevel, &c.Strength, &c.Dexterity, &c.Constitution, &c.Intelligence,
			&c.Charisma, &c.Willpower, &c.Perception, &c.Age, &c.Money, &c.MonthlyPay, &c.DivineGrace, &c.SetupCost); err != nil {
			return nil, err
		}
		pos.Characters = append(pos.Characters, c)
	}

	// Groups + soldier units
	gRows, err := db.QueryContext(ctx,
		`SELECT id, setup_position_id, name, name_german, setup_cost
		 FROM setup_groups WHERE setup_position_id = ? ORDER BY id ASC`,
		setupID,
	)
	if err != nil {
		return nil, err
	}
	defer gRows.Close()
	pos.Groups = make([]GroupDraft, 0)
	for gRows.Next() {
		var g GroupDraft
		if err := gRows.Scan(&g.ID, &g.SetupPositionID, &g.Name, &g.NameGerman, &g.SetupCost); err != nil {
			return nil, err
		}
		g.SoldierUnits = make([]SoldierUnitDraft, 0)
		pos.Groups = append(pos.Groups, g)
	}
	for i := range pos.Groups {
		sRows, err := db.QueryContext(ctx,
			`SELECT id, setup_group_id, soldier_type_id, experience_level_id, amount, type_cost, level_cost, setup_cost
			 FROM setup_soldier_units WHERE setup_group_id = ? ORDER BY id ASC`,
			pos.Groups[i].ID,
		)
		if err != nil {
			return nil, err
		}
		for sRows.Next() {
			var s SoldierUnitDraft
			if err := sRows.Scan(&s.ID, &s.SetupGroupID, &s.SoldierTypeID, &s.ExperienceLevelID, &s.Amount, &s.TypeCost, &s.LevelCost, &s.SetupCost); err != nil {
				sRows.Close()
				return nil, err
			}
			pos.Groups[i].SoldierUnits = append(pos.Groups[i].SoldierUnits, s)
		}
		sRows.Close()
	}

	// Habitations
	hRows, err := db.QueryContext(ctx,
		`SELECT id, setup_position_id, name, inhabitants, is_free_town, gives_up_legal_charter, has_wall, has_harbor, setup_cost
		 FROM setup_habitations WHERE setup_position_id = ? ORDER BY id ASC`,
		setupID,
	)
	if err != nil {
		return nil, err
	}
	defer hRows.Close()
	pos.Habitations = make([]HabitationDraft, 0)
	for hRows.Next() {
		var h HabitationDraft
		if err := hRows.Scan(&h.ID, &h.SetupPositionID, &h.Name, &h.Inhabitants, &h.IsFreeTown, &h.GivesUpLegalCharter, &h.HasWall, &h.HasHarbor, &h.SetupCost); err != nil {
			return nil, err
		}
		pos.Habitations = append(pos.Habitations, h)
	}

	// Estates
	eRows, err := db.QueryContext(ctx,
		`SELECT id, setup_position_id, name, tillage_type_id, special_produce_id, inhabitants, setup_cost
		 FROM setup_estates WHERE setup_position_id = ? ORDER BY id ASC`,
		setupID,
	)
	if err != nil {
		return nil, err
	}
	defer eRows.Close()
	pos.Estates = make([]EstateDraft, 0)
	for eRows.Next() {
		var e EstateDraft
		if err := eRows.Scan(&e.ID, &e.SetupPositionID, &e.Name, &e.TillageTypeID, &e.SpecialProduceID, &e.Inhabitants, &e.SetupCost); err != nil {
			return nil, err
		}
		pos.Estates = append(pos.Estates, e)
	}

	// Buildings
	bRows, err := db.QueryContext(ctx,
		`SELECT id, setup_position_id, name, name_german, building_type_id, setup_cost
		 FROM setup_buildings WHERE setup_position_id = ? ORDER BY id ASC`,
		setupID,
	)
	if err != nil {
		return nil, err
	}
	defer bRows.Close()
	pos.Buildings = make([]BuildingDraft, 0)
	for bRows.Next() {
		var b BuildingDraft
		if err := bRows.Scan(&b.ID, &b.SetupPositionID, &b.Name, &b.NameGerman, &b.BuildingTypeID, &b.SetupCost); err != nil {
			return nil, err
		}
		pos.Buildings = append(pos.Buildings, b)
	}

	return &pos, nil
}

// SaveRecalculatedCosts recomputes all setup costs for setupID and persists them.
func SaveRecalculatedCosts(ctx context.Context, db DB, setupID int64) (*PositionDraft, error) {
	pos, err := LoadDraft(ctx, db, setupID)
	if err != nil {
		return nil, err
	}
	pricing := DefaultPricing(pos.MaxSetupPoints)
	RecalculatePositionCost(pos, pricing)

	for _, c := range pos.Characters {
		if _, err := db.ExecContext(ctx, `UPDATE setup_characters SET setup_cost = ? WHERE id = ?`, c.SetupCost, c.ID); err != nil {
			return nil, err
		}
	}
	for _, g := range pos.Groups {
		if _, err := db.ExecContext(ctx, `UPDATE setup_groups SET setup_cost = ? WHERE id = ?`, g.SetupCost, g.ID); err != nil {
			return nil, err
		}
		for _, s := range g.SoldierUnits {
			if _, err := db.ExecContext(ctx, `UPDATE setup_soldier_units SET setup_cost = ? WHERE id = ?`, s.SetupCost, s.ID); err != nil {
				return nil, err
			}
		}
	}
	for _, h := range pos.Habitations {
		if _, err := db.ExecContext(ctx, `UPDATE setup_habitations SET setup_cost = ? WHERE id = ?`, h.SetupCost, h.ID); err != nil {
			return nil, err
		}
	}
	for _, e := range pos.Estates {
		if _, err := db.ExecContext(ctx, `UPDATE setup_estates SET setup_cost = ? WHERE id = ?`, e.SetupCost, e.ID); err != nil {
			return nil, err
		}
	}
	for _, b := range pos.Buildings {
		if _, err := db.ExecContext(ctx, `UPDATE setup_buildings SET setup_cost = ? WHERE id = ?`, b.SetupCost, b.ID); err != nil {
			return nil, err
		}
	}
	if _, err := db.ExecContext(ctx, `UPDATE setup_positions SET setup_points_used = ? WHERE id = ?`, pos.SetupPointsUsed, pos.ID); err != nil {
		return nil, err
	}
	return pos, nil
}

// LoadFromLegacySetupSQLite loads a real player setup position from data/myr_setup.sqlite
// (from item 1.4) into a PositionDraft for verification against the ported rules.
func LoadFromLegacySetupSQLite(ctx context.Context, legacyDB DB, positionID int64) (*PositionDraft, error) {
	var pos PositionDraft
	var mainCharID sql.NullInt64
	err := legacyDB.QueryRowContext(ctx,
		`SELECT p.id_position, COALESCE(p.fi_game, 10), COALESCE(p.fi_account, 0),
		        COALESCE(p.ds_position_name, ''), COALESCE(p.ds_position_name_german, ''),
		        COALESCE(p.db_alternative_language, 0) != 0, COALESCE(p.db_submitted, 0) != 0,
		        COALESCE(p.dn_setup_points_used, 0), COALESCE(g.dn_setup_points, 100),
		        p.fi_main_character
		 FROM tkey_stp_play_position p
		 LEFT JOIN tkey_stp_conf_game g ON g.id_game = p.fi_game
		 WHERE p.id_position = ?`,
		positionID,
	).Scan(&pos.ID, &pos.GameID, &pos.AccountID, &pos.Name, &pos.NameGerman,
		&pos.AlternativeLanguage, &pos.Submitted, &pos.SetupPointsUsed, &pos.MaxSetupPoints, &mainCharID)
	if err != nil {
		return nil, fmt.Errorf("load legacy setup position #%d: %w", positionID, err)
	}

	// Report formats
	fRows, err := legacyDB.QueryContext(ctx,
		`SELECT CAST(fi_file_format AS TEXT) FROM trel_stp_play_position_x_file_format WHERE fi_position = ?`,
		positionID,
	)
	if err == nil {
		for fRows.Next() {
			var f string
			if err := fRows.Scan(&f); err == nil {
				pos.ReportFormats = append(pos.ReportFormats, f)
			}
		}
		fRows.Close()
	}

	if !mainCharID.Valid || mainCharID.Int64 == 0 {
		return &pos, nil
	}
	mainID := mainCharID.Int64

	// Characters
	cRows, err := legacyDB.QueryContext(ctx,
		`SELECT id_character, COALESCE(ds_first_name, ''), COALESCE(ds_family_name, ''), COALESCE(ds_appellation, ''),
		        COALESCE(db_use_first_name, 0) != 0, COALESCE(db_use_family_name, 0) != 0, COALESCE(db_use_appellation_in_name, 0) != 0,
		        COALESCE(fi_race, 0), COALESCE(fi_sex, 0), COALESCE(fi_age_phase, 0),
		        COALESCE(fi_people, 0), COALESCE(fi_character_class, 0), COALESCE(fi_social_class, 0),
		        COALESCE(fi_faith, 0), COALESCE(fi_origin_region, 0), CAST(COALESCE(dn_class_level, 1) AS INTEGER),
		        COALESCE(dn_setup_cost, 0)
		 FROM tkey_stp_play_character
		 WHERE id_character = ? OR fi_controlling_character = ?
		 ORDER BY id_character ASC`,
		mainID, mainID,
	)
	if err != nil {
		return nil, fmt.Errorf("query legacy setup characters for position #%d: %w", positionID, err)
	}
	for cRows.Next() {
		var c CharacterDraft
		if err := cRows.Scan(&c.ID, &c.FirstName, &c.FamilyName, &c.Appellation,
			&c.UseFirstName, &c.UseFamilyName, &c.UseAppellation,
			&c.RaceID, &c.SexID, &c.AgePhaseID,
			&c.PeopleID, &c.CharacterClassID, &c.SocialClassID,
			&c.FaithID, &c.RealmID, &c.ClassLevel, &c.SetupCost); err != nil {
			cRows.Close()
			return nil, fmt.Errorf("scan legacy setup character: %w", err)
		}
		c.IsMain = (c.ID == mainID)
		c.FirstName = strings.TrimSpace(c.FirstName)
		c.FamilyName = strings.TrimSpace(c.FamilyName)
		c.Appellation = strings.TrimSpace(c.Appellation)
		pos.Characters = append(pos.Characters, c)
	}
	cRows.Close()

	// Groups
	gRows, err := legacyDB.QueryContext(ctx,
		`SELECT id_group, COALESCE(ds_group_name, ''), COALESCE(ds_group_name_german, ''), COALESCE(dn_setup_cost, 0)
		 FROM tkey_stp_play_group WHERE fi_leading_character = ?`,
		mainID,
	)
	if err == nil {
		for gRows.Next() {
			var g GroupDraft
			if err := gRows.Scan(&g.ID, &g.Name, &g.NameGerman, &g.SetupCost); err == nil {
				pos.Groups = append(pos.Groups, g)
			}
		}
		gRows.Close()
	}

	// Habitations
	hRows, err := legacyDB.QueryContext(ctx,
		`SELECT id_habitation, COALESCE(ds_habitation_name, ''), COALESCE(dl_inhabitants, 0),
		        COALESCE(db_habitation_is_free_town, 0) != 0, COALESCE(db_habitation_gives_up_legal_charter, 0) != 0,
		        COALESCE(db_has_wall, 0) != 0, COALESCE(db_has_harbor, 0) != 0, COALESCE(dn_setup_cost, 0)
		 FROM tkey_stp_play_habitation WHERE fi_current_ruling_character = ?`,
		mainID,
	)
	if err == nil {
		for hRows.Next() {
			var h HabitationDraft
			if err := hRows.Scan(&h.ID, &h.Name, &h.Inhabitants, &h.IsFreeTown, &h.GivesUpLegalCharter, &h.HasWall, &h.HasHarbor, &h.SetupCost); err == nil {
				pos.Habitations = append(pos.Habitations, h)
			}
		}
		hRows.Close()
	}

	// Estates
	eRows, err := legacyDB.QueryContext(ctx,
		`SELECT id_estate, COALESCE(ds_estate_name, ''), COALESCE(fi_tillage_type, 0),
		        COALESCE(fi_special_produce, 0), COALESCE(dl_inhabitants, 0), COALESCE(dn_setup_cost, 0)
		 FROM tkey_stp_play_estate WHERE fi_current_ruling_character = ?`,
		mainID,
	)
	if err == nil {
		for eRows.Next() {
			var e EstateDraft
			if err := eRows.Scan(&e.ID, &e.Name, &e.TillageTypeID, &e.SpecialProduceID, &e.Inhabitants, &e.SetupCost); err == nil {
				pos.Estates = append(pos.Estates, e)
			}
		}
		eRows.Close()
	}

	// Buildings
	bRows, err := legacyDB.QueryContext(ctx,
		`SELECT id_building, COALESCE(ds_building_name, ''), COALESCE(ds_building_name_german, ''), COALESCE(fi_building_type, 0)
		 FROM tkey_stp_play_building WHERE fi_personal_possession = ?`,
		mainID,
	)
	if err == nil {
		for bRows.Next() {
			var b BuildingDraft
			if err := bRows.Scan(&b.ID, &b.Name, &b.NameGerman, &b.BuildingTypeID); err == nil {
				pos.Buildings = append(pos.Buildings, b)
			}
		}
		bRows.Close()
	}

	return &pos, nil
}
