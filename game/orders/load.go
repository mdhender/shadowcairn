package orders

import (
	"context"
	"database/sql"
)

// Queryer is the minimal subset of *sql.DB / *db.DB needed to load the order
// catalog from the application database without depending on the web framework.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// LoadDefinitions reads orders, synonyms, constants, and game object types from
// the application database's migrated reference tables.
func LoadDefinitions(ctx context.Context, q Queryer) (Definitions, error) {
	var d Definitions
	err := queryRows(ctx, q, `SELECT id, COALESCE(order_code_german_id, ''), COALESCE(order_name, ''),
			COALESCE(order_name_german, ''), COALESCE(order_type_id, 0), COALESCE(basic_routine, ''),
			COALESCE(line_cost, 0), date_parameter, retry_parameter, repeat_parameter, executor_parameter
		FROM orders`, func(rows *sql.Rows) error {
		var o Order
		err := rows.Scan(&o.Code, &o.CodeDE, &o.Name, &o.NameDE, &o.Kind, &o.Routine, &o.LineCost,
			&o.HasDate, &o.HasRetries, &o.HasRepeats, &o.HasExecutor)
		d.Orders = append(d.Orders, o)
		return err
	})
	if err != nil {
		return d, err
	}
	err = queryRows(ctx, q, `SELECT id, order_id FROM order_synonyms`, func(rows *sql.Rows) error {
		var s Synonym
		err := rows.Scan(&s.Name, &s.Code)
		d.Synonyms = append(d.Synonyms, s)
		return err
	})
	if err != nil {
		return d, err
	}
	err = queryRows(ctx, q, `SELECT id, order_constant_german_id, order_constant_value FROM order_constants`, func(rows *sql.Rows) error {
		var k Constant
		err := rows.Scan(&k.Name, &k.NameDE, &k.Value)
		d.Constants = append(d.Constants, k)
		return err
	})
	if err != nil {
		return d, err
	}
	err = queryRows(ctx, q, `SELECT id, COALESCE(input_letters, ''), COALESCE(input_letters_german, '')
		FROM game_objects WHERE id > 0`, func(rows *sql.Rows) error {
		var t ObjectType
		err := rows.Scan(&t.ID, &t.Letters, &t.LettersDE)
		d.ObjectTypes = append(d.ObjectTypes, t)
		return err
	})
	return d, err
}

// LoadCatalog loads order definitions from the application database and indexes them.
func LoadCatalog(ctx context.Context, q Queryer) (*Catalog, error) {
	defs, err := LoadDefinitions(ctx, q)
	if err != nil {
		return nil, err
	}
	return NewCatalog(defs)
}

func queryRows(ctx context.Context, q Queryer, sqlStr string, scan func(*sql.Rows) error) error {
	rows, err := q.QueryContext(ctx, sqlStr)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}
