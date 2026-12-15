package calendar

import (
	"context"
	"database/sql"
)

// Queryer is the minimal subset of *sql.DB / *db.DB needed to load months,
// seasons, daytimes, and scenario calendar settings without depending on the
// web framework.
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

// LoadSeasons reads the calendar seasons from the application database's seasons table.
func LoadSeasons(ctx context.Context, q Queryer) ([]Season, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, season_name, season_name_german FROM seasons WHERE id > 0 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var seasons []Season
	for rows.Next() {
		var s Season
		if err := rows.Scan(&s.ID, &s.Name, &s.NameDE); err != nil {
			return nil, err
		}
		seasons = append(seasons, s)
	}
	return seasons, rows.Err()
}

// LoadDaytimes reads the daytime definitions from the application database's daytimes table.
func LoadDaytimes(ctx context.Context, q Queryer) ([]DaytimeInfo, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, daytime_name, daytime_name_german FROM daytimes WHERE id > 0 ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DaytimeInfo
	for rows.Next() {
		var d DaytimeInfo
		var id int
		if err := rows.Scan(&id, &d.Name, &d.NameDE); err != nil {
			return nil, err
		}
		d.ID = Daytime(id)
		out = append(out, d)
	}
	return out, rows.Err()
}

// CurrentGameDate returns games.current_module_date for gameID.
func CurrentGameDate(ctx context.Context, q Queryer, gameID int64) (int, error) {
	var day int
	err := q.QueryRowContext(ctx, `SELECT COALESCE(current_module_date, 0) FROM games WHERE id = ?`, gameID).Scan(&day)
	return day, err
}

// LoadForGame builds a Calendar for the given game ID using the application
// database's months, seasons, and the game's scenario settings and current date.
func LoadForGame(ctx context.Context, q Queryer, gameID int64) (Calendar, error) {
	months, err := LoadMonths(ctx, q)
	if err != nil {
		return Calendar{}, err
	}
	seasons, err := LoadSeasons(ctx, q)
	if err != nil {
		return Calendar{}, err
	}
	var startDay, startYear, currentDate int
	var yearName, yearNameDE string
	err = q.QueryRowContext(ctx, `SELECT s.starting_day, s.starting_year,
		COALESCE(s.year_name, ''), COALESCE(s.year_name_german, ''),
		COALESCE(g.current_module_date, 0)
		FROM games g
		JOIN scenarios s ON s.id = g.scenario_id
		WHERE g.id = ?`, gameID).Scan(&startDay, &startYear, &yearName, &yearNameDE, &currentDate)
	if err != nil {
		return Calendar{}, err
	}
	return Calendar{
		Months:      months,
		Seasons:     seasons,
		StartDay:    startDay,
		StartYear:   startYear,
		YearName:    yearName,
		YearNameDE:  yearNameDE,
		CurrentDate: currentDate,
	}, nil
}
