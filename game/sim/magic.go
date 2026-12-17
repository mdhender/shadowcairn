package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

// FaithInfo holds core faith attributes (mstd_faith).
type FaithInfo struct {
	ID                   int64
	NameEN               string
	NameDE               string
	Miracles             bool
	InterventionModifier float64
	EssencePool          float64
}

// LoadFaith fetches a faith record by ID.
func LoadFaith(ctx context.Context, db DB, gameID, faithID int64) (FaithInfo, error) {
	var f FaithInfo
	var mir int
	err := db.QueryRowContext(ctx, `
		SELECT id, COALESCE(faith_name, ''), COALESCE(faith_name_german, faith_name, ''),
		       COALESCE(miracles, 0), COALESCE(intervention_modifier, 1), COALESCE(essence_pool, 0)
		FROM faiths WHERE game_id = ? AND id = ?
	`, gameID, faithID).Scan(&f.ID, &f.NameEN, &f.NameDE, &mir, &f.InterventionModifier, &f.EssencePool)
	if err != nil {
		return FaithInfo{}, err
	}
	f.Miracles = mir != 0
	return f, nil
}

// LocalMagicFlux returns the magic_flux multiplier at (mapID, x, y), defaulting to 1.0.
func LocalMagicFlux(ctx context.Context, db DB, gameID, mapID, x, y int64) (float64, error) {
	if mapID <= 0 {
		return 1.0, nil
	}
	var flux float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(magic_flux, 1.0) FROM areas
		WHERE game_id = ? AND map_id = ? AND x_coord_id = ? AND y_coord_id = ?
	`, gameID, mapID, x, y).Scan(&flux)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if err != nil || flux <= 0 {
		return 1.0, nil
	}
	return flux, nil
}

// ExpireSpellsInEffect removes expired non-permanent spells from spell_in_effects (mstd_spell_effects).
func ExpireSpellsInEffect(ctx context.Context, db DB, gameID int64, moduleDay int) (int64, error) {
	res, err := db.ExecContext(ctx, `
		DELETE FROM spell_in_effects
		WHERE game_id = ? AND COALESCE(permanent, 0) = 0
		  AND COALESCE(effect_end_day, 0) > 0 AND effect_end_day < ?
	`, gameID, moduleDay)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// makeCastSpellAction implements myr_CAst_SPell (CASP) / msim_magic_spell_generator.
// Runtime args: [0]=caster (char), [1]=spell formula, [2]=casting time, [3...]=targets.
func makeCastSpellAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "CASP missing caster"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, casterID := parseObjectArg(args[idx], int(objects.Character))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), casterID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if casterID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: casterID, Message: "invalid CASP caster"}
		}
		caster, err := LoadCharacterState(ctx, db, gameID, casterID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || caster.CurrentHealth <= 0 || caster.TimeLeft <= 0 || caster.CurrentSoulHealth <= 0.05 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: casterID, Message: "caster unavailable or depleted aura"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: casterID}, objects.Object{}, castSpellCheck, env.Executor); !ok {
			return res
		}

		formula := ""
		if len(args) > idx+1 && !args[idx+1].IsNull() {
			formula = args[idx+1].String()
		}
		symbols, bad, err := parseSpellFormula(ctx, db, gameID, formula)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if len(symbols.symbols) == 0 || bad != "" {
			if err := insertCharacterEventReport(ctx, db, gameID, casterID, env.Executor.Day,
				fmt.Sprintf("But the spell symbol '%s' was unknown or incompatible to the remaining spell.", bad),
				fmt.Sprintf("Jedoch war das Spruchsymbol '%s' unbekannt oder unpassend zum restlichen Zauber.", bad),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: casterID, Message: "unknown spell symbol " + bad}
		}
		castingTime := 1.0
		if len(args) > idx+2 && !args[idx+2].IsNull() {
			castingTime = args[idx+2].Float64()
		}
		targets, err := spellTargets(ctx, db, gameID, caster, args[min(idx+3, len(args)):])
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		m, x, y, _, _, err := characterEffectiveLocation(ctx, db, caster)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		flux, err := LocalMagicFlux(ctx, db, gameID, m, x, y)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		var super float64
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(supernaturalism, 3) FROM characters WHERE game_id = ? AND id = ?`, gameID, casterID).Scan(&super); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		abl := ComputeAbleness(caster)
		strength := math.Round(super*flux*abl*10) / 10
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), casterID, math.Min(caster.TimeLeft, castingTime)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		// Deduct aura cost.
		newAura := random.Clamp(caster.CurrentSoulHealth-0.15, 0, 1)
		if _, err := db.ExecContext(ctx, `UPDATE characters SET current_soul_health = ? WHERE game_id = ? AND id = ?`, newAura, gameID, casterID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if rng.Rnd64() > UnopposedSkillTestProb(super*flux*abl, 2.0) {
			if err := insertCharacterEventReport(ctx, db, gameID, casterID, env.Executor.Day,
				fmt.Sprintf("%s attempted to cast a spell, but the magic fizzled.", caster.NameEN),
				fmt.Sprintf("%s versuchte einen Zauber zu wirken, doch die Magie verpuffte.", caster.NameDE),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: casterID}
		}

		for _, target := range targets {
			if _, err := db.ExecContext(ctx, `
				INSERT INTO spell_in_effects (
					game_id, id, game_object_id, dl_game_object_id, magic_skill_used_id,
					spell_strength, effect_begin_day, effect_end_day, permanent
				) VALUES (?, (SELECT COALESCE(MAX(id), 0) + 1 FROM spell_in_effects WHERE game_id = ?), ?, ?, ?, ?, ?, ?, 0)
			`, gameID, gameID, target.objType, target.id, symbols.skillID, strength, env.Executor.Day, env.Executor.Day+3); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
			if err := insertCharacterEventReport(ctx, db, gameID, casterID, env.Executor.Day,
				fmt.Sprintf("%s cast a spell (strength %.1f) on target #%d.", caster.NameEN, strength, target.id),
				fmt.Sprintf("%s wirkte einen Zauber (Stärke %.1f) auf Ziel Nr. %d.", caster.NameDE, strength, target.id),
			); err != nil {
				return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
			}
		}
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: casterID}
	}
}

