package sim

import (
	"strings"
	"testing"

	"app/game/orders"
)

// Group 93003 holds characters 93012-93014 in habitation 90002. Each action
// passes legacy's Ensure_Correct_Action_Parameters conditions: EXDU refuses a
// group with any dead member, while EXIH refuses one only when all are dead.
func TestActionsCheckExecutorStatus(t *testing.T) {
	const rested = `UPDATE characters SET time_left = 1, current_health = 1 WHERE game_id = 10 AND id IN (93012, 93013, 93014);`
	for _, tc := range []struct {
		name, setup, order string
		wantStatus         int
		wantMessage        string
	}{
		{
			name:        "explorers refused with one member dead",
			setup:       `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id = 93013;`,
			order:       `EXDU(172,0,0,"g#93003","d#1",0.5)`,
			wantStatus:  orders.StatusUserError,
			wantMessage: "one of the group's members is dead",
		},
		{
			name:       "leaving a habitation allowed with one member dead",
			setup:      `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id = 93013;`,
			order:      `EXIH(172,0,0,"g#93003")`,
			wantStatus: orders.StatusSuccessful,
		},
		{
			name:        "leaving a habitation refused with all members dead",
			setup:       `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id IN (93012, 93013, 93014);`,
			order:       `EXIH(172,0,0,"g#93003")`,
			wantStatus:  orders.StatusUserError,
			wantMessage: "all of the group's members are dead",
		},
		{
			name:        "explorers refused when the group is empty",
			setup:       `UPDATE characters SET group_id = 0, soul_in_group_id = 0 WHERE game_id = 10 AND id IN (93012, 93013, 93014);`,
			order:       `EXDU(172,0,0,"g#93003","d#1",0.5)`,
			wantStatus:  orders.StatusUserError,
			wantMessage: "acting group is empty",
		},
		{
			name:        "a character traveling with its group cannot enter a building",
			setup:       `UPDATE groups SET currently_moving = 1, speed_selected = 1 WHERE game_id = 10 AND id = 93003;`,
			order:       `ENTB(172,0,0,"c#93012","b#6")`,
			wantStatus:  orders.StatusUserError,
			wantMessage: "the character is traveling",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := runScheduledOrders(t, rested+tc.setup, tc.order).Results[99600]
			if res.Status != tc.wantStatus || !strings.Contains(res.Message, tc.wantMessage) {
				t.Errorf("result = %+v, want status %d with %q", res, tc.wantStatus, tc.wantMessage)
			}
		})
	}
}
