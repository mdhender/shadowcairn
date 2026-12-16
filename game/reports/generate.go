package reports

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"app/game/calendar"
	"app/game/objects"
	"app/game/text"
)

const secrecyThreshold = 4 // gci_SECRECY_LEVEL_TELLS_CONTROLLER_WITH_KEYWORD

// Queryer is the minimal subset of *sql.DB / *db.DB needed to generate reports
// without depending on the web framework.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// GenerateOptions configures Generate.
type GenerateOptions struct {
	// Lang overrides the position's configured language when non-empty.
	Lang text.Lang
	// SinceDay / UntilDay filter event reports by module_day. If UntilDay <= 0,
	// the game's current_module_date is used.
	SinceDay int
	UntilDay int
}

// Generate builds a complete PositionReport for (gameID, positionID) from the
// application database, matching the legacy Access report tables.
func Generate(ctx context.Context, q Queryer, gameID, positionID int64, opts GenerateOptions) (*PositionReport, error) {
	cal, err := calendar.LoadForGame(ctx, q, gameID)
	if err != nil {
		return nil, fmt.Errorf("load calendar: %w", err)
	}
	res, err := objects.LoadResolver(ctx, q, gameID)
	if err != nil {
		return nil, fmt.Errorf("load object resolver: %w", err)
	}

	g := &generator{
		ctx:        ctx,
		q:          q,
		gameID:     gameID,
		positionID: positionID,
		cal:        cal,
		res:        res,
		texts:      make(map[int64]text.TextList),
	}

	// Load position row (gracefully tolerate missing row if positionID only exists in world tables).
	var posName, posNameDE string
	var altLang, showChar, showGrp, showBld, showHab, showEst bool
	var mainCharID sql.NullInt64
	showChar, showGrp, showBld, showHab, showEst = true, true, true, true, true

	err = q.QueryRowContext(ctx, `
		SELECT COALESCE(name, ''), COALESCE(name_german, ''),
		       COALESCE(alternative_language, 0),
		       main_character_id,
		       COALESCE(show_character_data, 1),
		       COALESCE(show_group_data, 1),
		       COALESCE(show_building_data, 1),
		       COALESCE(show_habitation_data, 1),
		       COALESCE(show_estate_data, 1)
		FROM positions
		WHERE game_id = ? AND id = ?
	`, gameID, positionID).Scan(
		&posName, &posNameDE, &altLang, &mainCharID,
		&showChar, &showGrp, &showBld, &showHab, &showEst,
	)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("load position: %w", err)
	}

	lang := opts.Lang
	if lang == "" {
		if altLang {
			lang = text.German
		} else {
			lang = text.English
		}
	}
	g.lang = lang

	untilDay := opts.UntilDay
	if untilDay <= 0 {
		untilDay = cal.CurrentDate
	}
	sinceDay := opts.SinceDay
	if sinceDay < 0 {
		sinceDay = 0
	}

	displayPosName := posName
	if lang.IsGerman() && posNameDE != "" {
		displayPosName = posNameDE
	}

	report := &PositionReport{
		GameID:          gameID,
		PositionID:      positionID,
		PositionName:    displayPosName,
		Lang:            lang,
		ReportDate:      untilDay,
		ReportDateFancy: cal.FormatFancy(untilDay, lang, true),
	}

	// Load buildings, characters, estates, groups, habitations.
	if showBld {
		blds, err := g.loadBuildings()
		if err != nil {
			return nil, fmt.Errorf("load buildings: %w", err)
		}
		report.Buildings = blds
		typeName := res.TypeName(objects.Building, lang, len(blds) != 1, false)
		for _, b := range blds {
			report.Summary = append(report.Summary, ObjectSummary{
				ObjectType:     objects.Building,
				ObjectTypeName: typeName,
				ObjectID:       b.ID,
				Name:           b.Name,
				Location:       b.Location,
			})
		}
	}

	var mainChar int64
	if mainCharID.Valid {
		mainChar = mainCharID.Int64
	}
	if showChar {
		chars, err := g.loadCharacters(mainChar)
		if err != nil {
			return nil, fmt.Errorf("load characters: %w", err)
		}
		report.Characters = chars
		typeName := res.TypeName(objects.Character, lang, len(chars) != 1, false)
		for _, c := range chars {
			report.Summary = append(report.Summary, ObjectSummary{
				ObjectType:     objects.Character,
				ObjectTypeName: typeName,
				ObjectID:       c.ID,
				Name:           c.NamePresented,
				Location:       c.BodyLocation,
			})
		}
		if mainChar > 0 {
			if name, err := res.ReportName(ctx, objects.New(objects.Character, mainChar), lang, objects.ReportNameOptions{}); err == nil {
				report.MainCharacter = name
			}
		} else if len(chars) > 0 {
			if name, err := res.ReportName(ctx, objects.New(objects.Character, chars[0].ID), lang, objects.ReportNameOptions{}); err == nil {
				report.MainCharacter = name
			}
		}
	}

	if showEst {
		ests, err := g.loadEstates()
		if err != nil {
			return nil, fmt.Errorf("load estates: %w", err)
		}
		report.Estates = ests
		typeName := res.TypeName(objects.Estate, lang, len(ests) != 1, false)
		for _, e := range ests {
			report.Summary = append(report.Summary, ObjectSummary{
				ObjectType:     objects.Estate,
				ObjectTypeName: typeName,
				ObjectID:       e.ID,
				Name:           e.Name,
				Location:       e.Location,
			})
		}
	}

	if showGrp {
		grps, err := g.loadGroups()
		if err != nil {
			return nil, fmt.Errorf("load groups: %w", err)
		}
		report.Groups = grps
		typeName := res.TypeName(objects.Group, lang, len(grps) != 1, false)
		for _, gr := range grps {
			report.Summary = append(report.Summary, ObjectSummary{
				ObjectType:     objects.Group,
				ObjectTypeName: typeName,
				ObjectID:       gr.ID,
				Name:           gr.Name,
				Location:       gr.Location,
			})
		}
	}

	if showHab {
		habs, err := g.loadHabitations()
		if err != nil {
			return nil, fmt.Errorf("load habitations: %w", err)
		}
		report.Habitations = habs
		typeName := res.TypeName(objects.Habitation, lang, len(habs) != 1, false)
		for _, h := range habs {
			report.Summary = append(report.Summary, ObjectSummary{
				ObjectType:     objects.Habitation,
				ObjectTypeName: typeName,
				ObjectID:       h.ID,
				Name:           h.Name,
				Location:       h.Location,
			})
		}
	}

	orders, err := g.loadOrders()
	if err != nil {
		return nil, fmt.Errorf("load orders: %w", err)
	}
	report.Orders = orders

	events, err := g.loadEvents(report, sinceDay, untilDay)
	if err != nil {
		return nil, fmt.Errorf("load events: %w", err)
	}
	report.Events = events

	return report, nil
}

