package orders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"app/game/objects"
	"app/game/random"
)

func defaultExpressions() map[string]ExprFunc {
	return map[string]ExprFunc{
		"ORSU": exprOrderSuccessful,
		"INSA": exprInSameArea,
		"ISFO": exprIsMyFollower,
		"INBU": exprInsideBuilding,
		"INHA": exprInsideHabitation,
		"INGR": exprInsideGroup,
		"HAST": exprHasTimeLeft,
		"HASA": exprHasAbleness,
		"HASI": exprHasItem,
	}
}

// parseRefID extracts an object type prefix (lowercased, optional) and numeric ID
// from a canonical reference like "c#93012" or 93012.
func parseRefID(v Value) (prefix string, id int64) {
	s := strings.TrimSpace(v.String())
	if s == "" {
		return "", 0
	}
	if p, rest, ok := strings.Cut(s, "#"); ok {
		prefix = strings.ToLower(strings.TrimSpace(p))
		s = strings.TrimSpace(rest)
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return prefix, 0
	}
	return prefix, n
}

// exprOrderSuccessful implements myr_ORder_SUccessful (ORSU).
func exprOrderSuccessful(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 1 {
		return BoolValue(false), nil
	}
	orderID := args[0].Int64()
	if orderID <= 0 {
		return BoolValue(false), nil
	}
	includeHalf := len(args) >= 2 && !args[1].IsNull() && args[1].Bool()

	var status int
	err := env.Executor.DB.QueryRowContext(ctx,
		`SELECT COALESCE(order_execution_status_id, 0) FROM scheduled_orders WHERE game_id = ? AND position_id = ? AND id = ?`,
		env.Executor.GameID, env.PositionID, orderID,
	).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return BoolValue(false), nil
		}
		return BoolValue(false), err
	}
	if status == StatusSuccessful || (includeHalf && status == StatusHalfSuccessful) {
		return BoolValue(true), nil
	}
	return BoolValue(false), nil
}

// exprIsMyFollower implements myr_IS_my_FOllower (ISFO).
func exprIsMyFollower(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 1 {
		return BoolValue(false), nil
	}
	_, id := parseRefID(args[0])
	if id <= 0 {
		return BoolValue(false), nil
	}
	var posID int64
	err := env.Executor.DB.QueryRowContext(ctx,
		`SELECT COALESCE(ordering_game_position, 0) FROM characters WHERE game_id = ? AND id = ?`,
		env.Executor.GameID, id,
	).Scan(&posID)
	if err != nil {
		return BoolValue(false), nil
	}
	return BoolValue(posID == env.PositionID), nil
}

// exprInsideGroup implements myr_INside_GRoup (INGR).
func exprInsideGroup(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 2 {
		return BoolValue(false), nil
	}
	p1, id1 := parseRefID(args[0])
	_, groupID := parseRefID(args[1])
	if id1 <= 0 || groupID <= 0 {
		return BoolValue(false), nil
	}
	var cur int64
	if p1 == "g" {
		err := env.Executor.DB.QueryRowContext(ctx,
			`SELECT COALESCE(parent_group_id, 0) FROM groups WHERE game_id = ? AND id = ?`,
			env.Executor.GameID, id1,
		).Scan(&cur)
		return BoolValue(err == nil && cur == groupID), nil
	}
	err := env.Executor.DB.QueryRowContext(ctx,
		`SELECT COALESCE(group_id, 0) FROM characters WHERE game_id = ? AND id = ?`,
		env.Executor.GameID, id1,
	).Scan(&cur)
	return BoolValue(err == nil && cur == groupID), nil
}

// exprInsideBuilding implements myr_INside_BUilding (INBU).
func exprInsideBuilding(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 2 {
		return BoolValue(false), nil
	}
	p1, id1 := parseRefID(args[0])
	_, bldID := parseRefID(args[1])
	if id1 <= 0 || bldID <= 0 {
		return BoolValue(false), nil
	}
	var cur int64
	if p1 == "g" {
		err := env.Executor.DB.QueryRowContext(ctx,
			`SELECT COALESCE(building_id, 0) FROM groups WHERE game_id = ? AND id = ?`,
			env.Executor.GameID, id1,
		).Scan(&cur)
		return BoolValue(err == nil && cur == bldID), nil
	}
	err := env.Executor.DB.QueryRowContext(ctx,
		`SELECT COALESCE(building_id, 0) FROM characters WHERE game_id = ? AND id = ?`,
		env.Executor.GameID, id1,
	).Scan(&cur)
	return BoolValue(err == nil && cur == bldID), nil
}

