// Command movec compiles a player's move file against the order language in a
// SQLite export of the legacy game database, and prints the compilation report
// and the orders it would schedule.
//
//	go run ./legacy/movec [-today N] [-german] DB.sqlite MOVE.txt
//
// The export comes from bakdump (see docs/bakdump.md). The scenario tables
// that fixed the calendar's start were in another database; the defaults match
// game 10, whose day 1 was 1 Frost moon 501.
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"unicode/utf8"

	_ "modernc.org/sqlite"

	"app/game/calendar"
	"app/game/orders"
	"app/legacy/mssql2000"
)

func main() {
	today := flag.Int("today", 1, "current game day number")
	german := flag.Bool("german", false, "compile for a German-speaking position")
	retries := flag.Int("retries", 0, "the position's default retries")
	errorSize := flag.Float64("syntax-error-size", 0.1, "orders billed per syntax error")
	startDay := flag.Int("start-day", 1, "day of the year that day number 1 falls on")
	startYear := flag.Int("start-year", 501, "year that day number 1 falls in")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: movec [flags] DB.sqlite MOVE.txt")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	pos := orders.Position{German: *german, Today: *today, Retries: *retries, SyntaxErrorSize: *errorSize}
	if err := run(flag.Arg(0), flag.Arg(1), pos, *startDay, *startYear); err != nil {
		fmt.Fprintln(os.Stderr, "movec:", err)
		os.Exit(1)
	}
}

func run(dbPath, movePath string, pos orders.Position, startDay, startYear int) error {
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	defs, err := loadDefinitions(db)
	if err != nil {
		return err
	}
	cat, err := orders.NewCatalog(defs)
	if err != nil {
		return err
	}
	cal, err := loadCalendar(db)
	if err != nil {
		return err
	}
	cal.StartDay, cal.StartYear = startDay, startYear

	raw, err := os.ReadFile(movePath)
	if err != nil {
		return err
	}
	text := string(raw)
	if !utf8.Valid(raw) {
		text = mssql2000.DecodeCP1252(raw)
	}
	m, err := cat.ReadMove(text)
	if err != nil {
		return err
	}
	fmt.Printf("header: %+v\n\n", m.Header)
	r := (&orders.Compiler{Catalog: cat, Calendar: cal}).Compile(m, pos)
	fmt.Print(r.ReportText(pos.German))
	fmt.Println()
	for _, o := range r.Orders {
		fmt.Printf("#%d line %d day %d retries %d repeats %d urgent %v cost %g first-runtime %d\n", o.ID, o.Line, o.Day, o.Retries, o.Repeats, o.Urgent, o.Cost, o.FirstRuntimeParam)
		if o.Condition != "" {
			fmt.Printf("    if %s\n", o.Condition)
		}
		fmt.Printf("    %s\n", o.Order)
	}
	return nil
}

func loadDefinitions(db *sql.DB) (orders.Definitions, error) {
	var d orders.Definitions
	err := query(db, `SELECT id_order_code, COALESCE(id_order_code_german, ''), COALESCE(ds_order_name, ''),
			COALESCE(ds_order_name_german, ''), fi_order_type, COALESCE(ds_basic_routine, ''), COALESCE(dd_line_cost, 0),
			db_date_parameter, db_retry_parameter, db_repeat_parameter, db_executor_parameter
		FROM tfix_order`, func(rows *sql.Rows) error {
		var o orders.Order
		err := rows.Scan(&o.Code, &o.CodeDE, &o.Name, &o.NameDE, &o.Kind, &o.Routine, &o.LineCost,
			&o.HasDate, &o.HasRetries, &o.HasRepeats, &o.HasExecutor)
		d.Orders = append(d.Orders, o)
		return err
	})
	if err != nil {
		return d, err
	}
	err = query(db, `SELECT id_order_synonym, fi_order FROM tfix_order_synonym`, func(rows *sql.Rows) error {
		var s orders.Synonym
		err := rows.Scan(&s.Name, &s.Code)
		d.Synonyms = append(d.Synonyms, s)
		return err
	})
	if err != nil {
		return d, err
	}
	err = query(db, `SELECT id_order_constant, id_order_constant_german, ds_order_constant_value FROM tfix_order_constant`, func(rows *sql.Rows) error {
		var k orders.Constant
		err := rows.Scan(&k.Name, &k.NameDE, &k.Value)
		d.Constants = append(d.Constants, k)
		return err
	})
	if err != nil {
		return d, err
	}
	err = query(db, `SELECT id_game_object, COALESCE(ds_input_letters, ''), COALESCE(ds_input_letters_german, '')
		FROM tfix_game_object WHERE id_game_object > 0`, func(rows *sql.Rows) error {
		var t orders.ObjectType
		err := rows.Scan(&t.ID, &t.Letters, &t.LettersDE)
		d.ObjectTypes = append(d.ObjectTypes, t)
		return err
	})
	return d, err
}

func loadCalendar(db *sql.DB) (calendar.Calendar, error) {
	var c calendar.Calendar
	err := query(db, `SELECT ds_month_name, ds_month_name_german, di_number_of_days FROM tfix_month WHERE id_month > 0 ORDER BY id_month`, func(rows *sql.Rows) error {
		var m calendar.Month
		err := rows.Scan(&m.Name, &m.NameDE, &m.Days)
		c.Months = append(c.Months, m)
		return err
	})
	return c, err
}

func query(db *sql.DB, q string, scan func(*sql.Rows) error) error {
	rows, err := db.Query(q)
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
