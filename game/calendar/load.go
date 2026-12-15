package calendar

import (
	"context"
	"database/sql"
)

// Queryer is the minimal subset of *sql.DB / *db.DB needed to load months and
// scenario calendar settings without depending on the web framework.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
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

// LoadForGame builds a Calendar for the given game ID using the application
// database's months table and the game's scenario starting day and year.
func LoadForGame(ctx context.Context, q Queryer, gameID int64) (Calendar, error) {
	months, err := LoadMonths(ctx, q)
	if err != nil {
		return Calendar{}, err
	}
	var startDay, startYear int
	err = q.QueryRowContext(ctx, `SELECT s.starting_day, s.starting_year
		FROM games g
		JOIN scenarios s ON s.id = g.scenario_id
		WHERE g.id = ?`, gameID).Scan(&startDay, &startYear)
	if err != nil {
		return Calendar{}, err
	}
	return Calendar{
		Months:    months,
		StartDay:  startDay,
		StartYear: startYear,
	}, nil
}
