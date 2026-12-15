// Package calendar converts between game-world dates, such as "2-Frost moon-501",
// and the running day numbers the game engine stores.
//
// Ported from the legacy module mstd_date.
package calendar

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"app/game/text"
)

// DefaultSeasonCount matches mstd_global_constants.gci_NUMBER_OF_SEASONS.
const DefaultSeasonCount = 12

// Month is one month of the game-world year.
type Month struct {
	Name   string // English name, e.g. "Frost moon"
	NameDE string // German name, e.g. "Frostmond"
	Days   int
}

// Season is one of the 12 game-world seasons (tfix_season).
type Season struct {
	ID     int
	Name   string // e.g. "early spring"
	NameDE string // e.g. "Frühlingsanfang"
}

// Daytime identifies day vs. night (tfix_daytime / gci_DAYTIME_*).
type Daytime int

const (
	DaytimeNone  Daytime = 0 // no daytime
	DaytimeDay   Daytime = 1 // gci_DAYTIME_DAY
	DaytimeNight Daytime = 2 // gci_DAYTIME_NIGHT
)

// DaytimeInfo holds the localized names for a Daytime value.
type DaytimeInfo struct {
	ID     Daytime
	Name   string
	NameDE string
}

// Calendar is a scenario's calendar: its months, where day number 1 falls,
// year era labels, seasons, and the game's current module date.
type Calendar struct {
	Months      []Month
	Seasons     []Season
	StartDay    int    // day of the year (1-based) that day number 1 falls on
	StartYear   int    // year that day number 1 falls in
	YearName    string // e.g. "A.R."
	YearNameDE  string // e.g. "n.E."
	CurrentDate int    // games.current_module_date (optional)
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
	year, month, day := c.Split(n)
	name := c.Months[month-1].Name
	if german {
		name = c.Months[month-1].NameDE
	}
	return fmt.Sprintf("%02d-%s-%d", day, name, year)
}

// FormatFancy implements mstd_date.Datenumber_to_Fancystring:
//   - English: "16th of Ice moon 501 A.R."
//   - German:  "16. Eismond 501 n.E."
func (c Calendar) FormatFancy(n int, lang text.Lang, includeYear bool) string {
	year, month, day := c.Split(n)
	m := c.Months[month-1]

	var b strings.Builder
	b.WriteString(strconv.Itoa(day))
	b.WriteString(text.OrdinalityAppend(day, lang))
	b.WriteByte(' ')
	if !lang.IsGerman() {
		b.WriteString("of ")
		b.WriteString(m.Name)
	} else {
		b.WriteString(m.NameDE)
	}
	if includeYear {
		b.WriteByte(' ')
		b.WriteString(strconv.Itoa(year))
		era := c.YearName
		if lang.IsGerman() {
			era = c.YearNameDE
		}
		if era != "" {
			b.WriteByte(' ')
			b.WriteString(era)
		}
	}
	return b.String()
}

// FormatFancyTextList implements mstd_date.Datenumber_to_Fancystring_TXT.
func (c Calendar) FormatFancyTextList(n int, includeYear bool) text.TextList {
	return text.TextList{
		EN: c.FormatFancy(n, text.English, includeYear),
		DE: c.FormatFancy(n, text.German, includeYear),
	}
}

// DateText implements mstd_date.Date_Text. If n < 0, c.CurrentDate is used.
func (c Calendar) DateText(n int) text.TextList {
	if n < 0 {
		n = c.CurrentDate
	}
	return c.FormatFancyTextList(n, true)
}

// Split returns the year, month (1-based) and day of month of day number n.
func (c Calendar) Split(n int) (year, month, day int) {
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

// DayOfMonth implements mstd_date.Get_Day_of_Month for a running day number.
func (c Calendar) DayOfMonth(n int) int {
	_, _, day := c.Split(n)
	return day
}

// MonthOf implements mstd_date.Get_Month for a running day number.
func (c Calendar) MonthOf(n int) int {
	_, month, _ := c.Split(n)
	return month
}

// YearOf implements mstd_date.Get_Year for a running day number.
func (c Calendar) YearOf(n int) int {
	year, _, _ := c.Split(n)
	return year
}

// DayOfYear returns the 1-based day within the year for day number n.
func (c Calendar) DayOfYear(n int) int {
	perYear := c.daysPerYear()
	if perYear <= 0 {
		return 0
	}
	d := (n + c.StartDay - 1) % perYear
	if d <= 0 {
		d += perYear
	}
	return d
}

// DaysPerYear returns the total number of days in one calendar year.
func (c Calendar) DaysPerYear() int {
	return c.daysPerYear()
}

// SeasonOf implements mstd_date.Get_Season, returning a 1-based season ID
// (1..12). Returns 0 if n < 0 or the calendar has no days.
func (c Calendar) SeasonOf(n int) int {
	if n < 0 {
		return 0
	}
	perYear := c.daysPerYear()
	if perYear <= 0 {
		return 0
	}
	numSeasons := len(c.Seasons)
	if numSeasons <= 0 {
		numSeasons = DefaultSeasonCount
	}
	dayOfYear := c.DayOfYear(n)
	idx := int(math.Floor(float64(dayOfYear-1) / (float64(perYear) / float64(numSeasons))))
	return idx%numSeasons + 1
}

// SeasonInfo returns the Season metadata for a 1-based season ID.
func (c Calendar) SeasonInfo(id int) (Season, bool) {
	for _, s := range c.Seasons {
		if s.ID == id {
			return s, true
		}
	}
	return Season{}, false
}

// OppositeHemisphereSeason shifts a season ID by half a year for the southern
// hemisphere, matching msim_military_battle's seasonal hemisphere swap.
func (c Calendar) OppositeHemisphereSeason(seasonID int) int {
	numSeasons := len(c.Seasons)
	if numSeasons <= 0 {
		numSeasons = DefaultSeasonCount
	}
	return (seasonID+numSeasons/2-1)%numSeasons + 1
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