type generator struct {
	ctx        context.Context
	q          Queryer
	gameID     int64
	positionID int64
	lang       text.Lang
	cal        calendar.Calendar
	res        *objects.Resolver
	texts      map[int64]text.TextList
}

func (g *generator) getText(id int64) string {
	if id <= 0 {
		return ""
	}
	if tl, ok := g.texts[id]; ok {
		return tl.Choose(g.lang)
	}
	tl, err := text.GetText(g.ctx, g.q, g.gameID, id)
	if err != nil {
		g.texts[id] = text.TextList{}
		return ""
	}
	g.texts[id] = tl
	return tl.Choose(g.lang)
}

func (g *generator) lookupRefName(table, colEN, colDE string, id int64) string {
	if id < 0 {
		return ""
	}
	col := colEN
	if g.lang.IsGerman() && colDE != "" {
		col = colDE
	}
	var name string
	_ = g.q.QueryRowContext(g.ctx, fmt.Sprintf(`SELECT COALESCE(%s, '') FROM %s WHERE id = ?`, col, table), id).Scan(&name)
	return name
}

func (g *generator) formatMapCoord(mapID, x, y int64) string {
	if mapID <= 0 {
		return ""
	}
	col := "map_name"
	if g.lang.IsGerman() {
		col = "map_name_german"
	}
	var mapName string
	_ = g.q.QueryRowContext(g.ctx, fmt.Sprintf(`SELECT COALESCE(%s, '') FROM maps WHERE game_id = ? AND id = ?`, col), g.gameID, mapID).Scan(&mapName)
	if mapName != "" {
		return fmt.Sprintf("%s (%d/%d)", mapName, x, y)
	}
	return fmt.Sprintf("(%d/%d/%d)", mapID, x, y)
}

