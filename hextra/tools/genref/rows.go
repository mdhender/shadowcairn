package main

import (
	"fmt"
	"strconv"
	"strings"
)

// row is one database row, keyed by column name. Values are int64, float64,
// string or nil, as the sqlite driver returns them.
type row map[string]any

// str returns a column as text. Asking for a column the row lacks is a bug in
// the generator, not in the data, so it panics.
func (r row) str(col string) string {
	v, ok := r[col]
	if !ok {
		panic("genref: no column " + col)
	}
	switch v := v.(type) {
	case string:
		return v
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func (r row) num(col string) float64 {
	v, ok := r[col]
	if !ok {
		panic("genref: no column " + col)
	}
	switch v := v.(type) {
	case int64:
		return float64(v)
	case float64:
		return v
	}
	return 0
}

func (r row) id(col string) int64 {
	v, ok := r[col]
	if !ok {
		panic("genref: no column " + col)
	}
	switch v := v.(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	}
	return 0
}

func (r row) flag(col string) bool { return r.num(col) != 0 }

// table is a reference table's rows, after corrections, in query order.
type table struct {
	name  string
	key   string // the id column
	rows  []row
	byID  map[int64]row
	notes []string // correction reasons, for the page's HTML comments
}

func (t *table) get(id int64) row { return t.byID[id] }

// name returns the named column of the row with this id, or "" if there is no such row.
func (t *table) nameOf(id int64, col string) string {
	if r := t.get(id); r != nil {
		return r.str(col)
	}
	return ""
}

// load reads a whole table, applies its corrections and leaves out damaged
// text. order is an ORDER BY clause.
func (src *sources) load(name, key, order string) (*table, error) {
	if t, ok := src.tables[name]; ok {
		return t, nil
	}
	rs, err := src.db.Query(`SELECT * FROM ` + name + ` ORDER BY ` + order)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	cols, err := rs.Columns()
	if err != nil {
		return nil, err
	}
	t := &table{name: name, key: key, byID: map[int64]row{}}
	for rs.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rs.Scan(ptrs...); err != nil {
			return nil, err
		}
		r := row{}
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				vals[i] = string(b)
			}
			r[c] = vals[i]
		}
		if _, ok := r[key]; !ok {
			return nil, fmt.Errorf("%s has no column %s", name, key)
		}
		t.rows = append(t.rows, r)
		t.byID[r.id(key)] = r
	}
	if err := rs.Err(); err != nil {
		return nil, err
	}
	if err := t.correct(src.corrections.Tables[name]); err != nil {
		return nil, err
	}
	for _, r := range t.rows {
		for _, c := range cols {
			if s, ok := r[c].(string); ok && damaged(s) {
				r[c] = ""
				src.lost("%s %d: %s damaged", name, r.id(key), c)
			}
		}
	}
	src.tables[name] = t
	return t, nil
}

// correct applies a table's row corrections, keyed by the row's id.
func (t *table) correct(fixes map[string]RowCorrection) error {
	for _, key := range sortedKeys(fixes) {
		fix := fixes[key]
		id, err := strconv.ParseInt(key, 10, 64)
		if err != nil {
			return fmt.Errorf("corrections: %s: row key %q is not an id", t.name, key)
		}
		r := t.byID[id]
		if r == nil {
			return fmt.Errorf("corrections: %s has no row %d", t.name, id)
		}
		for _, col := range sortedKeys(fix.Set) {
			v, err := convert(r, col, fix.Set[col])
			if err != nil {
				return fmt.Errorf("corrections: %s %d: %w", t.name, id, err)
			}
			r[col] = v
		}
		if fix.Reason != "" {
			t.notes = append(t.notes, fmt.Sprintf("%s %d: %s", t.name, id, fix.Reason))
		}
		for _, rp := range fix.Replace {
			s, ok := r[rp.Column].(string)
			if !ok {
				return fmt.Errorf("corrections: %s %d: %s is not a text column", t.name, id, rp.Column)
			}
			if n := strings.Count(s, rp.Find); n != 1 {
				return fmt.Errorf("corrections: %s %d: %q occurs %d times in %s, want 1", t.name, id, rp.Find, n, rp.Column)
			}
			r[rp.Column] = strings.Replace(s, rp.Find, rp.With, 1)
			t.notes = append(t.notes, fmt.Sprintf("%s %d: %s", t.name, id, rp.Reason))
		}
	}
	return nil
}

// convert parses a corrected value as the type the column already holds.
func convert(r row, col, value string) (any, error) {
	old, ok := r[col]
	if !ok {
		return nil, fmt.Errorf("no column %s", col)
	}
	switch old.(type) {
	case int64:
		return strconv.ParseInt(value, 10, 64)
	case float64:
		return strconv.ParseFloat(value, 64)
	}
	return value, nil
}

// writeNotes writes a page's correction reasons as HTML comments.
func writeNotes(b *strings.Builder, tables ...*table) {
	for _, t := range tables {
		for _, n := range t.notes {
			fmt.Fprintf(b, "<!-- correction: %s -->\n", strings.ReplaceAll(n, "--", "-"))
		}
	}
}
