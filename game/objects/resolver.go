package objects

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"app/game/schema"
	"app/game/text"
)

const (
	maxNameEditDistance   = 4  // cl_MAXIMUM_ERROR_LEVEL_ALLOWED_IN_NAME_RECOGNITION
	maxControlTreeDepth   = 50 // gci_MAX_CHARACTER_CONTROL_TREE_DEPTH
	typeAndNameSeparator  = "#"
)

// Queryer is the minimal subset of *sql.DB / *db.DB needed to query game
// objects without depending on the web framework.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// TypeInfo holds metadata for one game object type loaded from game_objects
// joined with game_object_tables and game/schema.
type TypeInfo struct {
	ID                Type
	Name              string
	NameDE            string
	NamePlural        string
	NamePluralDE      string
	InputLetters      string
	InputLettersDE    string
	SimpleInputFormat bool
	LegacyTable       string
	Table             string
	Scoped            bool
	PKColumn          string
	NameColumnsEN     []string
	NameColumnsDE     []string
}

// Resolver looks up, validates, and formats game objects for a single game.
type Resolver struct {
	q          Queryer
	gameID     int64
	types      map[Type]*TypeInfo
	ordered    []*TypeInfo
	byLetterEN map[string]Type
	byLetterDE map[string]Type
}

// LoadResolver loads the game_objects catalog and schema metadata for gameID.
func LoadResolver(ctx context.Context, q Queryer, gameID int64) (*Resolver, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT g.id,
		       COALESCE(g.game_object_name, ''),
		       COALESCE(g.game_object_name_german, ''),
		       COALESCE(g.game_object_name_plural, ''),
		       COALESCE(g.game_object_name_plural_german, ''),
		       COALESCE(g.input_letters, ''),
		       COALESCE(g.input_letters_german, ''),
		       COALESCE(g.simple_input_format, 0),
		       COALESCE(t.table_name, '')
		FROM game_objects g
		LEFT JOIN game_object_tables t ON t.id = g.main_table_id
		ORDER BY g.id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	mapping := schema.Load()
	r := &Resolver{
		q:          q,
		gameID:     gameID,
		types:      make(map[Type]*TypeInfo),
		byLetterEN: make(map[string]Type),
		byLetterDE: make(map[string]Type),
	}

	for rows.Next() {
		var ti TypeInfo
		var id int
		if err := rows.Scan(
			&id,
			&ti.Name, &ti.NameDE,
			&ti.NamePlural, &ti.NamePluralDE,
			&ti.InputLetters, &ti.InputLettersDE,
			&ti.SimpleInputFormat,
			&ti.LegacyTable,
		); err != nil {
			return nil, err
		}
		ti.ID = Type(id)
		if ti.LegacyTable != "" && !strings.EqualFold(ti.LegacyTable, "no table") {
			if tbl, ok := mapping.ByLegacy(ti.LegacyTable); ok {
				ti.Table = tbl.Name
				ti.Scoped = tbl.Scoped
				ti.PKColumn = primaryKeyColumn(tbl)
				ti.NameColumnsEN, ti.NameColumnsDE = nameColumnsForTable(ti.ID, tbl)
			} else if strings.EqualFold(ti.LegacyTable, "tkey_Mystic_Realms_position") {
				ti.Table = "positions"
				ti.Scoped = true
				ti.PKColumn = "id"
				ti.NameColumnsEN = []string{"name"}
				ti.NameColumnsDE = []string{"name_german"}
			}
		}

		cp := ti
		r.types[ti.ID] = &cp
		r.ordered = append(r.ordered, &cp)
		if ti.InputLetters != "" {
			r.byLetterEN[strings.ToUpper(ti.InputLetters)] = ti.ID
		}
		if ti.InputLettersDE != "" {
			r.byLetterDE[strings.ToUpper(ti.InputLettersDE)] = ti.ID
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return r, nil
}

func primaryKeyColumn(tbl *schema.Table) string {
	for _, col := range tbl.PrimaryKey {
		if col != "game_id" {
			return col
		}
	}
	if len(tbl.Columns) > 0 {
		return tbl.Columns[0].Name
	}
	return "id"
}

func nameColumnsForTable(t Type, tbl *schema.Table) (en, de []string) {
	if t == Character {
		return []string{"first_name", "family_name", "appellation", "name_presented"},
			[]string{"first_name", "family_name", "appellation", "name_presented_german"}
	}
	if t == Item {
		return []string{"item_name", "plural_name"},
			[]string{"item_name_german", "plural_name_german"}
	}
	for _, col := range tbl.Columns {
		legUpper := strings.ToUpper(col.Legacy)
		if strings.HasPrefix(legUpper, "DS_") && strings.Contains(legUpper, "NAME") {
			if strings.HasSuffix(legUpper, "_GERMAN") {
				de = append(de, col.Name)
			} else {
				en = append(en, col.Name)
			}
		}
	}
	if len(de) == 0 {
		de = en
	}
	return en, de
}

// TypeInfo returns metadata for the given game object type.
func (r *Resolver) TypeInfo(t Type) (*TypeInfo, bool) {
	ti, ok := r.types[t]
	return ti, ok
}

// TypeName implements mstd_game_object.Gobject_Type_Name.
func (r *Resolver) TypeName(t Type, lang text.Lang, plural, underscores bool) string {
	ti, ok := r.types[t]
	if !ok {
		return ""
	}
	var name string
	if lang.IsGerman() {
		if plural {
			name = ti.NamePluralDE
		} else {
			name = ti.NameDE
		}
	} else {
		if plural {
			name = ti.NamePlural
		} else {
			name = ti.Name
		}
	}
	if underscores {
		name = strings.ReplaceAll(name, " ", "_")
	}
	return name
}

// ParseRef splits a player object reference such as "c#93011", "g#My Group",
// "fe#1/12/34", or an untyped name "Richard" into its optional type prefix
// and standardized body. Matches GOB_by_Name's prefix handling (German falls
// back to English letters).
func (r *Resolver) ParseRef(raw string, lang text.Lang) (t Type, hasPrefix bool, prefix, body string) {
	std := text.StandardString(raw)
	if idx := strings.Index(std, typeAndNameSeparator); idx >= 0 {
		prefix = std[:idx]
		body = std[idx+1:]
		hasPrefix = prefix != ""
		if hasPrefix {
			if lang.IsGerman() {
				if id, ok := r.byLetterDE[prefix]; ok {
					return id, true, prefix, body
				}
			}
			if id, ok := r.byLetterEN[prefix]; ok {
				return id, true, prefix, body
			}
			return None, true, prefix, body
		}
		return None, false, "", body
	}
	return None, false, "", std
}

// CheckSyntax implements GOB_by_Name(..., b_syntax_check_only := True).
func (r *Resolver) CheckSyntax(raw string, lang text.Lang, zeroOK bool) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	t, hasPrefix, _, body := r.ParseRef(raw, lang)
	if body == "" {
		return false
	}
	if n, err := strconv.ParseFloat(body, 64); err == nil {
		if n <= 0 {
			return zeroOK
		}
	}
	if hasPrefix {
		return t > None && t <= MaxType
	}
	return true
}

// Exists implements mstd_game_object.GOB_Exists.
func (r *Resolver) Exists(ctx context.Context, obj Object) (bool, error) {
	if !obj.IsProper(false) {
		return false, nil
	}
	if obj.Type == Area {
		var one int
		err := r.q.QueryRowContext(ctx,
			`SELECT 1 FROM areas WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ? LIMIT 1`,
			r.gameID, obj.ID, obj.ID2, obj.ID3,
		).Scan(&one)
		if err == sql.ErrNoRows {
			return false, nil
		}
		return err == nil, err
	}
	ti, ok := r.types[obj.Type]
	if !ok || ti.Table == "" {
		return false, nil
	}
	var query string
	var args []any
	if ti.Scoped {
		query = fmt.Sprintf(`SELECT 1 FROM %s WHERE game_id = ? AND %s = ? LIMIT 1`, ti.Table, ti.PKColumn)
		args = []any{r.gameID, obj.ID}
	} else {
		query = fmt.Sprintf(`SELECT 1 FROM %s WHERE %s = ? LIMIT 1`, ti.Table, ti.PKColumn)
		args = []any{obj.ID}
	}
	var one int
	err := r.q.QueryRowContext(ctx, query, args...).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

// PositionOf implements mstd_game_object.Game_Position_Of for the core owned
// object types (Position, Character, Group, Building, Habitation, Estate, Title,
// SoldierUnit). Returns 0 if the object has no owning player position.
func (r *Resolver) PositionOf(ctx context.Context, obj Object) (int64, error) {
	if !obj.IsProper(false) {
		return 0, nil
	}
	switch obj.Type {
	case Position:
		return obj.ID, nil

	case Character:
		return r.characterPosition(ctx, obj.ID)

	case Group:
		var leaderID sql.NullInt64
		err := r.q.QueryRowContext(ctx,
			`SELECT leading_character_id FROM groups WHERE game_id = ? AND id = ?`,
			r.gameID, obj.ID,
		).Scan(&leaderID)
		if err == sql.ErrNoRows {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		if leaderID.Valid && leaderID.Int64 > 0 {
			return r.characterPosition(ctx, leaderID.Int64)
		}
		return 0, nil

	case Title:
		var holderID sql.NullInt64
		err := r.q.QueryRowContext(ctx,
			`SELECT title_holder_id FROM titles WHERE game_id = ? AND id = ?`,
			r.gameID, obj.ID,
		).Scan(&holderID)
		if err == sql.ErrNoRows || err != nil {
			if err == sql.ErrNoRows {
				return 0, nil
			}
			return 0, err
		}
		if holderID.Valid && holderID.Int64 > 0 {
			return r.characterPosition(ctx, holderID.Int64)
		}
		return 0, nil

	case Building:
		var personal, titular sql.NullInt64
		err := r.q.QueryRowContext(ctx,
			`SELECT personal_possession_id, titular_possession_id FROM buildings WHERE game_id = ? AND id = ?`,
			r.gameID, obj.ID,
		).Scan(&personal, &titular)
		if err == sql.ErrNoRows {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		if personal.Valid && personal.Int64 > 0 {
			return r.characterPosition(ctx, personal.Int64)
		}
		if titular.Valid && titular.Int64 > 0 {
			return r.PositionOf(ctx, New(Title, titular.Int64))
		}
		return 0, nil

	case Habitation:
		var rulerID sql.NullInt64
		err := r.q.QueryRowContext(ctx,
			`SELECT current_ruler_id FROM habitations WHERE game_id = ? AND id = ?`,
			r.gameID, obj.ID,
		).Scan(&rulerID)
		if err == sql.ErrNoRows || err != nil {
			if err == sql.ErrNoRows {
				return 0, nil
			}
			return 0, err
		}
		if rulerID.Valid && rulerID.Int64 > 0 {
			return r.PositionOf(ctx, New(Title, rulerID.Int64))
		}
		return 0, nil

	case Estate:
		var rulerID sql.NullInt64
		err := r.q.QueryRowContext(ctx,
			`SELECT current_ruler_id FROM estates WHERE game_id = ? AND id = ?`,
			r.gameID, obj.ID,
		).Scan(&rulerID)
		if err == sql.ErrNoRows || err != nil {
			if err == sql.ErrNoRows {
				return 0, nil
			}
			return 0, err
		}
		if rulerID.Valid && rulerID.Int64 > 0 {
			return r.PositionOf(ctx, New(Title, rulerID.Int64))
		}
		return 0, nil

	case SoldierUnit:
		var ownerID sql.NullInt64
		err := r.q.QueryRowContext(ctx,
			`SELECT owning_character_id FROM soldier_units WHERE game_id = ? AND id = ?`,
			r.gameID, obj.ID,
		).Scan(&ownerID)
		if err == sql.ErrNoRows || err != nil {
			if err == sql.ErrNoRows {
				return 0, nil
			}
			return 0, err
		}
		if ownerID.Valid && ownerID.Int64 > 0 {
			return r.characterPosition(ctx, ownerID.Int64)
		}
		return 0, nil

	default:
		return 0, nil
	}
}

func (r *Resolver) characterPosition(ctx context.Context, charID int64) (int64, error) {
	// Load main_character_id -> position_id map for this game (small table).
	rows, err := r.q.QueryContext(ctx,
		`SELECT id, main_character_id FROM positions WHERE game_id = ? AND main_character_id IS NOT NULL`,
		r.gameID,
	)
	if err != nil {
		return 0, err
	}
	byMain := make(map[int64]int64)
	for rows.Next() {
		var posID, mainID int64
		if err := rows.Scan(&posID, &mainID); err != nil {
			rows.Close()
			return 0, err
		}
		byMain[mainID] = posID
	}
	rows.Close()

	curr := charID
	for depth := 0; depth < maxControlTreeDepth && curr > 0; depth++ {
		if posID, ok := byMain[curr]; ok {
			return posID, nil
		}
		var next sql.NullInt64
		err := r.q.QueryRowContext(ctx,
			`SELECT controlling_character_id FROM characters WHERE game_id = ? AND id = ?`,
			r.gameID, curr,
		).Scan(&next)
		if err == sql.ErrNoRows {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		if !next.Valid || next.Int64 == curr {
			return 0, nil
		}
		curr = next.Int64
	}
	return 0, nil
}

// LookupOptions configures ByName (GOB_by_Name).
type LookupOptions struct {
	Lang         text.Lang
	PositionID   int64  // preferred position when breaking ties
	AllowedTypes []Type // optional restriction when no type prefix is given
	DefaultMap   int64  // default map for "x/y" area coordinates
}

type searchResult struct {
	obj      Object
	position int64 // -1 = not yet resolved
	dist     int
}

// ByName implements morg_player_order_execution.GOB_by_Name and
// Search_GOB_By_Name.
func (r *Resolver) ByName(ctx context.Context, raw string, opts LookupOptions) (Object, error) {
	if strings.TrimSpace(raw) == "" {
		return Object{}, nil
	}
	if n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); err == nil && n == 0 {
		return Object{}, nil
	}

	t, hasPrefix, _, body := r.ParseRef(raw, opts.Lang)
	if body == "" {
		return Object{}, nil
	}

	best := searchResult{position: -1, dist: maxNameEditDistance + 1}

	if hasPrefix {
		if t <= None {
			return Object{}, nil
		}
		if err := r.searchType(ctx, &best, t, body, opts); err != nil {
			return Object{}, err
		}
	} else if len(opts.AllowedTypes) > 0 {
		for _, allowed := range opts.AllowedTypes {
			if err := r.searchType(ctx, &best, allowed, body, opts); err != nil {
				return Object{}, err
			}
		}
	} else {
		for _, ti := range r.ordered {
			if ti.Table == "" {
				continue
			}
			if err := r.searchType(ctx, &best, ti.ID, body, opts); err != nil {
				return Object{}, err
			}
			if best.obj.Type == Area || (!best.obj.IsZero() && best.dist == 0) {
				break
			}
		}
	}

	if best.obj.IsZero() {
		return Object{}, nil
	}
	if best.obj.Type != Area && best.dist > maxNameEditDistance {
		return Object{}, nil
	}
	return best.obj, nil
}

func (r *Resolver) searchType(ctx context.Context, best *searchResult, t Type, name string, opts LookupOptions) error {
	ti, ok := r.types[t]
	if !ok || ti.Table == "" {
		return nil
	}

	// Complex input format (Area coordinates).
	if !ti.SimpleInputFormat {
		if t == Area {
			if area, ok := ParseCoordinate(name, opts.DefaultMap); ok {
				best.obj = area
				best.dist = 0
				best.position = 0
			}
		}
		return nil
	}

	// Numeric ID lookup (returns GOB of given ID even if not existing, matching
	// Alexis's 19.10.2001 change in Search_GOB_By_Name).
	if id, err := strconv.ParseInt(name, 10, 64); err == nil {
		cand := searchResult{
			obj:      New(t, id),
			position: -1,
			dist:     0,
		}
		return r.considerBetter(ctx, best, cand, opts.PositionID)
	}

	cols := ti.NameColumnsEN
	if opts.Lang.IsGerman() {
		cols = ti.NameColumnsDE
	}
	if len(cols) == 0 {
		return nil
	}

	var selectCols []string
	for _, c := range cols {
		selectCols = append(selectCols, fmt.Sprintf("COALESCE(%s, '')", c))
	}
	selectCols = append(selectCols, ti.PKColumn)

	var query string
	var args []any
	if ti.Scoped {
		query = fmt.Sprintf(`SELECT %s FROM %s WHERE game_id = ? AND %s > 0 ORDER BY %s`,
			strings.Join(selectCols, ", "), ti.Table, ti.PKColumn, ti.PKColumn)
		args = []any{r.gameID}
	} else {
		query = fmt.Sprintf(`SELECT %s FROM %s WHERE %s > 0 ORDER BY %s`,
			strings.Join(selectCols, ", "), ti.Table, ti.PKColumn, ti.PKColumn)
	}

	rows, err := r.q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	hasSpace := strings.Contains(name, " ")
	scanDest := make([]any, len(cols)+1)
	vals := make([]string, len(cols))
	var id int64
	for i := range cols {
		scanDest[i] = &vals[i]
	}
	scanDest[len(cols)] = &id

	for rows.Next() {
		if err := rows.Scan(scanDest...); err != nil {
			return err
		}
		if t == Character {
			first := strings.ToUpper(strings.TrimSpace(vals[0]))
			family := strings.ToUpper(strings.TrimSpace(vals[1]))
			appellation := strings.ToUpper(strings.TrimSpace(vals[2]))
			presented := strings.ToUpper(strings.TrimSpace(vals[3]))

			var primary string
			switch {
			case hasSpace:
				primary = strings.TrimSpace(first + " " + family)
			case first != "":
				primary = first
			case appellation != "":
				primary = appellation
			default:
				primary = family
			}
			dist := text.Levenshtein(name, primary, maxNameEditDistance)
			if dist <= maxNameEditDistance {
				if err := r.considerBetter(ctx, best, searchResult{obj: New(t, id), position: -1, dist: dist}, opts.PositionID); err != nil {
					return err
				}
			}
			if hasSpace && strings.Contains(presented, " ") {
				dist2 := text.Levenshtein(name, presented, maxNameEditDistance)
				if dist2 <= maxNameEditDistance {
					if err := r.considerBetter(ctx, best, searchResult{obj: New(t, id), position: -1, dist: dist2}, opts.PositionID); err != nil {
						return err
					}
				}
			}
			continue
		}

		for _, v := range vals {
			if v == "" {
				continue
			}
			dist := text.Levenshtein(name, strings.ToUpper(v), maxNameEditDistance)
			if dist <= maxNameEditDistance {
				if err := r.considerBetter(ctx, best, searchResult{obj: New(t, id), position: -1, dist: dist}, opts.PositionID); err != nil {
					return err
				}
			}
		}
	}
	return rows.Err()
}

func (r *Resolver) considerBetter(ctx context.Context, best *searchResult, cand searchResult, preferredPos int64) error {
	if cand.dist > maxNameEditDistance {
		return nil
	}
	if best.obj.IsZero() || best.obj.ID == 0 || cand.obj.Type == Area || cand.dist < best.dist {
		*best = cand
		return nil
	}
	if cand.dist > best.dist {
		return nil
	}
	// Tie-break: prefer objects owned by preferredPos, then lower ID.
	if preferredPos > 0 {
		if cand.position < 0 {
			pos, err := r.PositionOf(ctx, cand.obj)
			if err != nil {
				return err
			}
			cand.position = pos
		}
		if best.position < 0 {
			pos, err := r.PositionOf(ctx, best.obj)
			if err != nil {
				return err
			}
			best.position = pos
		}
		candOwn := cand.position == preferredPos
		bestOwn := best.position == preferredPos
		if candOwn && !bestOwn {
			*best = cand
			return nil
		}
		if bestOwn && !candOwn {
			return nil
		}
	}
	if cand.obj.ID < best.obj.ID {
		*best = cand
	}
	return nil
}

// ReportNameOptions configures ReportName (Report_GOB_Name).
type ReportNameOptions struct {
	IncludeTypeName  bool
	Plural           bool
	QuoteName        bool
	UsePresentedName bool // for characters: use name_presented instead of first + family
	OmitMap          bool // for areas: omit map id when on default map
}

// NameOf implements the display subset of mstd_game_object.Name_Of.
func (r *Resolver) NameOf(ctx context.Context, obj Object, lang text.Lang, plural bool) (string, error) {
	if obj.IsZero() {
		return "", nil
	}
	switch obj.Type {
	case Area:
		return FormatCoordinate(obj, false), nil

	case Character:
		if obj.ID == 0 {
			if lang.IsGerman() {
				return "niemand", nil
			}
			return "nobody", nil
		}
		col := "name_presented"
		if lang.IsGerman() {
			col = "name_presented_german"
		}
		var presented, first, family, appellation string
		err := r.q.QueryRowContext(ctx,
			fmt.Sprintf(`SELECT COALESCE(%s, ''), COALESCE(first_name, ''), COALESCE(family_name, ''), COALESCE(appellation, '') FROM characters WHERE game_id = ? AND id = ?`, col),
			r.gameID, obj.ID,
		).Scan(&presented, &first, &family, &appellation)
		if err == sql.ErrNoRows {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if presented != "" {
			return strings.TrimSpace(presented), nil
		}
		full := strings.TrimSpace(first + " " + family)
		if full != "" {
			return full, nil
		}
		return strings.TrimSpace(appellation), nil

	case Item:
		col := "item_name"
		if plural {
			col = "plural_name"
		}
		if lang.IsGerman() {
			col += "_german"
		}
		var name string
		err := r.q.QueryRowContext(ctx,
			fmt.Sprintf(`SELECT COALESCE(%s, '') FROM items WHERE game_id = ? AND id = ?`, col),
			r.gameID, obj.ID,
		).Scan(&name)
		if err == sql.ErrNoRows {
			return "", nil
		}
		return name, err

	default:
		ti, ok := r.types[obj.Type]
		if !ok || ti.Table == "" {
			return "", nil
		}
		cols := ti.NameColumnsEN
		if lang.IsGerman() {
			cols = ti.NameColumnsDE
		}
		if len(cols) == 0 {
			return "", nil
		}
		var query string
		var args []any
		if ti.Scoped {
			query = fmt.Sprintf(`SELECT COALESCE(%s, '') FROM %s WHERE game_id = ? AND %s = ?`, cols[0], ti.Table, ti.PKColumn)
			args = []any{r.gameID, obj.ID}
		} else {
			query = fmt.Sprintf(`SELECT COALESCE(%s, '') FROM %s WHERE %s = ?`, cols[0], ti.Table, ti.PKColumn)
			args = []any{obj.ID}
		}
		var name string
		err := r.q.QueryRowContext(ctx, query, args...).Scan(&name)
		if err == sql.ErrNoRows {
			return "", nil
		}
		return name, err
	}
}

// ReportName implements the core display subset of mstd_game_object.Report_GOB_Name.
func (r *Resolver) ReportName(ctx context.Context, obj Object, lang text.Lang, opts ReportNameOptions) (string, error) {
	if obj.IsZero() {
		return "", nil
	}
	if obj.Type == Area {
		return "(" + FormatCoordinate(obj, opts.OmitMap) + ")", nil
	}

	var name string
	var err error
	if obj.Type == Character && !opts.UsePresentedName {
		if obj.ID == 0 {
			if lang.IsGerman() {
				name = "niemand"
			} else {
				name = "nobody"
			}
		} else {
			var first, family, appellation string
			err = r.q.QueryRowContext(ctx,
				`SELECT COALESCE(first_name, ''), COALESCE(family_name, ''), COALESCE(appellation, '') FROM characters WHERE game_id = ? AND id = ?`,
				r.gameID, obj.ID,
			).Scan(&first, &family, &appellation)
			if err != nil && err != sql.ErrNoRows {
				return "", err
			}
			name = strings.TrimSpace(first + " " + family)
			if name == "" {
				if appellation != "" {
					name = "'" + appellation + "'"
				} else {
					name, err = r.NameOf(ctx, obj, lang, false)
					if err != nil {
						return "", err
					}
				}
			}
		}
	} else {
		name, err = r.NameOf(ctx, obj, lang, opts.Plural)
		if err != nil {
			return "", err
		}
	}

	if opts.QuoteName && name != "" {
		name = "'" + name + "'"
	}

	typeName := ""
	if opts.IncludeTypeName {
		typeName = r.TypeName(obj.Type, lang, opts.Plural, false)
	}
	idPart := text.ReportIDFormat(obj.ID, lang, typeName, true)
	if name == "" {
		return idPart, nil
	}
	return name + " " + idPart, nil
}