func (g *generator) formatLocation(groupID, habitationID, buildingID, dungeonID, mapID, x, y int64) string {
	if groupID > 0 {
		if s, err := g.res.ReportName(g.ctx, objects.New(objects.Group, groupID), g.lang, objects.ReportNameOptions{}); err == nil && s != "" {
			return s
		}
	}
	if buildingID > 0 {
		if s, err := g.res.ReportName(g.ctx, objects.New(objects.Building, buildingID), g.lang, objects.ReportNameOptions{}); err == nil && s != "" {
			return s
		}
	}
	if dungeonID > 0 {
		var dMap, dx, dy int64
		if err := g.q.QueryRowContext(g.ctx, `SELECT COALESCE(map_id,0), COALESCE(x_coord_id,0), COALESCE(y_coord_id,0) FROM dungeons WHERE game_id = ? AND id = ?`, g.gameID, dungeonID).Scan(&dMap, &dx, &dy); err == nil && dMap > 0 {
			return g.formatMapCoord(dMap, dx, dy)
		}
		if s, err := g.res.ReportName(g.ctx, objects.New(objects.Dungeon, dungeonID), g.lang, objects.ReportNameOptions{}); err == nil && s != "" {
			return s
		}
	}
	if habitationID > 0 {
		var hMap, hx, hy int64
		if err := g.q.QueryRowContext(g.ctx, `SELECT COALESCE(map_id,0), COALESCE(x_coord_id,0), COALESCE(y_coord_id,0) FROM habitations WHERE game_id = ? AND id = ?`, g.gameID, habitationID).Scan(&hMap, &hx, &hy); err == nil && hMap > 0 {
			return g.formatMapCoord(hMap, hx, hy)
		}
		if s, err := g.res.ReportName(g.ctx, objects.New(objects.Habitation, habitationID), g.lang, objects.ReportNameOptions{}); err == nil && s != "" {
			return s
		}
	}
	return g.formatMapCoord(mapID, x, y)
}

func (g *generator) collectOwnedCharacterIDs(mainCharID int64) ([]int64, error) {
	seen := make(map[int64]bool)
	var queue []int64

	rows, err := g.q.QueryContext(g.ctx,
		`SELECT id FROM characters WHERE game_id = ? AND id > 0 AND ordering_game_position = ? ORDER BY id`,
		g.gameID, g.positionID,
	)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		if !seen[id] {
			seen[id] = true
			queue = append(queue, id)
		}
	}
	rows.Close()

	// If no characters matched ordering_game_position, seed from mainCharID.
	if len(queue) == 0 && mainCharID > 0 {
		seen[mainCharID] = true
		queue = append(queue, mainCharID)
	}

	// Expand subordinate characters via controlling_character_id so characters
	// whose cached ordering_game_position was 0 (e.g. Lucandir #93014) are included.
	for i := 0; i < len(queue); i++ {
		parentID := queue[i]
		subRows, err := g.q.QueryContext(g.ctx,
			`SELECT id FROM characters WHERE game_id = ? AND id > 0 AND controlling_character_id = ? ORDER BY id`,
			g.gameID, parentID,
		)
		if err != nil {
			return nil, err
		}
		for subRows.Next() {
			var subID int64
			if err := subRows.Scan(&subID); err != nil {
				subRows.Close()
				return nil, err
			}
			if !seen[subID] {
				seen[subID] = true
				queue = append(queue, subID)
			}
		}
		subRows.Close()
	}

	sort.Slice(queue, func(i, j int) bool { return queue[i] < queue[j] })
	return queue, nil
}

