package setup

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/game/random"
)

var ErrPositionLimit = errors.New("player already has a position in this game")

// DownloadResult summarizes the live game entities created when importing a
// submitted setup position into a game (morg_download_setups.Download_Setups).
type DownloadResult struct {
	SetupID            int64
	GameID             int64
	PositionID         int64
	MainCharacterID    int64
	CharactersImported int
	GroupsImported     int
	SoldierUnits       int
	Habitations        int
	Estates            int
	Buildings          int
}

// DownloadPosition imports a single submitted setup position into its target
// game as live characters, groups, soldier units, habitations, estates, and buildings.
func DownloadPosition(ctx context.Context, conn *db.DB, setupID int64, now time.Time) (DownloadResult, error) {
	// A partial live position would consume the player's only slot on retry.
	db, err := conn.Begin(ctx)
	if err != nil {
		return DownloadResult{}, err
	}
	defer db.Rollback(ctx)

	if now.IsZero() {
		now = time.Now().UTC()
	}
	draft, err := LoadDraft(ctx, db, setupID)
	if err != nil {
		return DownloadResult{}, err
	}
	if !draft.Submitted {
		return DownloadResult{}, fmt.Errorf("setup position #%d is not submitted", setupID)
	}
	if draft.Downloaded {
		return DownloadResult{}, fmt.Errorf("setup position #%d has already been downloaded", setupID)
	}
	cat, err := LoadCatalog(ctx, db, draft.GameID)
	if err != nil {
		return DownloadResult{}, err
	}
	RecalculatePositionCost(draft, cat, DefaultPricing())
	checks := CheckPosition(draft, cat, DefaultPricing())
	if HasErrors(checks) {
		return DownloadResult{}, fmt.Errorf("setup position #%d failed validation checks", setupID)
	}

	gameID := draft.GameID
	posID, err := NextFreeID(ctx, db, "positions", gameID, 1)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("allocate position id: %w", err)
	}

	// Pick a starting location in the game (first habitation or map 1, 1/1).
	var startMapID, startX, startY, startHabID int64 = 1, 1, 1, 0
	err = db.QueryRowContext(ctx,
		`SELECT COALESCE(map_id, 1), COALESCE(x_coord_id, 1), COALESCE(y_coord_id, 1), id
		 FROM habitations WHERE game_id = ? ORDER BY id ASC LIMIT 1`,
		gameID,
	).Scan(&startMapID, &startX, &startY, &startHabID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return DownloadResult{}, fmt.Errorf("load starting habitation: %w", err)
	}

	nowStr := now.UTC().Format("2006-01-02 15:04:05")
	// Check the owner, not the administrator running the import. Older submissions
	// can predate the draft limit, so reserve the live position in one statement.
	insert, err := db.ExecContext(ctx,
		`INSERT INTO positions (id, game_id, account_id, name, name_german, alternative_language, submitted, created_at, updated_at)
		 SELECT ?, ?, ?, ?, ?, ?, 1, ?, ?
		 WHERE EXISTS (SELECT 1 FROM accounts WHERE id = ? AND is_admin = 1)
		    OR NOT EXISTS (SELECT 1 FROM positions WHERE game_id = ? AND account_id = ?)`,
		posID, gameID, draft.AccountID, draft.Name, draft.NameGerman, draft.AlternativeLanguage, nowStr, nowStr,
		draft.AccountID, gameID, draft.AccountID,
	)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("insert live position: %w", err)
	}
	if n, err := insert.RowsAffected(); err != nil {
		return DownloadResult{}, err
	} else if n == 0 {
		return DownloadResult{}, fmt.Errorf("setup #%d: %w", setupID, ErrPositionLimit)
	}

	res := DownloadResult{
		SetupID:    setupID,
		GameID:     gameID,
		PositionID: posID,
	}

	// 1. Characters (main character first so followers can reference controlling_character_id).
	for _, c := range draft.Characters {
		charID, err := NextFreeID(ctx, db, "characters", gameID, 1000)
		if err != nil {
			return res, fmt.Errorf("allocate character id: %w", err)
		}
		displayName := c.DisplayName()
		var ctrlID any
		if c.IsMain || res.MainCharacterID == 0 {
			res.MainCharacterID = charID
		} else {
			ctrlID = res.MainCharacterID
		}
		var habVal any
		if startHabID > 0 {
			habVal = startHabID
		}
		age, err := startingAge(ctx, db, gameID, c)
		if err != nil {
			return res, fmt.Errorf("generate age for %q: %w", displayName, err)
		}
		// Download_Character copies saveRace's standard weight. The PHP
		// calculateWeight preview never writes its estimate to the setup.
		weight := cat.RaceStandards[c.RaceID]["weight"]
		if _, err := db.ExecContext(ctx,
			`INSERT INTO characters (
				game_id, id, controlling_character_id, ordering_game_position,
				first_name, family_name, appellation, name_presented, name_presented_german,
				race_id, sex_id, people_id, character_class_id, social_class_id,
				faith_id, fanatic, class_level, morality, `+strings.Join(AttributeNames, ", ")+`,
				age, body_age, weight, monthly_pay, divine_grace,
				current_health, current_freshness, time_left,
				body_map_id, body_x_coord_id, body_y_coord_id, habitation_id
			) VALUES (`+strings.Repeat("?, ", 36)+`?, 1.0, 1.0, 1.0, ?, ?, ?, ?)`,
			append(append([]any{gameID, charID, ctrlID, posID,
				c.FirstName, c.FamilyName, c.Appellation, displayName, displayName,
				c.RaceID, c.SexID, c.PeopleID, c.CharacterClassID, c.SocialClassID,
				c.FaithID, c.Fanatic, c.ClassLevel, c.Morality},
				attributeValues(c)...),
				age, age, weight, c.MonthlyPay, c.DivineGrace,
				startMapID, startX, startY, habVal)...,
		); err != nil {
			return res, fmt.Errorf("insert live character %q: %w", displayName, err)
		}
		if err := downloadCharacterChoices(ctx, db, gameID, charID, c, cat.NativeLanguage(c.PeopleID)); err != nil {
			return res, fmt.Errorf("copy choices of live character %q: %w", displayName, err)
		}
		res.CharactersImported++
	}

	if res.MainCharacterID > 0 {
		if _, err := db.ExecContext(ctx,
			`UPDATE positions SET main_character_id = ? WHERE game_id = ? AND id = ?`,
			res.MainCharacterID, gameID, posID,
		); err != nil {
			return res, fmt.Errorf("set position main_character_id: %w", err)
		}
	}

	// 2. Groups and Soldier Units.
	for _, g := range draft.Groups {
		groupID, err := NextFreeID(ctx, db, "groups", gameID, 1000)
		if err != nil {
			return res, fmt.Errorf("allocate group id: %w", err)
		}
		gNameDE := g.NameGerman
		if gNameDE == "" {
			gNameDE = g.Name
		}
		var habVal any
		if startHabID > 0 {
			habVal = startHabID
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO groups (game_id, id, leading_character_id, group_name, group_name_german, map_id, x_coord_id, y_coord_id, habitation_id)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			gameID, groupID, res.MainCharacterID, g.Name, gNameDE, startMapID, startX, startY, habVal,
		); err != nil {
			return res, fmt.Errorf("insert live group %q: %w", g.Name, err)
		}
		res.GroupsImported++

		for _, u := range g.SoldierUnits {
			unitID, err := NextFreeID(ctx, db, "soldier_units", gameID, 1000)
			if err != nil {
				return res, fmt.Errorf("allocate soldier unit id: %w", err)
			}
			if _, err := db.ExecContext(ctx,
				`INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, owning_character_id, amount, experience_level, experience_points, freshness, unwounded, daily_pay, payments_made)
				 VALUES (?, ?, ?, ?, ?, ?, ?, 0, 1.0, 1.0, 0.5, 0)`,
				gameID, unitID, groupID, u.SoldierTypeID, res.MainCharacterID, u.Amount, float64(u.ExperienceLevelID),
			); err != nil {
				return res, fmt.Errorf("insert live soldier unit: %w", err)
			}
			res.SoldierUnits++
		}
	}

	// 3. Habitations.
	for _, h := range draft.Habitations {
		habID, err := NextFreeID(ctx, db, "habitations", gameID, 100)
		if err != nil {
			return res, fmt.Errorf("allocate habitation id: %w", err)
		}
		size := HabitationCalcSize(h.Inhabitants)
		wallLen := 0.0
		towers := 0
		if h.HasWall {
			wallLen = HabitationCalcWallLength(size)
			towers = HabitationCalcNoOfTowers(wallLen)
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO habitations (game_id, id, habitation_name, creation_origin_id, map_id, x_coord_id, y_coord_id, current_ruler_id, size, wall_length, number_of_towers)
			 VALUES (?, ?, ?, 2, ?, ?, ?, ?, ?, ?, ?)`,
			gameID, habID, h.Name, startMapID, startX, startY, res.MainCharacterID, size, wallLen, towers,
		); err != nil {
			return res, fmt.Errorf("insert live habitation %q: %w", h.Name, err)
		}
		res.Habitations++
	}

	// 4. Estates.
	for _, e := range draft.Estates {
		estateID, err := NextFreeID(ctx, db, "estates", gameID, 100)
		if err != nil {
			return res, fmt.Errorf("allocate estate id: %w", err)
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO estates (game_id, id, creation_origin_id, map_id, x_coord_id, y_coord_id, current_ruler_id, estate_name, tillage_type_id, special_produce_id, size, number_of_villages)
			 VALUES (?, ?, 2, ?, ?, ?, ?, ?, ?, ?, 10.0, 1)`,
			gameID, estateID, startMapID, startX, startY, res.MainCharacterID, e.Name, e.TillageTypeID, e.SpecialProduceID,
		); err != nil {
			return res, fmt.Errorf("insert live estate %q: %w", e.Name, err)
		}
		res.Estates++
	}

	// 5. Buildings.
	for _, b := range draft.Buildings {
		bldgID, err := NextFreeID(ctx, db, "buildings", gameID, 1000)
		if err != nil {
			return res, fmt.Errorf("allocate building id: %w", err)
		}
		bNameDE := b.NameGerman
		if bNameDE == "" {
			bNameDE = b.Name
		}
		var habVal any
		if startHabID > 0 {
			habVal = startHabID
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO buildings (game_id, id, building_type_id, habitation_id, map_id, x_coord_id, y_coord_id, personal_possession_id, building_name, building_name_german)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			gameID, bldgID, b.BuildingTypeID, habVal, startMapID, startX, startY, res.MainCharacterID, b.Name, bNameDE,
		); err != nil {
			return res, fmt.Errorf("insert live building %q: %w", b.Name, err)
		}
		res.Buildings++
	}

	if _, err := db.ExecContext(ctx,
		`UPDATE setup_positions SET downloaded = 1, imported_position_id = ?, updated_at = ? WHERE id = ?`,
		posID, nowStr, setupID,
	); err != nil {
		return res, fmt.Errorf("mark setup position downloaded: %w", err)
	}

	if err := db.Commit(ctx); err != nil {
		return DownloadResult{}, err
	}
	return res, nil
}