// spellFormula is a CASP formula as Parse_Spell_String reads it.
type spellFormula struct {
	symbols []int64
	skillID int64 // every symbol must belong to the same magic skill
}

// maxSpellSymbols is ci_CAST_SPELL_SYMBOL_MAXIMUM; later symbols are ignored.
const maxSpellSymbols = 12

// parseSpellFormula splits formula on "+" into spell symbol names, matched
// without regard to case and then with the symbols' spaces removed. An empty
// name repeats the symbol before it. bad is the first name that is unknown or
// belongs to another skill than the first symbol.
func parseSpellFormula(ctx context.Context, db DB, gameID int64, formula string) (f spellFormula, bad string, err error) {
	var names []string
	start := 0
	for i := 0; i < len(formula); i++ {
		switch {
		case formula[i] == '+':
			names = append(names, formula[start:i])
			start = i + 1
		case i == len(formula)-1:
			names = append(names, formula[start:])
		}
	}
	for _, name := range names {
		if len(f.symbols) == maxSpellSymbols {
			break
		}
		name = strings.TrimSpace(name)
		if name == "" && len(f.symbols) > 0 {
			f.symbols = append(f.symbols, f.symbols[len(f.symbols)-1])
			continue
		}
		var id, skill int64
		err := db.QueryRowContext(ctx, `
			SELECT id, COALESCE(skill_id, 0) FROM spell_symbols
			WHERE game_id = ? AND id > 0
			  AND (spell_symbol_name = ? COLLATE NOCASE OR REPLACE(spell_symbol_name, ' ', '') = ? COLLATE NOCASE)
			ORDER BY spell_symbol_name = ? COLLATE NOCASE DESC, id
			LIMIT 1`, gameID, name, name, name).Scan(&id, &skill)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && (skill <= 0 || (f.skillID > 0 && skill != f.skillID))) {
			return f, name, nil
		}
		if err != nil {
			return f, "", err
		}
		f.skillID = skill
		f.symbols = append(f.symbols, id)
	}
	return f, "", nil
}

type gobRef struct {
	objType int
	id      int64
}

