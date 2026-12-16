package sim

import (
	"context"
	"fmt"
	"testing"

	"app/game/orders"
)

func TestSetParameterOrdersWriteTheColumnsTheirConstantsName(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()

	res, summary := runCompiledMove(t, db,
		`set_group_parameter(,"g#93003",$TACTIC,4,$ALLOW_CHARACTER_TRANSFER,false,$ALLOW_SOLDIER_TRANSFER,false,$GROUP_NAME,"Iron Band")`,
		`set_character_parameter(,"c#93012",$COMBAT_TACTIC,"flee",$APPLYING_STEALTH,1.5)`,
		`set_position_parameter($DEFAULT_RETRIES,5,$DEFAULT_ORDER_URGENCY,true)`,
		// The minimum may not exceed the maximum set in the same order, so only
		// the honour duel pair is written.
		`set_group_parameter(,"g#93003",$MINIMUM_SIZE,10,$MAXIMUM_SIZE,5,$ACCEPT_HONOR_DUEL,true)`,
	)
	wantStatus := []int{orders.StatusSuccessful, orders.StatusSuccessful, orders.StatusSuccessful, orders.StatusHalfSuccessful}
	for i, ord := range res.Orders {
		if got := summary.Results[int64(ord.ID)]; got.Status != wantStatus[i] {
			t.Errorf("%s result = %+v, want status %d", ord.Order, got, wantStatus[i])
		}
	}

	var tactic, minSize, maxSize int64
	var allowChars, allowSoldiers, honorDuel bool
	var name, nameGerman string
	if err := db.QueryRowContext(ctx, `
		SELECT tactic_id, allow_character_transfer, allow_soldier_transfer, group_name, group_name_german,
		       minimum_size, maximum_size, accept_honor_duel
		FROM groups WHERE game_id = 10 AND id = 93003`).Scan(&tactic, &allowChars, &allowSoldiers, &name, &nameGerman, &minSize, &maxSize, &honorDuel); err != nil {
		t.Fatal(err)
	}
	if tactic != 4 || allowChars || allowSoldiers || name != "Iron Band" || nameGerman != "Carian of Oakbridge und Freunde" {
		t.Errorf("group = tactic %d, allow characters %v, allow soldiers %v, names %q/%q; want 4, false, false, \"Iron Band\" and the German name unchanged",
			tactic, allowChars, allowSoldiers, name, nameGerman)
	}
	if minSize != 0 || maxSize != 1000000 || !honorDuel {
		t.Errorf("group sizes %d..%d, accept honour duel %v; want 0..1000000 unchanged and true", minSize, maxSize, honorDuel)
	}

	var combatTactic int64
	var stealth float64
	if err := db.QueryRowContext(ctx, `SELECT combat_tactic_id, applying_stealth FROM characters WHERE game_id = 10 AND id = 93012`).Scan(&combatTactic, &stealth); err != nil {
		t.Fatal(err)
	}
	if combatTactic != 8 || stealth != 1 {
		t.Errorf("character combat tactic %d, stealth %v; want 8 (flee) and 1", combatTactic, stealth)
	}

	var retries int64
	var urgent bool
	if err := db.QueryRowContext(ctx, `SELECT default_retries, default_order_urgency FROM positions WHERE game_id = 10 AND id = 5`).Scan(&retries, &urgent); err != nil {
		t.Fatal(err)
	}
	if retries != 5 || !urgent {
		t.Errorf("position default retries %d, urgency %v; want 5 and true", retries, urgent)
	}
}

func TestSetParameterColumnsExist(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	for table, params := range map[string]map[int64]setParam{
		"characters": characterParams, "groups": groupParams, "positions": positionParams, "accounts": accountParams,
	} {
		for constant, p := range params {
			if _, err := db.Exec(fmt.Sprintf(`SELECT %s FROM %s LIMIT 0`, p.column, table)); err != nil {
				t.Errorf("%s parameter %d: %v", table, constant, err)
			}
		}
	}
}