func (g *generator) loadCharacters(mainCharID int64) ([]CharacterReport, error) {
	ids, err := g.collectOwnedCharacterIDs(mainCharID)
	if err != nil || len(ids) == 0 {
		return nil, err
	}

	nameCol := "name_presented"
	if g.lang.IsGerman() {
		nameCol = "name_presented_german"
	}

	var out []CharacterReport
	for _, id := range ids {
		var c CharacterReport
		var classID, raceID, peopleID, faithID, sexID, socialID, celestialID, titleID, ctrlID int64
		var appTextID, bgTextID, greetTextID int64
		var grpID, habID, bldID, dngID, mapID, x, y int64
		var sGrpID, sHabID, sBldID, sDngID, sMapID, sx, sy int64
		a := &c.Attributes

		err := g.q.QueryRowContext(g.ctx, fmt.Sprintf(`
			SELECT id,
			       COALESCE(%s, COALESCE(name_presented, '')),
			       COALESCE(first_name, ''),
			       COALESCE(family_name, ''),
			       COALESCE(appellation, ''),
			       COALESCE(character_class_id, 0),
			       COALESCE(class_level, 0),
			       COALESCE(race_id, 0),
			       COALESCE(people_id, 0),
			       COALESCE(faith_id, 0),
			       COALESCE(sex_id, 0),
			       COALESCE(social_class_id, 0),
			       COALESCE(celestial_rank_id, 0),
			       COALESCE(title_of_choice_id, 0),
			       COALESCE(controlling_character_id, 0),
			       COALESCE(age, 0),
			       COALESCE(current_health, 0),
			       COALESCE(current_freshness, 0),
			       COALESCE(charisma, 0), COALESCE(intelligence, 0), COALESCE(supernaturalism, 0), COALESCE(willpower, 0),
			       COALESCE(morality, 0), COALESCE(consistency, 0), COALESCE(loyalty, 0), COALESCE(agility, 0),
			       COALESCE(beauty, 0), COALESCE(constitution, 0), COALESCE(life, 0), COALESCE(quickness, 0),
			       COALESCE(strength, 0), COALESCE(perception, 0),
			       COALESCE(divine_grace, 0), COALESCE(prestige, 0), COALESCE(power, 0), COALESCE(authority, 0),
			       COALESCE(wealth, 0),
			       COALESCE(imprisoned, 0),
			       COALESCE(appearance_text_id, 0),
			       COALESCE(background_text_id, 0),
			       COALESCE(greeting_text_id, 0),
			       COALESCE(group_id, 0), COALESCE(habitation_id, 0), COALESCE(building_id, 0), COALESCE(dungeon_id, 0),
			       COALESCE(body_map_id, 0), COALESCE(body_x_coord_id, 0), COALESCE(body_y_coord_id, 0),
			       COALESCE(soul_in_group_id, 0), COALESCE(soul_in_habitation_id, 0), COALESCE(soul_in_building_id, 0), COALESCE(soul_in_dungeon_id, 0),
			       COALESCE(soul_map_id, 0), COALESCE(soul_x_coord_id, 0), COALESCE(soul_y_coord_id, 0)
			FROM characters
			WHERE game_id = ? AND id = ?
		`, nameCol), g.gameID, id).Scan(
			&c.ID, &c.NamePresented, &c.FirstName, &c.FamilyName, &c.Appellation,
			&classID, &c.ClassLevel, &raceID, &peopleID, &faithID, &sexID, &socialID, &celestialID, &titleID, &ctrlID,
			&c.Age, &c.Health, &c.Freshness,
			&a.Charisma, &a.Intelligence, &a.Supernaturalism, &a.Willpower,
			&a.Morality, &a.Consistency, &a.Loyalty, &a.Agility,
			&a.Beauty, &a.Constitution, &a.Life, &a.Quickness,
			&a.Strength, &a.Perception,
			&c.DivineGrace, &c.Prestige, &c.Power, &c.Authority,
			&c.Wealth, &c.Imprisoned,
			&appTextID, &bgTextID, &greetTextID,
			&grpID, &habID, &bldID, &dngID, &mapID, &x, &y,
			&sGrpID, &sHabID, &sBldID, &sDngID, &sMapID, &sx, &sy,
		)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return nil, err
		}

		c.ClassLevel = ReportRound(c.ClassLevel, AttributeExactness)
		for _, v := range []*float64{&a.Charisma, &a.Intelligence, &a.Supernaturalism, &a.Willpower, &a.Morality,
			&a.Consistency, &a.Loyalty, &a.Agility, &a.Constitution, &a.Life, &a.Quickness, &a.Strength, &a.Perception} {
			*v = ReportRound(*v, AttributeExactness)
		}
		c.BodyLocation = g.formatLocation(grpID, habID, bldID, dngID, mapID, x, y)
		c.SoulLocation = g.formatLocation(sGrpID, sHabID, sBldID, sDngID, sMapID, sx, sy)
		if c.SoulLocation == "" {
			c.SoulLocation = c.BodyLocation
		}
		c.CharacterClass = g.lookupRefName("character_classes", "character_class_name", "character_class_name_german", classID)
		c.Sex = g.lookupRefName("sexes", "sex", "sex_german", sexID)
		c.SocialClass = g.lookupRefName("social_classes", "social_class_general_name", "social_class_general_name_german", socialID)
		c.CelestialRank = g.lookupRefName("celestial_ranks", "celestial_rank_name", "celestial_rank_name_german", celestialID)
		c.Race, _ = g.res.ReportName(g.ctx, objects.New(objects.Race, raceID), g.lang, objects.ReportNameOptions{})
		c.People, _ = g.res.ReportName(g.ctx, objects.New(objects.People, peopleID), g.lang, objects.ReportNameOptions{})
		c.Faith, _ = g.res.ReportName(g.ctx, objects.New(objects.Faith, faithID), g.lang, objects.ReportNameOptions{})
		c.TitleOfChoice, _ = g.res.ReportName(g.ctx, objects.New(objects.Title, titleID), g.lang, objects.ReportNameOptions{})
		c.ControllingCharacter, _ = g.res.ReportName(g.ctx, objects.New(objects.Character, ctrlID), g.lang, objects.ReportNameOptions{})
		c.AppearanceText = g.getText(appTextID)
		c.BackgroundText = g.getText(bgTextID)
		c.GreetingText = g.getText(greetTextID)

		if c.Skills, err = g.loadCharacterSkills(id); err != nil {
			return nil, err
		}
		if c.Items, err = g.loadCharacterItems(id); err != nil {
			return nil, err
		}
		if c.Languages, err = g.loadCharacterLanguages(id); err != nil {
			return nil, err
		}
		if c.Rumors, err = g.loadCharacterRumors(id); err != nil {
			return nil, err
		}
		if c.Traits, err = g.loadCharacterTraits(id); err != nil {
			return nil, err
		}
		if c.SpellSymbols, err = g.loadCharacterSpellSymbols(id); err != nil {
			return nil, err
		}
		c.SummaryDescription = DescribeCharacter(c, g.lang)
		out = append(out, c)
	}
	return out, nil
}

