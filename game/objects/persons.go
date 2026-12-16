package objects

import (
	"context"
	"fmt"
)

// Persons implements mstd_game_object_list.Cvt_GObject_to_Person_List with
// its defaults: a character or soldier unit is itself, and a group is every
// character and soldier unit in it or in one of its direct subgroups,
// whether dead, enslaved, imprisoned or hospitalized. Other types have no
// persons.
func Persons(ctx context.Context, q Queryer, gameID int64, obj Object) (List, error) {
	switch obj.Type {
	case Character, SoldierUnit:
		return List{obj}, nil
	case Group:
	default:
		return nil, nil
	}
	rows, err := q.QueryContext(ctx, `
		SELECT ?, c.id FROM characters c
		JOIN groups g ON g.game_id = c.game_id AND g.id = c.group_id
		WHERE c.game_id = ? AND (g.id = ? OR g.parent_group_id = ?)
		UNION ALL
		SELECT ?, su.id FROM soldier_units su
		JOIN groups g ON g.game_id = su.game_id AND g.id = su.group_id
		WHERE su.game_id = ? AND (g.id = ? OR g.parent_group_id = ?)
		ORDER BY 1, 2`,
		Character, gameID, obj.ID, obj.ID, SoldierUnit, gameID, obj.ID, obj.ID)
	if err != nil {
		return nil, fmt.Errorf("persons of group %d: %w", obj.ID, err)
	}
	defer rows.Close()
	var out List
	for rows.Next() {
		var p Object
		if err := rows.Scan(&p.Type, &p.ID); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
