package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"app/game/objects"
	"app/game/orders"
)

// setParamKind is the data type msim_set_parameter reads from a legacy
// column's prefix: db, fi, dn, dl or ds.
type setParamKind int

const (
	setBool     setParamKind = iota // db: a number, True or False
	setID                           // fi: a number, or a name when the parameter has a lookup
	setFraction                     // dn applying_stealth: a number clamped to 0..1
	setLong                         // dl: a number
	setString                       // ds: text, with "" stored as Null
)

// setParam is the column one parameter constant writes. The constants are the
// ci_SETx_* values of msim_set_parameter, which tfix_order_constant repeats.
type setParam struct {
	column string
	kind   setParamKind
	// lookup checks an ID, or finds one by name; nil accepts any number.
	lookup idLookup
	// atMost and atLeast name the constant of the other size limit, which
	// the new value must not pass.
	atMost, atLeast int64
}

type idLookup func(ctx context.Context, db DB, gameID, objectID int64, v orders.Value) (id int64, ok bool, err error)

var characterParams = map[int64]setParam{
	1:  {column: "use_appellation_in_name", kind: setBool},
	2:  {column: "use_appellation_as_prefix", kind: setBool},
	3:  {column: "use_first_name", kind: setBool},
	4:  {column: "use_family_name", kind: setBool},
	5:  {column: "use_origin", kind: setBool},
	6:  {column: "use_title", kind: setBool},
	7:  {column: "use_title_as_prefix", kind: setBool},
	8:  {column: "detailed_play", kind: setBool},
	9:  {column: "detailed_report", kind: setBool},
	10: {column: "transfer_spells", kind: setBool},
	11: {column: "transfer_abilities", kind: setBool},
	12: {column: "traveling_incognito", kind: setBool},
	13: {column: "allow_item_transfer", kind: setBool},
	14: {column: "applying_stealth", kind: setFraction},
	15: {column: "title_of_choice_id", kind: setID, lookup: titleHeldBy},
	16: {column: "combat_tactic_id", kind: setID, lookup: namedID("character_tactics", "character_tactic_name", "character_tactic_name_german", "character_tactic_description_german")},
}

var groupParams = map[int64]setParam{
	1:  {column: "strategy_id", kind: setID, lookup: namedID("group_strategies", "strategy_name", "strategy_name_german")},
	2:  {column: "default_strategy_id", kind: setID, lookup: namedID("group_strategies", "strategy_name", "strategy_name_german")},
	3:  {column: "tactic_id", kind: setID}, // the legacy check never looked the tactic up
	4:  {column: "applying_stealth", kind: setFraction},
	5:  {column: "allow_character_transfer", kind: setBool},
	6:  {column: "allow_item_transfer", kind: setBool},
	7:  {column: "allow_soldier_transfer", kind: setBool},
	8:  {column: "minimum_size", kind: setLong, atMost: 9},
	9:  {column: "maximum_size", kind: setLong, atLeast: 8},
	10: {column: "accept_honor_duel", kind: setBool},
	11: {column: "group_name", kind: setString},
	12: {column: "group_name_german", kind: setString},
	13: {column: "operational_feint_id", kind: setID, lookup: namedID("operational_feints", "operational_feint_name", "operational_feint_name_german")},
}

// positionParams leaves out 1 to 5 and 9 (holiday substitute, mailing modes,
// compression and default map), which have no column in positions.
var positionParams = map[int64]setParam{
	6:  {column: "alternative_language", kind: setBool},
	7:  {column: "default_retries", kind: setLong},
	8:  {column: "default_order_urgency", kind: setBool},
	10: {column: "translate_messages", kind: setBool},
	11: {column: "numeric_report", kind: setBool},
	12: {column: "show_compiler_report", kind: setBool},
	13: {column: "show_position_data", kind: setBool},
	14: {column: "show_character_data", kind: setBool},
	15: {column: "show_building_data", kind: setBool},
	16: {column: "show_habitation_data", kind: setBool},
	17: {column: "show_estate_data", kind: setBool},
	18: {column: "show_group_data", kind: setBool},
	19: {column: "group_events_by_object", kind: setBool},
	20: {column: "sort_objects_by_id", kind: setBool},
}

// accountParams leaves out 2 to 12 (holiday dates and the postal address),
// which have no column in accounts.
var accountParams = map[int64]setParam{
	1: {column: "allow_holiday_substitute", kind: setBool},
}

