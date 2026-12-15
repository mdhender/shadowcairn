package main

import (
	"database/sql"
	"fmt"
	"strings"
)

// Before bakdump was fixed (https://github.com/mdhender/shadowcairn/issues/1), the database exports shifted some
// text values by two bytes, so they began with NUL bytes. damaged reports such
// a value; the generator never prints one, so a bad export cannot reach a page.
func damaged(s string) bool {
	return strings.ContainsRune(s, 0)
}

// sources holds the database the generator reads and records damaged values.
type sources struct {
	db          *sql.DB // the 2008 game database
	sum         *summary
	corrections Corrections
	tables      map[string]*table // loaded by load, by name
}

func (s *sources) lost(format string, args ...any) {
	s.sum.Lost = append(s.sum.Lost, fmt.Sprintf(format, args...))
}

// constantLink says that a constant is meant for one parameter of one order.
type constantLink struct {
	OrderCode, Constant, Param string
}

func (s *sources) constantLinks() ([]constantLink, error) {
	rows, err := s.db.Query(`SELECT fi_order, fi_order_constant, COALESCE(fi_order_additional_parameter, '')
		FROM trel_order_x_order_constant ORDER BY fi_order_constant, fi_order, fi_order_additional_parameter`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var links []constantLink
	for rows.Next() {
		var l constantLink
		if err := rows.Scan(&l.OrderCode, &l.Constant, &l.Param); err != nil {
			return nil, err
		}
		links = append(links, l)
	}
	return links, rows.Err()
}
