// Package calendar converts between game-world dates, such as "2-Frost moon-501",
// and the running day numbers the game engine stores.
//
// Ported from the legacy module mstd_date.
package calendar

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Month is one month of the game-world year.
type Month struct {
	Name   string // English name, e.g. "Frost moon"
	NameDE string // German name, e.g. "Frostmond"
	Days   int
}

// Calendar is a scenario's calendar: its months, and where day number 1 falls.
type Calendar struct {
	Months    []Month
	StartDay  int // day of the year (1-based) that day number 1 falls on
	StartYear int // year that day number 1 falls in
}

// ErrDate reports a string that does not name a date in the calendar.
var ErrDate = errors.New("not a game date")

// Players may separate day, month and year with any of these.
const dividers = "-:/."

// monthPrefix is how much of a month name a player must give.
const monthPrefix = 3

// LooksLikeDate reports whether s is meant as a date rather than a name: it
// starts with a digit and contains a divider. The order compiler uses this to
// tell a date parameter from the first runtime parameter.
func LooksLikeDate(s string) bool {
	s = strings.TrimLeft(s, " ")
	return s != "" && s[0] >= '0' && s[0] <= '9' && strings.ContainsAny(s[1:], dividers)
}

// Parse converts a date written as day, month and year to a day number. The
// month may be a number or the first three letters of its name in either
// language; a two-digit year is taken to be in the starting year's century.
func (c Calendar) Parse(s string) (int, error) {
	first := dividerFrom(s, 0)
	if first < 0 {
		return 0, fmt.Errorf("%w: %q", ErrDate, s)
	}
	second := dividerFrom(s, first+1)
	if second < 0 {
		return 0, fmt.Errorf("%w: %q", ErrDate, s)
	}
	day, err := strconv.Atoi(strings.TrimSpace(s[:first]))
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrDate, s)
	}
	month := c.month(strings.TrimSpace(s[first+1 : second]))
	if month < 1 || month > len(c.Months) || day < 1 || day > c.Months[month-1].Days {
		return 0, fmt.Errorf("%w: %q", ErrDate, s)
	}
	year, err := strconv.Atoi(strings.TrimSpace(s[second+1:]))
	if err != nil {
		return 0, fmt.Errorf("%w: %q", ErrDate, s)
	}
	if year >= 0 && year < 100 {
		year += c.StartYear / 100 * 100
	}
	n := day - c.StartDay + 1 + (year-c.StartYear)*c.daysPerYear()
	for _, m := range c.Months[:month-1] {
		n += m.Days
	}
	return n, nil
}

// Format writes a day number as "02-Frost moon-501", or with the German month
// name when german is set.
func (c Calendar) Format(n int, german bool) string {
	year, month, day := c.split(n)
	name := c.Months[month-1].Name
	if german {
		name = c.Months[month-1].NameDE
	}
	return fmt.Sprintf("%02d-%s-%d", day, name, year)
}

// split returns the year, month (1-based) and day of month of day number n.
func (c Calendar) split(n int) (year, month, day int) {
	perYear := c.daysPerYear()
	x := n + c.StartDay - 2
	year = c.StartYear + floorDiv(x, perYear)
	day = x - floorDiv(x, perYear)*perYear + 1
	for i, m := range c.Months {
		if day <= m.Days {
			return year, i + 1, day
		}
		day -= m.Days
	}
	return year, len(c.Months), day
}

func (c Calendar) daysPerYear() int {
	n := 0
	for _, m := range c.Months {
		n += m.Days
	}
	return n
}

// month returns the 1-based number of the month s names, or 0.
func (c Calendar) month(s string) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	prefix := s
	if utf8.RuneCountInString(s) > monthPrefix {
		prefix = string([]rune(s)[:monthPrefix])
	}
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if prefix == "" {
		return 0
	}
	for i, m := range c.Months {
		if strings.HasPrefix(strings.ToLower(m.Name), prefix) || strings.HasPrefix(strings.ToLower(m.NameDE), prefix) {
			return i + 1
		}
	}
	return 0
}

// dividerFrom finds the next divider at or after from. Like the legacy code it
// prefers a "-" anywhere ahead over a nearer ":", "/" or ".".
func dividerFrom(s string, from int) int {
	for _, d := range []byte(dividers) {
		if i := strings.IndexByte(s[from:], d); i >= 0 {
			return from + i
		}
	}
	return -1
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}