func (g *generator) loadCharacterSkills(charID int64) ([]CharacterSkill, error) {
	col := "s.skill_name"
	if g.lang.IsGerman() {
		col = "s.skill_name_german"
	}
	rows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT cs.skill_id, COALESCE(%s, ''), COALESCE(cs.effective_skill_level, 0)
		FROM character_x_skills cs
		JOIN skills s ON s.id = cs.skill_id
		WHERE cs.game_id = ? AND cs.character_id = ? AND COALESCE(cs.momentarily_forgotten, 0) = 0
		ORDER BY cs.skill_id
	`, col), g.gameID, charID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CharacterSkill
	for rows.Next() {
		var s CharacterSkill
		if err := rows.Scan(&s.SkillID, &s.Name, &s.EffectiveLevel); err != nil {
			return nil, err
		}
		s.EffectiveLevel = ReportRound(s.EffectiveLevel, AttributeExactness)
		out = append(out, s)
	}
	return out, rows.Err()
}

func (g *generator) loadCharacterItems(charID int64) ([]InventoryItem, error) {
	col := "i.item_name"
	if g.lang.IsGerman() {
		col = "i.item_name_german"
	}
	rows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT ci.item_id, COALESCE(%s, ''),
		       COALESCE(ci.amount, 0) + COALESCE(ci.fraction, 0),
		       COALESCE(ci.item_condition, 1),
		       (COALESCE(ci.amount, 0) + COALESCE(ci.fraction, 0)) * COALESCE(i.weight, 0)
		FROM character_x_items ci
		JOIN items i ON i.game_id = ci.game_id AND i.id = ci.item_id
		WHERE ci.game_id = ? AND ci.character_id = ?
		ORDER BY ci.item_id
	`, col), g.gameID, charID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []InventoryItem
	for rows.Next() {
		var it InventoryItem
		if err := rows.Scan(&it.ItemID, &it.Name, &it.Amount, &it.Condition, &it.TotalWeight); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (g *generator) loadCharacterLanguages(charID int64) ([]CharacterLang, error) {
	col := "l.language_name"
	if g.lang.IsGerman() {
		col = "l.language_name_german"
	}
	rows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT cl.language_id, COALESCE(%s, ''), COALESCE(cl.fluent, 0), COALESCE(cl.literate, 0)
		FROM character_x_languages cl
		JOIN languages l ON l.game_id = cl.game_id AND l.id = cl.language_id
		WHERE cl.game_id = ? AND cl.character_id = ? AND COALESCE(cl.momentarily_forgotten, 0) = 0
		ORDER BY cl.language_id
	`, col), g.gameID, charID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CharacterLang
	for rows.Next() {
		var l CharacterLang
		if err := rows.Scan(&l.LanguageID, &l.Name, &l.Fluent, &l.Literate); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (g *generator) loadCharacterRumors(charID int64) ([]CharacterRumor, error) {
	rows, err := g.q.QueryContext(g.ctx, `
		SELECT cr.rumor_id, COALESCE(r.rumor_text_id, 0), COALESCE(cr.secrecy_level_id, 0)
		FROM character_x_rumors cr
		JOIN rumors r ON r.game_id = cr.game_id AND r.id = cr.rumor_id
		WHERE cr.game_id = ? AND cr.character_id = ?
		  AND COALESCE(cr.momentarily_forgotten, 0) = 0
		  AND COALESCE(cr.secrecy_level_id, 0) < ?
		ORDER BY cr.rumor_id
	`, g.gameID, charID, secrecyThreshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CharacterRumor
	for rows.Next() {
		var r CharacterRumor
		var textID int64
		if err := rows.Scan(&r.RumorID, &textID, &r.SecrecyLevel); err != nil {
			return nil, err
		}
		r.Text = g.getText(textID)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (g *generator) loadCharacterTraits(charID int64) ([]string, error) {
	col := "ct.character_trait_name"
	if g.lang.IsGerman() {
		col = "ct.character_trait_name_german"
	}
	rows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT COALESCE(%s, '')
		FROM character_x_character_traits cct
		JOIN character_traits ct ON ct.id = cct.character_trait_id
		WHERE cct.game_id = ? AND cct.character_id = ? AND COALESCE(cct.momentarily_forgotten, 0) = 0
		ORDER BY cct.character_trait_id
	`, col), g.gameID, charID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func (g *generator) loadCharacterSpellSymbols(charID int64) ([]SpellSymbolEntry, error) {
	rows, err := g.q.QueryContext(g.ctx, `
		SELECT spell_symbol_id, COALESCE(memory_cost, 0)
		FROM character_x_spell_symbols
		WHERE game_id = ? AND character_id = ? AND COALESCE(momentarily_forgotten, 0) = 0
		ORDER BY spell_symbol_id
	`, g.gameID, charID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SpellSymbolEntry
	for rows.Next() {
		var e SpellSymbolEntry
		if err := rows.Scan(&e.SpellSymbolID, &e.MemoryCost); err != nil {
			return nil, err
		}
		e.MemoryCost = ReportRound(e.MemoryCost, AttributeExactness)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (g *generator) loadGroups() ([]GroupReport, error) {
	nameCol := "group_name"
	if g.lang.IsGerman() {
		nameCol = "group_name_german"
	}
	rows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT id,
		       COALESCE(%s, COALESCE(group_name, '')),
		       COALESCE(leading_character_id, 0),
		       COALESCE(strategy_id, 0),
		       COALESCE(default_strategy_id, 0),
		       COALESCE(tactic_id, 0),
		       COALESCE(travel_mode_id, 0),
		       COALESCE(operational_feint_id, 0),
		       COALESCE(morale, 0),
		       COALESCE(currently_moving, 0),
		       COALESCE(habitation_id, 0), COALESCE(building_id, 0), COALESCE(dungeon_id, 0),
		       COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0)
		FROM groups
		WHERE game_id = ? AND id > 0 AND ordering_game_position = ?
		ORDER BY id
	`, nameCol), g.gameID, g.positionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []GroupReport
	for rows.Next() {
		var gr GroupReport
		var leaderID, stratID, defStratID, tacticID, travelID, feintID int64
		var habID, bldID, dngID, mapID, x, y int64
		if err := rows.Scan(
			&gr.ID, &gr.Name, &leaderID, &stratID, &defStratID, &tacticID, &travelID, &feintID,
			&gr.Morale, &gr.CurrentlyMoving,
			&habID, &bldID, &dngID, &mapID, &x, &y,
		); err != nil {
			return nil, err
		}
		gr.Location = g.formatLocation(0, habID, bldID, dngID, mapID, x, y)
		gr.LeadingCharacter, _ = g.res.ReportName(g.ctx, objects.New(objects.Character, leaderID), g.lang, objects.ReportNameOptions{})
		gr.Strategy = g.lookupRefName("group_strategies", "strategy_name", "strategy_name_german", stratID)
		gr.DefaultStrategy = g.lookupRefName("group_strategies", "strategy_name", "strategy_name_german", defStratID)
		gr.Tactic = g.lookupRefName("group_tactics", "group_tactic_name", "group_tactic_name_german", tacticID)
		gr.TravelMode = g.lookupRefName("travel_modes", "travel_mode_name", "travel_mode_name_german", travelID)
		gr.OperationalFeint = g.lookupRefName("operational_feints", "operational_feint_name", "operational_feint_name_german", feintID)
		out = append(out, gr)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Load members and items for each group.
	charNameCol := "name_presented"
	if g.lang.IsGerman() {
		charNameCol = "name_presented_german"
	}
	itemCol := "i.item_name"
	if g.lang.IsGerman() {
		itemCol = "i.item_name_german"
	}
	for i := range out {
		mRows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
			SELECT id, COALESCE(%s, COALESCE(name_presented, '')), COALESCE(imprisoned, 0), COALESCE(current_health, 0)
			FROM characters
			WHERE game_id = ? AND group_id = ?
			ORDER BY id
		`, charNameCol), g.gameID, out[i].ID)
		if err != nil {
			return nil, err
		}
		for mRows.Next() {
			var m GroupMember
			if err := mRows.Scan(&m.CharacterID, &m.NamePresented, &m.Imprisoned, &m.CurrentHealth); err != nil {
				mRows.Close()
				return nil, err
			}
			out[i].Members = append(out[i].Members, m)
		}
		mRows.Close()

		iRows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
			SELECT gi.item_id, COALESCE(%s, ''),
			       COALESCE(gi.amount, 0) + COALESCE(gi.fraction, 0),
			       COALESCE(gi.item_condition, 1),
			       (COALESCE(gi.amount, 0) + COALESCE(gi.fraction, 0)) * COALESCE(i.weight, 0)
			FROM group_x_items gi
			JOIN items i ON i.game_id = gi.game_id AND i.id = gi.item_id
			WHERE gi.game_id = ? AND gi.group_id = ?
			ORDER BY gi.item_id
		`, itemCol), g.gameID, out[i].ID)
		if err != nil {
			return nil, err
		}
		for iRows.Next() {
			var it InventoryItem
			if err := iRows.Scan(&it.ItemID, &it.Name, &it.Amount, &it.Condition, &it.TotalWeight); err != nil {
				iRows.Close()
				return nil, err
			}
			out[i].Items = append(out[i].Items, it)
		}
		iRows.Close()

		out[i].SummaryDescription = DescribeGroup(out[i], g.lang)
	}
	return out, nil
}

func (g *generator) loadBuildings() ([]BuildingReport, error) {
	nameCol := "building_name"
	if g.lang.IsGerman() {
		nameCol = "building_name_german"
	}
	rows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT id, COALESCE(%s, COALESCE(building_name, '')), COALESCE(building_type_id, 0),
		       COALESCE(habitation_id, 0), COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0)
		FROM buildings
		WHERE game_id = ? AND id > 0 AND ordering_game_position = ?
		ORDER BY id
	`, nameCol), g.gameID, g.positionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BuildingReport
	for rows.Next() {
		var b BuildingReport
		var bTypeID, habID, mapID, x, y int64
		if err := rows.Scan(&b.ID, &b.Name, &bTypeID, &habID, &mapID, &x, &y); err != nil {
			return nil, err
		}
		b.BuildingType = g.lookupRefName("building_types", "type_name", "type_name_german", bTypeID)
		b.Location = g.formatLocation(0, habID, 0, 0, mapID, x, y)
		b.SummaryDescription = DescribeBuilding(b, g.lang)
		out = append(out, b)
	}
	return out, rows.Err()
}

