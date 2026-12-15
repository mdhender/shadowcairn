package calendar

import (
	"context"
	"database/sql"
)

// Queryer is the minimal subset of *sql.DB / *db.DB needed to load months
// without depending on the web framework.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// LoadMonths reads the calendar months from the application database's months table.
func LoadMonths(ctx context.Context, q Queryer) ([]Month, error) {
	rows, err := q.QueryContext(ctx, `SELECT month_name, month_name_german, number_of_days FROM months WHERE id > 0 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var months []Month
	for rows.Next() {
		var m Month
		if err := rows.Scan(&m.Name, &m.NameDE, &m.Days); err != nil {
			return nil, err
		}
		months = append(months, m)
	}
	return months, rows.Err()
}
