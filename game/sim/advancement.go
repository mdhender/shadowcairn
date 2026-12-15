package sim

import (
	"context"
	"math"

	"app/game/objects"
)

// Advancement constants from mstd_advancement.
const (
	AdvancementNone                  = 0
	AdvancementIronWorking           = 1
	AdvancementRoadBridgeBuilding    = 2
	AdvancementCurrency              = 3
	AdvancementLongbows              = 4
	AdvancementSiegeWarfare          = 5
	AdvancementAdvancedSiegeWarfare  = 6
	AdvancementDwarvenSiegeWarfare   = 7
	AdvancementCannons               = 8
	AdvancementGuildMonopolies       = 9
)

// Standard item IDs in tkey_item.
const (
	ItemShilling = 1
	ItemFood     = 2
)

// HasAdvancement implements mstd_advancement.Has_Advancement.
func HasAdvancement(ctx context.Context, db DB, gameID int64, objType int, objID, advID int64) bool {
	if objID <= 0 || advID <= 0 {
		return false
	}
	switch objType {
	case int(objects.Character):
		var found int
		if err := db.QueryRowContext(ctx, `
			SELECT 1 FROM character_x_advancements
			WHERE game_id = ? AND character_id = ? AND advancement_id = ? AND COALESCE(momentarily_forgotten, 0) = 0
		`, gameID, objID, advID).Scan(&found); err == nil {
			return true
		}
		var originHab, originReg, peopleID int64
		if err := db.QueryRowContext(ctx, `
			SELECT COALESCE(origin_habitation_id, 0), COALESCE(origin_region_id, 0), COALESCE(people_id, 0)
			FROM characters WHERE game_id = ? AND id = ?
		`, gameID, objID).Scan(&originHab, &originReg, &peopleID); err != nil {
			return false
		}
		if originReg > 0 {
			return HasAdvancementByRegion(ctx, db, gameID, originReg, advID, peopleID)
		}
		if peopleID > 0 {
			return HasAdvancementByPeople(ctx, db, gameID, peopleID, advID)
		}
		return false

	case int(objects.Group):
		members, err := groupMemberIDs(ctx, db, gameID, objID)
		if err != nil {
			return false
		}
		for _, cid := range members {
			if HasAdvancement(ctx, db, gameID, int(objects.Character), cid, advID) {
				return true
			}
		}
		return false

	case int(objects.People):
		return HasAdvancementByPeople(ctx, db, gameID, objID, advID)

	case int(objects.Region):
		return HasAdvancementByRegion(ctx, db, gameID, objID, advID, 0)
	}
	return false
}

// HasAdvancementByPeople implements mstd_advancement.Has_Advancement_by_People.
func HasAdvancementByPeople(ctx context.Context, db DB, gameID, peopleID, advID int64) bool {
	if peopleID <= 0 || advID <= 0 {
		return false
	}
	var found int
	if err := db.QueryRowContext(ctx, `
		SELECT 1 FROM people_x_advancements
		WHERE game_id = ? AND people_id = ? AND advancement_id = ?
	`, gameID, peopleID, advID).Scan(&found); err == nil {
		return true
	}
	var civID int64
	if err := db.QueryRowContext(ctx, `
		SELECT COALESCE(civilization_id, 0) FROM peoples WHERE game_id = ? AND id = ?
	`, gameID, peopleID).Scan(&civID); err != nil || civID <= 0 {
		return false
	}
	if err := db.QueryRowContext(ctx, `
		SELECT 1 FROM advancement_x_civilizations
		WHERE game_id = ? AND advancement_id = ? AND civilization_id = ? AND COALESCE(necessary, 0) != 0
	`, gameID, advID, civID).Scan(&found); err == nil {
		return true
	}
	return false
}

// HasAdvancementByRegion implements mstd_advancement.Has_Advancement_by_Region.
func HasAdvancementByRegion(ctx context.Context, db DB, gameID, regionID, advID, peopleID int64) bool {
	if regionID <= 0 || advID <= 0 {
		return false
	}
	var found int
	if err := db.QueryRowContext(ctx, `
		SELECT 1 FROM region_x_advancements
		WHERE game_id = ? AND region_id = ? AND advancement_id = ?
	`, gameID, regionID, advID).Scan(&found); err == nil {
		return true
	}
	if peopleID > 0 {
		return HasAdvancementByPeople(ctx, db, gameID, peopleID, advID)
	}
	return false
}

