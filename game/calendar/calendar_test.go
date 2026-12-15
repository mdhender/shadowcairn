package calendar

import (
	"errors"
	"testing"
)

// mysticora has the shape of the legacy calendar: twelve 30-day moons and a
// single Darkday, with day 1 on 1 Frost moon 501.
var mysticora = Calendar{
	Months: []Month{
		{Name: "Frost moon", NameDE: "Frostmond", Days: 30}, {Name: "Snow moon", NameDE: "Schneemond", Days: 30}, {Name: "Ice moon", NameDE: "Eismond", Days: 30},
		{Name: "Seed moon", NameDE: "Saatmond", Days: 30}, {Name: "Flower moon", NameDE: "Blütenmond", Days: 30}, {Name: "Tree moon", NameDE: "Baummond", Days: 30},
		{Name: "Unicorn moon", NameDE: "Einhornmond", Days: 30}, {Name: "Lion moon", NameDE: "Löwenmond", Days: 30}, {Name: "Dragon moon", NameDE: "Drachenmond", Days: 30},
		{Name: "Harvest moon", NameDE: "Erntemond", Days: 30}, {Name: "Redleaf moon", NameDE: "Rotblattmond", Days: 30}, {Name: "Storm moon", NameDE: "Sturmmond", Days: 30},
		{Name: "Darkday", NameDE: "Dunkeltag", Days: 1},
	},
	StartDay:  1,
	StartYear: 501,
}

func TestParse(t *testing.T) {
	for s, want := range map[string]int{
		"1-Frost moon-501": 1,
		"2-Frost-501":      2,
		"2-Ice-501":        62,
		"3.Eis.501":        63,
		"2:3:501":          62,
		"1-Darkday-501":    361,
		"1-Frost-502":      362,
		"1-Blü-01":         121,
		"30-storm-501":     360,
	} {
		got, err := mysticora.Parse(s)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %d, %v; want %d", s, got, err, want)
		}
	}
	for _, s := range []string{"", "2", "2-Frost", "31-Frost-501", "2-Mud-501", "x-Frost-501", "2-Frost-x"} {
		if _, err := mysticora.Parse(s); !errors.Is(err, ErrDate) {
			t.Errorf("Parse(%q) error = %v, want ErrDate", s, err)
		}
	}
}

func TestFormat(t *testing.T) {
	for n, want := range map[int]string{
		1:   "01-Frost moon-501",
		62:  "02-Ice moon-501",
		360: "30-Storm moon-501",
		361: "01-Darkday-501",
		362: "01-Frost moon-502",
		0:   "01-Darkday-500",
	} {
		if got := mysticora.Format(n, false); got != want {
			t.Errorf("Format(%d) = %q, want %q", n, got, want)
		}
	}
	if got := mysticora.Format(2, true); got != "02-Frostmond-501" {
		t.Errorf("Format(2, german) = %q", got)
	}
}

func TestStartDayOffset(t *testing.T) {
	c := mysticora
	c.StartDay = 31 // day 1 is 1 Snow moon
	n, err := c.Parse("1-Snow-501")
	if err != nil || n != 1 {
		t.Fatalf("Parse = %d, %v; want 1", n, err)
	}
	if got := c.Format(331, false); got != "01-Darkday-501" {
		t.Errorf("Format(331) = %q", got)
	}
}

func TestLooksLikeDate(t *testing.T) {
	for s, want := range map[string]bool{
		"2-Frost-501": true, " 3.4.501": true, "c#93011": false, "93011": false, "Frost-2": false, "": false,
	} {
		if got := LooksLikeDate(s); got != want {
			t.Errorf("LooksLikeDate(%q) = %v", s, got)
		}
	}
}
