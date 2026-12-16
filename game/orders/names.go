package orders

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"app/game/objects"
	gametext "app/game/text"
)

// parameterObjectTypes maps a tfix_order_additional_parameter_type to the
// object types GOB_by_Name may return for it, as the generated order code
// passed them (mod_create_code_and_objects.Order_Parameter_GOB_Type_Array).
// A nil list allows every type; a type missing from the map is not an object.
var parameterObjectTypes = map[int][]objects.Type{
	1:  nil, // game world object
	6:  {objects.Item},
	7:  {objects.Character},
	9:  {objects.Skill},
	12: {objects.Group},
	13: {objects.Dungeon},
	14: {objects.Character, objects.Group},
	15: {objects.Character, objects.Building},
	16: {objects.Building},
	17: {objects.Skill, objects.Language},
	18: {objects.Character, objects.Group, objects.SoldierUnit},
	20: {objects.Habitation},
	21: {objects.CharacterClass},
	22: {objects.Estate, objects.Habitation, objects.Region},
	23: {objects.Character, objects.Group, objects.Building, objects.Habitation, objects.Estate},
	24: {objects.Character, objects.Group, objects.Building},
	25: {objects.SoldierUnit},
}

// objectSlot is a runtime argument, counted from the order's first runtime
// parameter, that names a game object of one of the allowed types.
type objectSlot struct {
	offset  int
	allowed []objects.Type
}

// loadObjectSlots reads which runtime arguments of each order name objects:
// the executor at offset 0 and each additional parameter at its sequence.
func loadObjectSlots(ctx context.Context, db DBExecer, gameID int64) (map[string][]objectSlot, error) {
	slots := map[string][]objectSlot{}
	add := func(rows *sql.Rows) error {
		defer rows.Close()
		for rows.Next() {
			var code string
			var offset, paramType int
			if err := rows.Scan(&code, &offset, &paramType); err != nil {
				return err
			}
			if allowed, ok := parameterObjectTypes[paramType]; ok || offset == 0 {
				code = strings.ToUpper(strings.TrimSpace(code))
				slots[code] = append(slots[code], objectSlot{offset: offset, allowed: allowed})
			}
		}
		return rows.Err()
	}

	// Every action resolves its executor; Order_Parameter_GOB_Type_Array
	// leaves the types open for parameter types it does not list.
	rows, err := db.QueryContext(ctx, `
		SELECT id, 0, COALESCE(executor_parameter_type_id, 0)
		FROM orders WHERE order_type_id IN (?, ?)`, CharacterAction, OrganizationalAction)
	if err != nil {
		return nil, fmt.Errorf("load order executor types: %w", err)
	}
	if err := add(rows); err != nil {
		return nil, fmt.Errorf("load order executor types: %w", err)
	}
	rows, err = db.QueryContext(ctx, `
		SELECT x.order_code_id, x.sequence, COALESCE(p.order_additional_parameter_type_id, 0)
		FROM order_x_order_parameters x
		JOIN order_additional_parameters p ON p.id = x.order_additional_parameter_id
		WHERE x.game_id = ? AND x.sequence > 0`, gameID)
	if err != nil {
		return nil, fmt.Errorf("load order parameter types: %w", err)
	}
	if err := add(rows); err != nil {
		return nil, fmt.Errorf("load order parameter types: %w", err)
	}
	return slots, nil
}

// resolveNames replaces object names in an action's arguments with "c#93012"
// style references, as the legacy order code did by reading each object
// argument through GOB_by_Name with the ordering position and its language.
// IDs, coordinates and names that match nothing are left as written.
func (e *Executor) resolveNames(ctx context.Context, env *ExecEnv, code string, args []Value) error {
	if e.objectSlots == nil {
		slots, err := loadObjectSlots(ctx, e.DB, e.GameID)
		if err != nil {
			return err
		}
		e.objectSlots = slots
	}
	slots := e.objectSlots[code]
	if len(slots) == 0 {
		return nil
	}

	var resolver *objects.Resolver
	var opts objects.LookupOptions
	for _, slot := range slots {
		i := env.Order.FirstRuntimeParamIndex + slot.offset
		if i < 0 || i >= len(args) || args[i].v.kind != kindString {
			continue
		}
		raw := args[i].v.str
		if resolver == nil {
			var err error
			if resolver, err = objects.LoadResolver(ctx, e.DB, e.GameID); err != nil {
				return err
			}
			if opts.Lang, err = e.positionLanguage(ctx, env.PositionID); err != nil {
				return err
			}
			opts.PositionID = env.PositionID
		}
		if _, _, _, body := resolver.ParseRef(raw, opts.Lang); isWholeNumber(body) {
			continue
		}
		// Coordinates such as "25/17" name an area, which GOB_by_Name returned
		// on the player's default map and the actions read themselves on the
		// mover's map. The map passed here only lets "x/y" parse.
		if _, ok := objects.ParseCoordinate(raw, 1); ok {
			continue
		}
		opts.AllowedTypes = slot.allowed
		obj, err := resolver.ByName(ctx, raw, opts)
		if err != nil {
			return fmt.Errorf("resolve %q: %w", raw, err)
		}
		if obj.IsZero() || obj.Type == objects.Area {
			continue
		}
		info, ok := resolver.TypeInfo(obj.Type)
		if !ok || info.InputLetters == "" {
			args[i] = Value{v: number(float64(obj.ID))}
			continue
		}
		args[i] = Value{v: text(fmt.Sprintf("%s#%d", info.InputLetters, obj.ID))}
	}
	return nil
}

func (e *Executor) positionLanguage(ctx context.Context, positionID int64) (gametext.Lang, error) {
	var german bool
	err := e.DB.QueryRowContext(ctx, `
		SELECT COALESCE(alternative_language, 0) FROM positions WHERE game_id = ? AND id = ?`,
		e.GameID, positionID).Scan(&german)
	switch {
	case err == sql.ErrNoRows:
		return gametext.English, nil
	case err != nil:
		return "", fmt.Errorf("load position language: %w", err)
	case german:
		return gametext.German, nil
	}
	return gametext.English, nil
}

func isWholeNumber(s string) bool {
	_, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return err == nil
}