// DownloadSubmittedForGame imports all submitted, not-yet-downloaded setup
// positions for a given game.
func DownloadSubmittedForGame(ctx context.Context, conn *db.DB, gameID int64, now time.Time) ([]DownloadResult, error) {
	var ids []int64
	err := queryEach(ctx, conn,
		`SELECT id FROM setup_positions WHERE game_id = ? AND submitted = 1 AND downloaded = 0 ORDER BY id ASC`,
		[]any{gameID}, func(rows *sql.Rows) error {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
			return nil
		})
	if err != nil {
		return nil, err
	}

	results := make([]DownloadResult, 0, len(ids))
	var conflicts []error
	for _, id := range ids {
		r, err := DownloadPosition(ctx, conn, id, now)
		if errors.Is(err, ErrPositionLimit) {
			conflicts = append(conflicts, err)
			continue
		}
		if err != nil {
			return results, errors.Join(append(conflicts, err)...)
		}
		results = append(results, r)
	}
	return results, errors.Join(conflicts...)
}

func attributeValues(c CharacterDraft) []any {
	vals := make([]any, len(AttributeNames))
	for i, name := range AttributeNames {
		vals[i] = c.Attributes[name]
	}
	return vals
}

// mstd_character.Age_Phase_Boundaries splits adult life 1:2:4.
// morg_download_setups.Download_Character draws once for both age and body age.
func startingAge(ctx context.Context, db DB, gameID int64, c CharacterDraft) (float64, error) {
	var maturity, lifespan float64
	if err := db.QueryRowContext(ctx, `SELECT maturity_age, life_span FROM races WHERE game_id = ? AND id = ?`, gameID, c.RaceID).Scan(&maturity, &lifespan); err != nil {
		return 0, err
	}
	if lifespan <= maturity {
		return 0, fmt.Errorf("invalid lifespan for race %d", c.RaceID)
	}
	part := (lifespan - maturity) / 7
	var low, high float64
	switch c.AgePhaseID {
	case 2: // young
		low, high = maturity, maturity+part
	case 3: // middle
		low, high = maturity+part, maturity+3*part
	case 4: // old
		low, high = maturity+3*part, lifespan
	default:
		return 0, fmt.Errorf("invalid setup age phase %d", c.AgePhaseID)
	}
	return random.Round(low+rand.Float64()*(high-low), 3), nil
}