// exprInsideHabitation implements myr_INside_HAbitation (INHA).
func exprInsideHabitation(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 2 {
		return BoolValue(false), nil
	}
	p1, id1 := parseRefID(args[0])
	_, habID := parseRefID(args[1])
	if id1 <= 0 || habID <= 0 {
		return BoolValue(false), nil
	}
	var cur int64
	if p1 == "g" {
		err := env.Executor.DB.QueryRowContext(ctx,
			`SELECT COALESCE(habitation_id, 0) FROM groups WHERE game_id = ? AND id = ?`,
			env.Executor.GameID, id1,
		).Scan(&cur)
		return BoolValue(err == nil && cur == habID), nil
	}
	err := env.Executor.DB.QueryRowContext(ctx,
		`SELECT COALESCE(habitation_id, 0) FROM characters WHERE game_id = ? AND id = ?`,
		env.Executor.GameID, id1,
	).Scan(&cur)
	return BoolValue(err == nil && cur == habID), nil
}

// exprInSameArea implements myr_IN_Same_Area (INSA).
func exprInSameArea(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 2 {
		return BoolValue(false), nil
	}
	m1, x1, y1, ok1 := objectCoords(ctx, env.Executor.DB, env.Executor.GameID, args[0])
	m2, x2, y2, ok2 := objectCoords(ctx, env.Executor.DB, env.Executor.GameID, args[1])
	return BoolValue(ok1 && ok2 && m1 == m2 && x1 == x2 && y1 == y2), nil
}

func objectCoords(ctx context.Context, db DBExecer, gameID int64, v Value) (m, x, y int64, ok bool) {
	prefix, id := parseRefID(v)
	if id <= 0 {
		return 0, 0, 0, false
	}
	var query string
	switch prefix {
	case "g":
		query = `SELECT COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0) FROM groups WHERE game_id = ? AND id = ?`
	case "h", "s":
		query = `SELECT COALESCE(map_id, 0), COALESCE(x_coord_id, 0), COALESCE(y_coord_id, 0) FROM habitations WHERE game_id = ? AND id = ?`
	default:
		query = `SELECT COALESCE(body_map_id, 0), COALESCE(body_x_coord_id, 0), COALESCE(body_y_coord_id, 0) FROM characters WHERE game_id = ? AND id = ?`
	}
	if err := db.QueryRowContext(ctx, query, gameID, id).Scan(&m, &x, &y); err != nil || m <= 0 {
		return 0, 0, 0, false
	}
	return m, x, y, true
}

// exprHasTimeLeft implements myr_HaS_Time_left (HAST) for characters, groups, and soldier units.
func exprHasTimeLeft(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 1 {
		return NumberValue(0), nil
	}
	p1, id := parseRefID(args[0])
	if id <= 0 {
		return NumberValue(0), nil
	}
	obj := objects.New(objects.Character, id)
	switch p1 {
	case "g":
		obj.Type = objects.Group
	case "u", "su", "so":
		obj.Type = objects.SoldierUnit
	}
	t, err := GOBTimeLeft(ctx, env.Executor.DB, env.Executor.GameID, obj)
	if err != nil {
		return NumberValue(0), nil
	}
	return NumberValue(random.Round(max(0, t), 3)), nil
}

// emptyGroupTimeLeft is the one second Get_GOBs_Time_Left gives an object
// without persons, so that an empty group's orders reach their own checks
// instead of failing for lack of time.
const emptyGroupTimeLeft = 1.0 / (24 * 60 * 60)