// AddItemToCharacter adds amount (whole + fractional) of itemID to character_x_items.
func AddItemToCharacter(ctx context.Context, db DB, gameID, charID, itemID int64, qty float64) error {
	if qty <= 0 {
		return nil
	}
	var curAmt int64
	var curFrac float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(amount, 0), COALESCE(fraction, 0)
		FROM character_x_items
		WHERE game_id = ? AND character_id = ? AND item_id = ?
	`, gameID, charID, itemID).Scan(&curAmt, &curFrac)
	if err != nil {
		whole := int64(math.Floor(qty))
		frac := qty - float64(whole)
		_, err = db.ExecContext(ctx, `
			INSERT INTO character_x_items (game_id, character_id, item_id, amount, fraction, item_condition)
			VALUES (?, ?, ?, ?, ?, 1.0)
		`, gameID, charID, itemID, whole, frac)
		return err
	}
	total := float64(curAmt) + curFrac + qty
	whole := int64(math.Floor(total))
	frac := total - float64(whole)
	_, err = db.ExecContext(ctx, `
		UPDATE character_x_items
		SET amount = ?, fraction = ?
		WHERE game_id = ? AND character_id = ? AND item_id = ?
	`, whole, frac, gameID, charID, itemID)
	return err
}

// DeductMoneyFromCharacter attempts to deduct amount shillings from a character's
// money items; returns true if the character had sufficient funds.
func DeductMoneyFromCharacter(ctx context.Context, db DB, gameID, charID int64, amount float64) bool {
	if amount <= 0 {
		return true
	}
	var curAmt int64
	var curFrac float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(amount, 0), COALESCE(fraction, 0)
		FROM character_x_items
		WHERE game_id = ? AND character_id = ? AND item_id = ?
	`, gameID, charID, ItemShilling).Scan(&curAmt, &curFrac)
	if err != nil {
		return false
	}
	total := float64(curAmt) + curFrac
	if total < amount {
		return false
	}
	rem := total - amount
	whole := int64(math.Floor(rem))
	frac := rem - float64(whole)
	_, err = db.ExecContext(ctx, `
		UPDATE character_x_items SET amount = ?, fraction = ?
		WHERE game_id = ? AND character_id = ? AND item_id = ?
	`, whole, frac, gameID, charID, ItemShilling)
	return err == nil
}

// GainSkillExperience adds expPoints to character_x_skills and updates effective_skill_level.
func GainSkillExperience(ctx context.Context, db DB, gameID, charID int64, skillID int, expPoints float64) (float64, error) {
	if expPoints <= 0 || skillID <= 0 {
		return EffectiveSkillLevel(ctx, db, gameID, charID, skillID), nil
	}
	var difficulty float64
	if err := db.QueryRowContext(ctx, `SELECT COALESCE(difficulty, 1.0) FROM skills WHERE id = ?`, skillID).Scan(&difficulty); err != nil || difficulty <= 0 {
		difficulty = 1.0
	}

	var curExp, curLvl float64
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(experience_points, 0), COALESCE(effective_skill_level, 0)
		FROM character_x_skills
		WHERE game_id = ? AND character_id = ? AND skill_id = ?
	`, gameID, charID, skillID).Scan(&curExp, &curLvl)

	newExp := curExp + expPoints
	// Mysticora skill progression scales sublinearly with experience and skill difficulty.
	newLvl := math.Max(curLvl, math.Sqrt(newExp/(10.0*difficulty)))

	if err != nil {
		_, err = db.ExecContext(ctx, `
			INSERT INTO character_x_skills (game_id, character_id, skill_id, experience_points, effective_skill_level, momentarily_forgotten)
			VALUES (?, ?, ?, ?, ?, 0)
		`, gameID, charID, skillID, newExp, newLvl)
		return newLvl, err
	}
	_, err = db.ExecContext(ctx, `
		UPDATE character_x_skills
		SET experience_points = ?, effective_skill_level = ?
		WHERE game_id = ? AND character_id = ? AND skill_id = ?
	`, newExp, newLvl, gameID, charID, skillID)
	return newLvl, err
}