// setTarget is the row a SETx order changes.
type setTarget struct {
	table  string
	where  string // such as "game_id = ? AND id = ?"
	key    []any
	gameID int64
	id     int64
}

// setParameters writes constant and value pairs like msim_set_parameter: a pair
// with an unknown constant or a bad value changes nothing, and the order is
// successful only when every pair was written and half successful when some were.
func setParameters(ctx context.Context, db DB, t setTarget, params map[int64]setParam, pairs []orders.Value) (int, error) {
	if len(pairs) == 0 || len(pairs)%2 != 0 {
		return orders.StatusUserError, nil
	}
	written, refused := 0, 0
	for i := 0; i < len(pairs); i += 2 {
		p, known := params[pairs[i].Int64()]
		if !known {
			refused++
			continue
		}
		val, ok, err := p.value(ctx, db, t, pairs[i+1])
		if err == nil && ok && (p.atMost != 0 || p.atLeast != 0) {
			ok, err = t.withinLimit(ctx, db, params, pairs, p, pairs[i+1])
		}
		if err != nil {
			return orders.StatusSystemError, err
		}
		if !ok {
			refused++
			continue
		}
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`UPDATE %s SET %s = ? WHERE %s`, t.table, p.column, t.where), append([]any{val}, t.key...)...); err != nil {
			return orders.StatusSystemError, err
		}
		written++
	}
	switch {
	case refused == 0:
		return orders.StatusSuccessful, nil
	case written > 0:
		return orders.StatusHalfSuccessful, nil
	}
	return orders.StatusUnsuccessful, nil
}

// value converts v to what p's column stores; ok is false when the legacy
// data checks refuse it.
func (p setParam) value(ctx context.Context, db DB, t setTarget, v orders.Value) (any, bool, error) {
	if v.IsNull() {
		return nil, false, nil
	}
	switch p.kind {
	case setBool:
		b, ok := v.ParseBool()
		return boolToInt(b), ok, nil
	case setID:
		if p.lookup != nil {
			return p.lookup(ctx, db, t.gameID, t.id, v)
		}
		_, ok := v.ParseNumber()
		return v.Int64(), ok, nil
	case setFraction:
		f, ok := v.ParseNumber()
		return min(max(f, 0), 1), ok, nil
	case setLong:
		_, ok := v.ParseNumber()
		return v.Int64(), ok, nil
	case setString:
		if s := v.String(); s != "" {
			return s, true, nil
		}
		return nil, true, nil
	}
	return nil, false, nil
}

// withinLimit applies Set_Parameter_Min_Max: the other limit comes from the
// same order when it sets it too, otherwise from the row. A Null limit refuses
// the value, as the legacy comparison with Null did.
func (t setTarget) withinLimit(ctx context.Context, db DB, params map[int64]setParam, pairs []orders.Value, p setParam, v orders.Value) (bool, error) {
	other := p.atMost + p.atLeast
	limit, found := 0.0, false
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i].Int64() == other {
			limit, found = pairs[i+1].ParseNumber()
			if !found {
				return false, nil
			}
			break
		}
	}
	if !found {
		var stored sql.NullFloat64
		if err := db.QueryRowContext(ctx, fmt.Sprintf(`SELECT %s FROM %s WHERE %s`, params[other].column, t.table, t.where), t.key...).Scan(&stored); err != nil {
			return false, err
		}
		if !stored.Valid {
			return false, nil
		}
		limit = stored.Float64
	}
	f, _ := v.ParseNumber()
	if p.atMost != 0 {
		return f <= limit, nil
	}
	return f >= limit, nil
}

// namedID applies Set_Parameter_ID_Check: a number must be an ID in table, and
// text picks the first row whose name in one of columns starts with it.
func namedID(table string, columns ...string) idLookup {
	return func(ctx context.Context, db DB, _, _ int64, v orders.Value) (int64, bool, error) {
		if _, numeric := v.ParseNumber(); numeric {
			return lookupID(db.QueryRowContext(ctx, fmt.Sprintf(`SELECT id FROM %s WHERE id = ?`, table), v.Int64()))
		}
		conds := make([]string, len(columns))
		args := make([]any, len(columns))
		for i, c := range columns {
			conds[i] = c + ` LIKE ? ESCAPE '\'`
			args[i] = likePrefix(v.String())
		}
		return lookupID(db.QueryRowContext(ctx, fmt.Sprintf(`SELECT id FROM %s WHERE %s ORDER BY id LIMIT 1`, table, strings.Join(conds, " OR ")), args...))
	}
}

