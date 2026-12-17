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
	const outside = `UPDATE characters SET group_id = 0, soul_in_group_id = 0, body_map_id = 10, body_x_coord_id = 22, body_y_coord_id = 17 WHERE game_id = 10 AND id = 93012;`
	for _, tc := range []struct {
		name, setup, order string
		// refusal is the user error the check gives; empty means the order
		// must get past the check.
		refusal string
	}{
		{
			name:    "explorers refused with one member dead",
			setup:   `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id = 93013;`,
			order:   `EXDU(172,0,0,"g#93003","d#1",0.5)`,
			refusal: "one of the group's members is dead",
		},
		{
			name:  "leaving a habitation allowed with one member dead",
			setup: `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id = 93013;`,
			order: `EXIH(172,0,0,"g#93003")`,
		},
		{
			name:    "leaving a habitation refused with all members dead",
			setup:   `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id IN (93012, 93013, 93014);`,
			order:   `EXIH(172,0,0,"g#93003")`,
			refusal: "all of the group's members are dead",
		},
		{
			name:    "explorers refused when the group is empty",
			setup:   `UPDATE characters SET group_id = 0, soul_in_group_id = 0 WHERE game_id = 10 AND id IN (93012, 93013, 93014);`,
			order:   `EXDU(172,0,0,"g#93003","d#1",0.5)`,
			refusal: "acting group is empty",
		},
		{
			name:    "a traveling group cannot enter a building",
			setup:   `UPDATE groups SET currently_moving = 1, speed_selected = 1 WHERE game_id = 10 AND id = 93003;`,
			order:   `ENTB(172,0,0,"g#93003","b#6")`,
			refusal: "of the group's members is traveling",
		},
		// cd_FORAGE_MINIMUM_AGE is 10 years for a race that matures at 15.
		// Foraging needs the countryside, so the forager stands beside Hawk.
		{
			name:    "a forager under the minimum age is refused",
			setup:   outside + `UPDATE characters SET age = 9.5 WHERE game_id = 10 AND id = 93012;`,
			order:   `FOR(172,0,0,"c#93012",0.5)`,
			refusal: "acting is not old enough",
		},
		{
			name:  "a forager over the minimum age may forage",
			setup: outside + `UPDATE characters SET age = 10.5 WHERE game_id = 10 AND id = 93012;`,
			order: `FOR(172,0,0,"c#93012",0.5)`,
		},
		{
			name:    "no chat with a dead character",
			setup:   `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id = 93013;`,
			order:   `CHAT(172,0,0,"c#93012","c#93013",0.25)`,
			refusal: "the character is dead",
		},
		// Befriend passes gci_CHECK_DIFFERENT_GAME_POSITION and
		// gci_CHECK_DIFFERENT_GROUP.
		{
			name:    "no befriending the player's own character",
			order:   `BFR(172,0,0,"c#93012","c#93013",0.5)`,
			refusal: "acting and target are of the same player",
		},
		{
			name:    "no befriending a stranger in the actor's own group",
			setup:   `UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0 WHERE game_id = 10 AND id = 93014;`,
			order:   `BFR(172,0,0,"c#93012","c#93014",0.5)`,
			refusal: "acting and target are in the same group",
		},
		{
			name:  "befriending a stranger outside the group passes the check",
			setup: `UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0, current_health = 1, group_id = 0, soul_in_group_id = 0, habitation_id = 90002 WHERE game_id = 10 AND id = 93016;`,
			order: `BFR(172,0,0,"c#93012","c#93016",0.5)`,
		},
		// Check_GOB_OK on the location: Movement_Main and
		// Simulation_Preparation_For_Entering need an area, Exit_Habitation
		// a habitation. Group 93003 is in Perditia (90002) at (22/16).
		{
			name:    "a character traveling in a group cannot move alone",
			order:   `MOV(172,0,0,"c#93012","N")`,
			refusal: "being a member of the group",
		},
		{
			name:    "a group inside a town cannot move",
			order:   `MOV(172,0,0,"g#93003","N")`,
			refusal: "the order cannot be carried out in",
		},
		{
			name:    "a group inside a town cannot move to a place",
			order:   `MOVT(172,0,0,"g#93003","22/18")`,
			refusal: "the order cannot be carried out in",
		},
		{
			name:    "a group inside a town cannot enter it again",
			order:   `ENTH(172,0,0,"g#93003","h#90002")`,
			refusal: "the order cannot be carried out in",
		},
		{
			name:    "a group outside a town cannot leave one",
			setup:   `UPDATE groups SET habitation_id = 0, map_id = 10, x_coord_id = 22, y_coord_id = 16 WHERE game_id = 10 AND id = 93003;`,
			order:   `EXIH(172,0,0,"g#93003")`,
			refusal: "the order cannot be carried out in",
		},
		{
			name:  "a group outside a town may enter it",
			setup: `UPDATE groups SET habitation_id = 0, map_id = 10, x_coord_id = 22, y_coord_id = 16 WHERE game_id = 10 AND id = 93003;`,
			order: `ENTH(172,0,0,"g#93003","h#90002")`,
		},
		// Forage needs an area, Sell and Odd_Jobs a habitation, and
		// Enter_Building an area, habitation or estate. Odd_Jobs stops at a
		// group, so a character in one works no odd jobs.
		{
			name:    "a group cannot forage in a town",
			order:   `FOR(172,0,0,"g#93003",0.5)`,
			refusal: "the order cannot be carried out in",
		},
		{
			name:    "no selling outside a town",
			setup:   outside,
			order:   `SELL(172,0,0,"c#93012",1,"i#1",0)`,
			refusal: "the order cannot be carried out in",
		},
		{
			name:    "a character in a group cannot work odd jobs",
			order:   `ODDJ(172,0,0,"c#93012",0.5,0,0)`,
			refusal: "being a member of the group",
		},
		{
			name:    "a character in a group cannot enter a building alone",
			order:   `ENTB(172,0,0,"c#93012","b#6")`,
			refusal: "being a member of the group",
		},
		// Buy allows an area too, where legacy buys food from estates.
		{
			name:  "buying in the countryside passes the check",
			setup: outside,
			order: `BUY(172,0,0,"c#93012",1,"i#1",0)`,
		},
		// INTENT: legacy's Chart passed no location and refused every CHRT;
		// the charter's own place must be an area.
		{
			name:  "a charter in the countryside may chart",
			setup: outside,
			order: `CHRT(172,0,0,"c#93012",0.5)`,
		},
		{
			name:    "a group cannot chart from inside a town",
			order:   `CHRT(172,0,0,"g#93003",0.5)`,
			refusal: "the order cannot be carried out in",
		},
		// Check_Same_Physical_Location: Find_Main must find the target, and
		// both must then be in the same place. 93016 travels with an
		// expedition in a dungeon at (23/17); 93012 is in Perditia (22/16).
		{
			name:    "a stranger in another place is not found",
			setup:   `UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0, current_health = 1 WHERE game_id = 10 AND id = 93016;`,
			order:   `BFR(172,0,0,"c#93012","c#93016",0.5)`,
			refusal: "the target was not found",
		},
		{
			name:    "a stranger in a building is not found from the street outside",
			setup:   `UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0, current_health = 1, group_id = 0, soul_in_group_id = 0, building_id = 90028 WHERE game_id = 10 AND id = 93016;`,
			order:   `BFR(172,0,0,"c#93012","c#93016",0.5)`,
			refusal: "the target was not found",
		},
		// Check_Trivial_Cases: a soul in spirit space cannot be found from
		// the material world, even beside the searcher.
		{
			name:    "a companion's wandering soul is not found",
			setup:   `UPDATE characters SET separated_soul = 1, soul_materializing = 0 WHERE game_id = 10 AND id = 93013;`,
			order:   `CHAT(172,0,0,"c#93012","c#93013",0.25)`,
			refusal: "the target was not found",
		},
		// Find_Main refuses an imprisoned searcher, though Chat lets
		// prisoners talk.
		{
			name:    "an imprisoned character finds no one to chat with",
			setup:   `UPDATE characters SET imprisoned = 1 WHERE game_id = 10 AND id = 93012;`,
			order:   `CHAT(172,0,0,"c#93012","c#93013",0.25)`,
			refusal: "the target was not found",
		},
		{
			name:  "a companion in the same group is found",
			order: `CHAT(172,0,0,"c#93012","c#93013",0.25)`,
		},
		{
			name:    "an empty group cannot attack",
			setup:   `UPDATE characters SET group_id = 0, soul_in_group_id = 0 WHERE game_id = 10 AND id IN (93012, 93013, 93014);`,
			order:   `ATK(172,0,0,"g#93003","c#93013")`,
			refusal: "acting group is empty",
		},
		{
			name:    "no attacking a dead character",
			setup:   `UPDATE characters SET current_health = 0 WHERE game_id = 10 AND id = 93013;`,
			order:   `ATK(172,0,0,"c#93012","c#93013")`,
			refusal: "the character is dead",
		},
		// Plunder_Player_Order passes gci_CHECK_SAME_GAME_POSITION: the rules
		// table says PLND targets the player's own holdings.
		{
			name:    "no plundering another player's character",
			setup:   `UPDATE characters SET controlling_character_id = 0, ordering_game_position = 0 WHERE game_id = 10 AND id = 93014;`,
			order:   `PLND(172,0,0,"c#93012","c#93014",1)`,
			refusal: "acting and target are not of the same player",
		},
		// Combine_Soldier_Units passes gci_CHECK_SAME_OWNER.
		{
			name: "no combining soldier units of different owners",
			setup: `INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded, daily_pay, payments_made, time_left, owning_character_id)
				VALUES (10, 88501, 93003, 1, 30, 1, 1, 1, 1, 0, 1, 93012), (10, 88502, 93003, 1, 10, 1, 1, 1, 1, 0, 1, 93013);`,
			order:   `COSO(172,0,0,"u#88501","u#88502")`,
			refusal: "acting and target are not of the same owner",
		},
		{
			name: "soldier units of one owner combine",
			setup: `INSERT INTO soldier_units (game_id, id, group_id, soldier_type_id, amount, experience_level, freshness, unwounded, daily_pay, payments_made, time_left, owning_character_id)
				VALUES (10, 88501, 93003, 1, 30, 1, 1, 1, 1, 0, 1, 93012), (10, 88502, 93003, 1, 10, 1, 1, 1, 1, 0, 1, 93012);`,
			order: `COSO(172,0,0,"u#88501","u#88502")`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := runScheduledOrders(t, rested+tc.setup, tc.order).Results[99600]
			refused := res.Status == orders.StatusUserError
			if tc.refusal == "" && refused {
				t.Errorf("result = %+v, want the order past the check", res)
			}
			if tc.refusal != "" && (!refused || !strings.Contains(res.Message, tc.refusal)) {
				t.Errorf("result = %+v, want a user error with %q", res, tc.refusal)
			}
		})
	}
}