// downloadCharacterChoices mirrors the skill, language, spell symbol, trait
// and item copies of morg_download_setups Download_Character.
func downloadCharacterChoices(ctx context.Context, db DB, gameID, charID int64, c CharacterDraft, native int) error {
	for _, s := range c.Skills {
		// Reciprocal_Learning_Curve: experience = level² × gci_EXP_PT_BASE.
		if _, err := db.ExecContext(ctx,
			`INSERT INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
			 VALUES (?, ?, ?, ?, ?, 0)`,
			gameID, charID, s.SkillID, s.Level*s.Level*100, s.Level); err != nil {
			return err
		}
	}
	literate := slices.ContainsFunc(c.Skills, func(s CharacterSkill) bool { return s.SkillID == LiteracySkillID })
	// Setup derives the native language from the people. An earlier purchase
	// may now be native (class.myrCharacter.php::savePeople).
	if native != 0 && !slices.ContainsFunc(c.Languages, func(l CharacterLanguage) bool { return l.LanguageID == native }) {
		c.Languages = append(c.Languages, CharacterLanguage{LanguageID: native})
	}
	for _, l := range c.Languages {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO character_x_languages (game_id, character_id, language_id, literate, fluent, momentarily_forgotten)
			 VALUES (?, ?, ?, ?, ?, 0)`,
			gameID, charID, l.LanguageID, literate, l.Fluent || l.LanguageID == native); err != nil {
			return err
		}
	}
	for _, s := range c.SpellSymbols {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO character_x_spell_symbols (game_id, character_id, spell_symbol_id) VALUES (?, ?, ?)`,
			gameID, charID, s.SpellSymbolID); err != nil {
			return err
		}
	}
	for _, t := range c.Traits {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO character_x_character_traits (game_id, character_id, character_trait_id) VALUES (?, ?, ?)`,
			gameID, charID, t.TraitID); err != nil {
			return err
		}
	}
	for _, it := range c.Items {
		// Change_Item_Amount keeps whole units and the fraction apart.
		whole := math.Trunc(it.Amount)
		if _, err := db.ExecContext(ctx,
			`INSERT INTO character_x_items (game_id, character_id, item_id, amount, fraction, item_condition) VALUES (?, ?, ?, ?, ?, 1)`,
			gameID, charID, it.ItemID, int64(whole), it.Amount-whole); err != nil {
			return err
		}
	}
	return nil
}
