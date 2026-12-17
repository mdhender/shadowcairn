package sim

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"app/game/objects"
	"app/game/orders"
	"app/game/random"
)

// SoldierUnitInfo holds core soldier unit and soldier type stats (mstd_soldier).
type SoldierUnitInfo struct {
	ID              int64
	GroupID         int64
	SoldierTypeID   int64
	TypeNameEN      string
	TypeNameDE      string
	Amount          int64
	ExperienceLevel float64
	Freshness       float64
	Unwounded       float64
	Quality         float64
	Ferocity        float64
	Discipline      float64
	Endurance       float64
	DailyPay        float64
	TimeLeft        float64
}

// BattleOutcome summarizes a military battle between two armies (msim_military_battle).
type BattleOutcome struct {
	AttackerWon        bool
	Rounds             int
	AttackerCasualties int64
	DefenderCasualties int64
}

// LoadSoldierUnit fetches a soldier unit joined with its soldier_type attributes.
func LoadSoldierUnit(ctx context.Context, db DB, gameID, unitID int64) (SoldierUnitInfo, error) {
	var u SoldierUnitInfo
	err := db.QueryRowContext(ctx, `
		SELECT su.id, COALESCE(su.group_id, 0), COALESCE(su.soldier_type_id, 0),
		       COALESCE(st.soldier_type_name, ''), COALESCE(st.soldier_type_name_german, st.soldier_type_name, ''),
		       COALESCE(su.amount, 0), COALESCE(su.experience_level, 1),
		       COALESCE(su.freshness, 1), COALESCE(su.unwounded, 1),
		       COALESCE(st.quality, 1), COALESCE(st.ferocity, 3),
		       COALESCE(st.discipline, 3), COALESCE(st.endurance, 3),
		       COALESCE(su.daily_pay, 0), COALESCE(su.time_left, 0)
		FROM soldier_units su
		LEFT JOIN soldier_types st ON st.game_id = su.game_id AND st.id = su.soldier_type_id
		WHERE su.game_id = ? AND su.id = ?
	`, gameID, unitID).Scan(
		&u.ID, &u.GroupID, &u.SoldierTypeID, &u.TypeNameEN, &u.TypeNameDE,
		&u.Amount, &u.ExperienceLevel, &u.Freshness, &u.Unwounded,
		&u.Quality, &u.Ferocity, &u.Discipline, &u.Endurance, &u.DailyPay, &u.TimeLeft,
	)
	return u, err
}

// UnitCombatPower computes a soldier unit's effective combat strength.
func UnitCombatPower(u SoldierUnitInfo) float64 {
	if u.Amount <= 0 || u.Unwounded <= 0 {
		return 0
	}
	qual := math.Max(0.5, u.Quality)
	exp := 1.0 + math.Max(0, u.ExperienceLevel)*0.15
	return float64(u.Amount) * qual * exp * math.Sqrt(math.Max(0.05, u.Freshness)) * u.Unwounded
}

// ResolveMilitaryBattle resolves a pitched battle between two groups' soldier units
// and persists casualties, freshness loss, and experience gain (msim_military_battle).
func ResolveMilitaryBattle(ctx context.Context, db DB, gameID, attackerGroupID, defenderGroupID int64, rng *random.RNG) (BattleOutcome, error) {
	if rng == nil {
		rng = random.New()
	}
	attUnits, err := loadGroupSoldierUnits(ctx, db, gameID, attackerGroupID)
	if err != nil {
		return BattleOutcome{}, err
	}
	defUnits, err := loadGroupSoldierUnits(ctx, db, gameID, defenderGroupID)
	if err != nil {
		return BattleOutcome{}, err
	}

	var out BattleOutcome
	for round := 1; round <= 6; round++ {
		attPow := totalArmyPower(attUnits)
		defPow := totalArmyPower(defUnits)
		if attPow <= 0 || defPow <= 0 {
			break
		}
		out.Rounds = round

		ratio := attPow / (attPow + defPow)
		// Defender casualties proportional to attacker share; attacker casualties proportional to defender share.
		defCas := applyArmyCasualties(defUnits, 0.12+0.25*ratio*random.RandomVariation(0.2, rng.Rnd64()))
		attCas := applyArmyCasualties(attUnits, 0.12+0.25*(1-ratio)*random.RandomVariation(0.2, rng.Rnd64()))
		out.DefenderCasualties += defCas
		out.AttackerCasualties += attCas
	}

	out.AttackerWon = totalArmyPower(attUnits) >= totalArmyPower(defUnits)

	for _, u := range append(attUnits, defUnits...) {
		if _, err := db.ExecContext(ctx, `
			UPDATE soldier_units
			SET amount = ?, freshness = ?, unwounded = ?,
			    experience_points = COALESCE(experience_points, 0) + ?
			WHERE game_id = ? AND id = ?
		`, u.Amount, u.Freshness, u.Unwounded, float64(out.Rounds)*2.0, gameID, u.ID); err != nil {
			return BattleOutcome{}, err
		}
	}
	return out, nil
}