// GOBTimeLeft implements morg_player_order_execution.Get_GOBs_Time_Left: the
// least time left among obj's persons (objects.Persons), or one second when
// it has none.
func GOBTimeLeft(ctx context.Context, q objects.Queryer, gameID int64, obj objects.Object) (float64, error) {
	persons, err := objects.Persons(ctx, q, gameID, obj)
	if err != nil {
		return 0, err
	}
	if len(persons) == 0 {
		return emptyGroupTimeLeft, nil
	}
	least := math.Inf(1)
	for _, p := range persons {
		query := `SELECT COALESCE(time_left, 0) FROM characters WHERE game_id = ? AND id = ?`
		if p.Type == objects.SoldierUnit {
			query = `SELECT COALESCE(time_left, 0) FROM soldier_units WHERE game_id = ? AND id = ?`
		}
		var t float64
		err := q.QueryRowContext(ctx, query, gameID, p.ID).Scan(&t)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("time left of game object type %d #%d: %w", p.Type, p.ID, err)
		}
		least = min(least, t)
	}
	return least, nil
}

// exprHasAbleness implements myr_HAS_Ableness (HASA) matching mstd_character.Current_Ableness.
func exprHasAbleness(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 1 {
		return NumberValue(0), nil
	}
	_, id := parseRefID(args[0])
	if id <= 0 {
		return NumberValue(0), nil
	}
	var health, freshness, soulHealth, age, maturityAge float64
	var sep, mat int
	err := env.Executor.DB.QueryRowContext(ctx, `
		SELECT COALESCE(c.current_health, 0), COALESCE(c.current_freshness, 0),
		       COALESCE(c.current_soul_health, 1), COALESCE(c.age, 20),
		       COALESCE(r.maturity_age, 16), COALESCE(c.separated_soul, 0),
		       COALESCE(c.soul_materializing, 0)
		FROM characters c
		LEFT JOIN races r ON r.game_id = c.game_id AND r.id = c.race_id
		WHERE c.game_id = ? AND c.id = ?
	`, env.Executor.GameID, id).Scan(&health, &freshness, &soulHealth, &age, &maturityAge, &sep, &mat)
	if err != nil {
		return NumberValue(0), nil
	}
	if sep == 0 && health <= 0 {
		return NumberValue(0), nil
	}
	ableness := 1.0
	if maturityAge > 0 && age < maturityAge {
		ableness *= math.Max(0, age/maturityAge)
	}
	if freshness < 0 {
		freshness = 0
	}
	if sep == 0 && mat == 0 {
		ableness *= math.Sqrt(freshness) * health
	} else {
		if soulHealth <= 0 {
			return NumberValue(0), nil
		}
		ableness *= math.Sqrt(freshness) * soulHealth
	}
	if ableness < 0 {
		ableness = 0
	} else if ableness > 1 {
		ableness = 1
	}
	return NumberValue(ableness), nil
}

// exprHasItem implements myr_HAS_Item (HASI).
func exprHasItem(ctx context.Context, env *ExecEnv, args []Value) (Value, error) {
	if len(args) < 2 {
		return NumberValue(0), nil
	}
	p1, ownerID := parseRefID(args[0])
	_, itemID := parseRefID(args[1])
	if ownerID <= 0 || itemID <= 0 {
		return NumberValue(0), nil
	}
	var total float64
	var query string
	switch p1 {
	case "g":
		query = `SELECT COALESCE(SUM(COALESCE(amount, 0) + COALESCE(fraction, 0)), 0) FROM group_x_items WHERE game_id = ? AND group_id = ? AND item_id = ?`
	case "b", "gd":
		query = `SELECT COALESCE(SUM(COALESCE(amount, 0) + COALESCE(fraction, 0)), 0) FROM building_x_items WHERE game_id = ? AND building_id = ? AND item_id = ?`
	default:
		query = `SELECT COALESCE(SUM(COALESCE(amount, 0) + COALESCE(fraction, 0)), 0) FROM character_x_items WHERE game_id = ? AND character_id = ? AND item_id = ?`
	}
	if err := env.Executor.DB.QueryRowContext(ctx, query, env.Executor.GameID, ownerID, itemID).Scan(&total); err != nil {
		return NumberValue(0), nil
	}
	return NumberValue(total), nil
}