func (g *generator) loadHabitations() ([]HabitationReport, error) {
	rows, err := g.q.QueryContext(g.ctx, `
		SELECT id, COALESCE(habitation_name, ''), COALESCE(inhabitants, 0),
		       COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0)
		FROM habitations
		WHERE game_id = ? AND id > 0 AND ordering_game_position = ?
		ORDER BY id
	`, g.gameID, g.positionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HabitationReport
	for rows.Next() {
		var h HabitationReport
		var mapID, x, y int64
		if err := rows.Scan(&h.ID, &h.Name, &h.Inhabitants, &mapID, &x, &y); err != nil {
			return nil, err
		}
		h.Location = g.formatMapCoord(mapID, x, y)
		h.SummaryDescription = DescribeHabitation(h, g.lang)
		out = append(out, h)
	}
	return out, rows.Err()
}

func (g *generator) loadEstates() ([]EstateReport, error) {
	rows, err := g.q.QueryContext(g.ctx, `
		SELECT id, COALESCE(estate_name, ''),
		       COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0)
		FROM estates
		WHERE game_id = ? AND id > 0 AND ordering_game_position = ?
		ORDER BY id
	`, g.gameID, g.positionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EstateReport
	for rows.Next() {
		var e EstateReport
		var mapID, x, y int64
		if err := rows.Scan(&e.ID, &e.Name, &mapID, &x, &y); err != nil {
			return nil, err
		}
		e.Location = g.formatMapCoord(mapID, x, y)
		e.SummaryDescription = DescribeEstate(e, g.lang)
		out = append(out, e)
	}
	return out, rows.Err()
}

func (g *generator) loadOrders() ([]OrderReport, error) {
	ordCol := "o.order_name"
	statCol := "st.order_execution_status_name"
	errCol := "ue.user_error_type_name"
	presCol := "so.presentation_line"
	if g.lang.IsGerman() {
		ordCol = "o.order_name_german"
		statCol = "st.order_execution_status_name_german"
		errCol = "ue.user_error_type_name_german"
		presCol = "COALESCE(NULLIF(so.presentation_line_german, ''), so.presentation_line)"
	}

	rows, err := g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT so.id,
		       COALESCE(%s, ''),
		       COALESCE(%s, ''),
		       COALESCE(%s, ''),
		       COALESCE(so.module_day, 0),
		       COALESCE(so.retries_left, 0),
		       COALESCE(so.repeats_left, 0),
		       COALESCE(so.line_cost, 0),
		       COALESCE(%s, '')
		FROM scheduled_orders so
		LEFT JOIN orders o ON o.id = so.order_id
		LEFT JOIN order_execution_statuses st ON st.id = so.order_execution_status_id
		LEFT JOIN user_error_types ue ON ue.id = so.user_error_type_id
		WHERE so.game_id = ? AND so.position_id = ?
		ORDER BY so.module_day, so.id
	`, ordCol, statCol, errCol, presCol), g.gameID, g.positionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []OrderReport
	for rows.Next() {
		var o OrderReport
		var rawStatus, rawErr string
		if err := rows.Scan(
			&o.ID, &o.OrderName, &rawStatus, &rawErr,
			&o.ModuleDay, &o.RetriesLeft, &o.RepeatsLeft, &o.LineCost, &o.PresentationLine,
		); err != nil {
			return nil, err
		}
		o.ExecutionStatus = FormatOrderExecutionStatus(rawStatus, rawErr)
		if o.ModuleDay > 0 {
			o.ModuleDayFancy = g.cal.FormatFancy(o.ModuleDay, g.lang, true)
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (g *generator) loadEvents(report *PositionReport, sinceDay, untilDay int) ([]EventReport, error) {
	seen := make(map[int64]bool)
	var events []EventReport

	textCol := "COALESCE(r.text, '')"
	if g.lang.IsGerman() {
		textCol = "COALESCE(NULLIF(r.text_german, ''), COALESCE(r.text, ''))"
	}

	addRows := func(rows *sql.Rows, err error) error {
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var ev EventReport
			if err := rows.Scan(&ev.ID, &ev.ReportTypeID, &ev.ModuleDay, &ev.Text, &ev.NonProportionalFont); err != nil {
				return err
			}
			if seen[ev.ID] {
				continue
			}
			seen[ev.ID] = true
			if ev.ModuleDay > 0 {
				ev.ModuleDayFancy = g.cal.FormatFancy(ev.ModuleDay, g.lang, true)
			}
			events = append(events, ev)
		}
		return rows.Err()
	}

	// 1. Reports directly addressed to this player position.
	if err := addRows(g.q.QueryContext(g.ctx, fmt.Sprintf(`
		SELECT r.id, COALESCE(r.report_type_id, 0), COALESCE(r.module_day, 0), %s, COALESCE(r.non_proportional_font, 0)
		FROM reports r
		WHERE r.game_id = ? AND r.player_position_id = ? AND r.module_day >= ? AND r.module_day <= ?
		ORDER BY r.module_day, r.id
	`, textCol), g.gameID, g.positionID, sinceDay, untilDay)); err != nil {
		return nil, err
	}

	// 2. Reports linked to owned characters and groups (Fill_Report_GOB_Event_Table).
	queryLinked := func(joinTable, fkCol string, ids []int64) error {
		if len(ids) == 0 {
			return nil
		}
		placeholders := make([]string, len(ids))
		args := make([]any, 0, len(ids)+3)
		args = append(args, g.gameID, sinceDay, untilDay)
		for i, id := range ids {
			placeholders[i] = "?"
			args = append(args, id)
		}
		q := fmt.Sprintf(`
			SELECT r.id, COALESCE(r.report_type_id, 0), COALESCE(r.module_day, 0), %s, COALESCE(r.non_proportional_font, 0)
			FROM reports r
			JOIN %s j ON j.game_id = r.game_id AND j.report_id = r.id
			WHERE r.game_id = ? AND r.module_day >= ? AND r.module_day <= ? AND j.%s IN (%s)
			ORDER BY r.module_day, r.id
		`, textCol, joinTable, fkCol, strings.Join(placeholders, ","))
		return addRows(g.q.QueryContext(g.ctx, q, args...))
	}

	charIDs := make([]int64, len(report.Characters))
	for i, c := range report.Characters {
		charIDs[i] = c.ID
	}
	if err := queryLinked("report_x_characters", "character_id", charIDs); err != nil {
		return nil, err
	}

	grpIDs := make([]int64, len(report.Groups))
	for i, gr := range report.Groups {
		grpIDs[i] = gr.ID
	}
	if err := queryLinked("report_x_groups", "group_id", grpIDs); err != nil {
		return nil, err
	}

	sort.Slice(events, func(i, j int) bool {
		if events[i].ModuleDay != events[j].ModuleDay {
			return events[i].ModuleDay < events[j].ModuleDay
		}
		return events[i].ID < events[j].ID
	})
	return events, nil
}