func loadGroupSoldierUnits(ctx context.Context, db DB, gameID, groupID int64) ([]SoldierUnitInfo, error) {
	ids, err := queryIDs(ctx, db, `
		SELECT id FROM soldier_units
		WHERE game_id = ? AND group_id = ? AND COALESCE(amount, 0) > 0
		ORDER BY id
	`, gameID, groupID)
	if err != nil {
		return nil, err
	}

	out := make([]SoldierUnitInfo, 0, len(ids))
	for _, id := range ids {
		u, err := LoadSoldierUnit(ctx, db, gameID, id)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

func totalArmyPower(units []SoldierUnitInfo) float64 {
	sum := 0.0
	for _, u := range units {
		sum += UnitCombatPower(u)
	}
	return sum
}

func applyArmyCasualties(units []SoldierUnitInfo, lossRate float64) int64 {
	var totalLost int64
	for i := range units {
		if units[i].Amount <= 0 {
			continue
		}
		lost := int64(math.Round(float64(units[i].Amount) * random.Clamp(lossRate, 0, 0.8)))
		if lost > units[i].Amount {
			lost = units[i].Amount
		}
		units[i].Amount -= lost
		units[i].Freshness = random.Clamp(units[i].Freshness-0.1, 0, 1)
		units[i].Unwounded = random.Clamp(units[i].Unwounded-lossRate*0.3, 0.1, 1)
		totalLost += lost
	}
	return totalLost
}

// ActionTransferSoldierUnit implements myr_TRansfer_SOldier_unit (TRSO).
// Runtime args: [0]=soldier_unit, [1]=target_group.
func ActionTransferSoldierUnit(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "TRSO missing soldier unit or target group"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, unitID := parseObjectArg(args[idx], int(objects.SoldierUnit))
	_, targetGroupID := parseObjectArg(args[idx+1], int(objects.Group))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.SoldierUnit), unitID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if unitID <= 0 || targetGroupID <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.SoldierUnit), ExecutorID: unitID, Message: "invalid TRSO unit or group"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.SoldierUnit, ID: unitID}, objects.Object{Type: objects.Group, ID: targetGroupID}, transferSoldierCheck, env.Executor); !ok {
		return res
	}
	grp, err := LoadGroup(ctx, db, gameID, targetGroupID)
	if errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, Message: "target group not found"}
	}
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if grp.PositionID != env.PositionID && !grp.AllowSoldierTransfer {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, Message: "target group does not allow soldier transfers"}
	}
	if _, err := db.ExecContext(ctx, `UPDATE soldier_units SET group_id = ? WHERE game_id = ? AND id = ?`, targetGroupID, gameID, unitID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.SoldierUnit), ExecutorID: unitID}
}