// spellTargets reads CASP's targets as myr_CASt_sPell does: every argument
// after the casting time is a target, unless the first is a list, which then
// holds all the targets while the arguments after it are the focus item,
// ingredients, aura, below-0% aura, urgency and effect factor. A number found
// in spell_generic_targets is a generic target. Without targets the caster
// is the target.
func spellTargets(ctx context.Context, db DB, gameID int64, caster CharacterState, args []orders.Value) ([]gobRef, error) {
	if len(args) > 0 && args[0].IsList() {
		args = args[0].List()
	}
	var targets []gobRef
	for _, a := range args {
		if a.IsNull() {
			continue
		}
		if _, numeric := a.ParseNumber(); numeric {
			var generic int64
			err := db.QueryRowContext(ctx, `SELECT id FROM spell_generic_targets WHERE id = ? AND id > 0`, a.Int64()).Scan(&generic)
			if err == nil {
				resolved, err := genericSpellTargets(ctx, db, gameID, caster, generic)
				if err != nil {
					return nil, err
				}
				targets = append(targets, resolved...)
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
		}
		if objType, id := parseObjectArg(a, int(objects.Character)); id > 0 {
			targets = append(targets, gobRef{objType, id})
		}
	}
	if len(targets) == 0 {
		targets = []gobRef{{int(objects.Character), caster.ID}}
	}
	return targets, nil
}

// genericSpellTargets resolves the generic targets that need no combat or
// area of effect: the caster (1), the members of the caster's group (2) and
// the group itself (5). The others resolve to nothing.
func genericSpellTargets(ctx context.Context, db DB, gameID int64, caster CharacterState, generic int64) ([]gobRef, error) {
	switch generic {
	case 1:
		return []gobRef{{int(objects.Character), caster.ID}}, nil
	case 5:
		if caster.GroupID > 0 {
			return []gobRef{{int(objects.Group), caster.GroupID}}, nil
		}
	case 2:
		if caster.GroupID <= 0 {
			return nil, nil
		}
		rows, err := db.QueryContext(ctx, `SELECT id FROM characters WHERE game_id = ? AND group_id = ? ORDER BY id`, gameID, caster.GroupID)
		if err != nil {
			return nil, err
		}
		var members []gobRef
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close() // the scan error is the one to report
				return nil, err
			}
			members = append(members, gobRef{int(objects.Character), id})
		}
		return members, errors.Join(rows.Err(), rows.Close())
	}
	return nil, nil
}

// makeCastItemSpellAction implements myr_CAst_Item_Spell (CAIS).
// Runtime args: [0]=caster (char), [1]=item, [2]=target (optional).
func makeCastItemSpellAction(rng *random.RNG) orders.ActionFunc {
	return func(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
		idx := env.Order.FirstRuntimeParamIndex
		if len(args) <= idx+1 {
			return orders.ActionResult{Status: orders.StatusUserError, Message: "CAIS missing caster or item"}
		}
		db := env.Executor.DB
		gameID := env.Executor.GameID

		_, casterID := parseObjectArg(args[idx], int(objects.Character))
		_, itemID := parseObjectArg(args[idx+1], int(objects.Item))
		ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.Character), casterID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if casterID <= 0 || itemID <= 0 || ownerPos != env.PositionID {
			return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.Character), ExecutorID: casterID, Message: "invalid CAIS caster or item"}
		}
		caster, err := LoadCharacterState(ctx, db, gameID, casterID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if err != nil || caster.CurrentHealth <= 0 || caster.TimeLeft <= 0 {
			return orders.ActionResult{Status: orders.StatusUserError, UserErrorCode: orders.UserErrNotEnoughTime, ExecutorType: int(objects.Character), ExecutorID: casterID, Message: "caster unavailable"}
		}
		if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.Character, ID: casterID}, objects.Object{}, castSpellCheck, env.Executor); !ok {
			return res
		}
		held, err := GetItemQuantity(ctx, db, gameID, int(objects.Character), casterID, itemID)
		if err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if held <= 0 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: casterID, Message: "caster does not possess item"}
		}

		targetType := int(objects.Character)
		targetID := casterID
		if len(args) > idx+2 && !args[idx+2].IsNull() {
			t, id := parseObjectArg(args[idx+2], int(objects.Character))
			if id > 0 {
				targetType, targetID = t, id
			}
		}

		var energy float64
		err = db.QueryRowContext(ctx, `SELECT COALESCE(spell_energy, 1.0) FROM items WHERE game_id = ? AND id = ?`, gameID, itemID).Scan(&energy)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if energy <= 0 {
			energy = 1.0
		}
		if err := ReduceGOBTimeLeft(ctx, db, gameID, int(objects.Character), casterID, math.Min(caster.TimeLeft, 0.25)); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if rng.Rnd64() > 0.95 {
			return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.Character), ExecutorID: casterID}
		}

		var nextID int64
		if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM spell_in_effects WHERE game_id = ?`, gameID).Scan(&nextID); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO spell_in_effects (
				game_id, id, game_object_id, dl_game_object_id, item_used_id,
				spell_strength, effect_begin_day, effect_end_day, permanent
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0)
		`, gameID, nextID, targetType, targetID, itemID, energy, env.Executor.Day, env.Executor.Day+2); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}

		if err := insertCharacterEventReport(ctx, db, gameID, casterID, env.Executor.Day,
			fmt.Sprintf("%s invoked magical item #%d on target #%d.", caster.NameEN, itemID, targetID),
			fmt.Sprintf("%s aktivierte den magischen Gegenstand Nr. %d auf Ziel Nr. %d.", caster.NameDE, itemID, targetID),
		); err != nil {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
		return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.Character), ExecutorID: casterID}
	}
}