// titleHeldBy applies SETC_Param_Title_Integrity: the title, given by ID or
// by the start of its name, must be the character's own or a standard title.
func titleHeldBy(ctx context.Context, db DB, gameID, charID int64, v orders.Value) (int64, bool, error) {
	id := v.Int64()
	if _, numeric := v.ParseNumber(); !numeric {
		prefix := likePrefix(v.String())
		var ok bool
		var err error
		id, ok, err = lookupID(db.QueryRowContext(ctx, `
			SELECT id FROM titles
			WHERE game_id = ? AND (full_title_name LIKE ? ESCAPE '\' OR full_title_name_female LIKE ? ESCAPE '\')
			ORDER BY id LIMIT 1`, gameID, prefix, prefix))
		if err != nil || !ok {
			return 0, false, err
		}
	}
	var held bool
	err := db.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM standard_titles WHERE game_id = ? AND title_id = ? AND character_id = ?)
		    OR EXISTS (SELECT 1 FROM titles WHERE game_id = ? AND id = ? AND title_holder_id = ?)`,
		gameID, id, charID, gameID, id, charID).Scan(&held)
	return id, held, err
}

func lookupID(row *sql.Row) (int64, bool, error) {
	var id int64
	err := row.Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	return id, err == nil, err
}

// likePrefix matches text at the start of a name, like Access's LIKE 'text*'.
func likePrefix(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s) + "%"
}

// ActionSetCharacterParam implements myr_SET_Character_parameter (SETC) / Set_Character_Parameter.
func ActionSetCharacterParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SETC missing character"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, charID := parseObjectArg(args[idx], int(objects.Character))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), charID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if charID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: charID, Message: "invalid character for SETC"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: charID}, objects.Object{}, aliveCheck, env.Executor); !ok {
		return res
	}
	t := setTarget{table: "characters", where: "game_id = ? AND id = ?", key: []any{gameID, charID}, gameID: gameID, id: charID}
	status, err := setParameters(ctx, db, t, characterParams, args[idx+1:])
	return setResult(status, err, int(objects.Character), charID)
}

// ActionSetGroupParam implements myr_SET_Group_parameter (SETG) / Set_Group_Parameter.
func ActionSetGroupParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SETG missing group"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, groupID := parseObjectArg(args[idx], int(objects.Group))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Group), groupID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if groupID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Group), ExecutorID: groupID, Message: "invalid group for SETG"}
	}
	t := setTarget{table: "groups", where: "game_id = ? AND id = ?", key: []any{gameID, groupID}, gameID: gameID, id: groupID}
	status, err := setParameters(ctx, db, t, groupParams, args[idx+1:])
	return setResult(status, err, int(objects.Group), groupID)
}

// ActionSetPositionParam implements myr_SET_Position_parameter (SETP) / Set_Position_Parameter.
func ActionSetPositionParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	gameID := env.Executor.GameID
	t := setTarget{table: "positions", where: "game_id = ? AND id = ?", key: []any{gameID, env.PositionID}, gameID: gameID, id: env.PositionID}
	status, err := setParameters(ctx, env.Executor.DB, t, positionParams, args[env.Order.FirstRuntimeParamIndex:])
	return setResult(status, err, 0, 0)
}

// ActionSetAccountParam implements myr_SET_Account_parameter (SETA) / Set_Account_Parameter.
func ActionSetAccountParam(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	db := env.Executor.DB
	var acctID int64
	err := db.QueryRowContext(ctx, `SELECT COALESCE(account_id, 0) FROM positions WHERE game_id = ? AND id = ?`, env.Executor.GameID, env.PositionID).Scan(&acctID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || acctID <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, Message: "position has no account"}
	}
	t := setTarget{table: "accounts", where: "id = ?", key: []any{acctID}, id: acctID}
	status, err := setParameters(ctx, db, t, accountParams, args[env.Order.FirstRuntimeParamIndex:])
	return setResult(status, err, 0, 0)
}

func setResult(status int, err error, objType int, objID int64) orders.ActionResult {
	res := orders.ActionResult{Status: status, ExecutorType: objType, ExecutorID: objID}
	if err != nil {
		res.Message = err.Error()
	}
	return res
}