// ActionSplitSoldierUnit implements myr_SPlit_SOldier_unit (SPSO).
// Runtime args: [0]=soldier_unit, [1]=split_amount.
func ActionSplitSoldierUnit(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "SPSO missing unit or split amount"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, unitID := parseObjectArg(args[idx], int(objects.SoldierUnit))
	splitAmt := args[idx+1].Int64()
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.SoldierUnit), unitID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if unitID <= 0 || splitAmt <= 0 || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.SoldierUnit), ExecutorID: unitID, Message: "invalid SPSO arguments"}
	}
	u, err := LoadSoldierUnit(ctx, db, gameID, unitID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if err != nil || splitAmt >= u.Amount {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.SoldierUnit), ExecutorID: unitID, Message: "split amount must be less than unit size"}
	}

	var nextID int64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(MAX(id), 0) + 1 FROM soldier_units WHERE game_id = ?`, gameID).Scan(&nextID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `UPDATE soldier_units SET amount = amount - ? WHERE game_id = ? AND id = ?`, splitAmt, gameID, unitID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `
		INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded, daily_pay, payments_made, time_left)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?)
	`, gameID, nextID, u.GroupID, u.SoldierTypeID, splitAmt, u.ExperienceLevel, u.Freshness, u.Unwounded, u.DailyPay, u.TimeLeft); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.SoldierUnit), ExecutorID: unitID}
}

// ActionCombineSoldierUnits implements myr_COmbine_SOldier_units (COSO).
// Runtime args: [0]=target_unit, [1]=source_unit.
func ActionCombineSoldierUnits(ctx context.Context, env *orders.ExecEnv, args []orders.Value) orders.ActionResult {
	idx := env.Order.FirstRuntimeParamIndex
	if len(args) <= idx+1 {
		return orders.ActionResult{Status: orders.StatusUserError, Message: "COSO missing units"}
	}
	db := env.Executor.DB
	gameID := env.Executor.GameID

	_, dstID := parseObjectArg(args[idx], int(objects.SoldierUnit))
	_, srcID := parseObjectArg(args[idx+1], int(objects.SoldierUnit))
	ownerPos, err := gobPositionID(ctx, db, gameID, int(objects.SoldierUnit), dstID)
	if err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if dstID <= 0 || srcID <= 0 || dstID == srcID || ownerPos != env.PositionID {
		return orders.ActionResult{Status: orders.StatusUserError, ExecutorType: int(objects.SoldierUnit), ExecutorID: dstID, Message: "invalid COSO units"}
	}
	if res, ok := checkActionParameters(ctx, db, gameID, objects.Object{Type: objects.SoldierUnit, ID: dstID}, objects.Object{Type: objects.SoldierUnit, ID: srcID}, combineSoldierUnitsCheck, env.Executor); !ok {
		return res
	}
	dst, err1 := LoadSoldierUnit(ctx, db, gameID, dstID)
	src, err2 := LoadSoldierUnit(ctx, db, gameID, srcID)
	for _, err := range []error{err1, err2} {
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
		}
	}
	if err1 != nil || err2 != nil || dst.SoldierTypeID != src.SoldierTypeID || dst.GroupID != src.GroupID {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.SoldierUnit), ExecutorID: dstID, Message: "units must be same type and group"}
	}
	total := dst.Amount + src.Amount
	if total <= 0 {
		return orders.ActionResult{Status: orders.StatusUnsuccessful, ExecutorType: int(objects.SoldierUnit), ExecutorID: dstID}
	}
	avgFresh := (dst.Freshness*float64(dst.Amount) + src.Freshness*float64(src.Amount)) / float64(total)
	avgUnw := (dst.Unwounded*float64(dst.Amount) + src.Unwounded*float64(src.Amount)) / float64(total)
	avgExp := (dst.ExperienceLevel*float64(dst.Amount) + src.ExperienceLevel*float64(src.Amount)) / float64(total)

	if _, err := db.ExecContext(ctx, `
		UPDATE soldier_units SET amount = ?, freshness = ?, unwounded = ?, experience_level = ?
		WHERE game_id = ? AND id = ?
	`, total, avgFresh, avgUnw, avgExp, gameID, dstID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM soldier_units WHERE game_id = ? AND id = ?`, gameID, srcID); err != nil {
		return orders.ActionResult{Status: orders.StatusSystemError, Message: err.Error()}
	}
	return orders.ActionResult{Status: orders.StatusSuccessful, ExecutorType: int(objects.SoldierUnit), ExecutorID: dstID}
}

var _ = fmt.Sprintf
