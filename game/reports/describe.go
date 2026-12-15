package reports

import (
	"fmt"
	"strings"

	"app/game/text"
)

// DescribeHealth returns a qualitative bilingual description of a character's
// health fraction (0..1), matching mstd_description's qualitative bands.
func DescribeHealth(health float64, lang text.Lang) string {
	switch {
	case health <= 0:
		if lang.IsGerman() {
			return "bewusstlos oder tot"
		}
		return "unconscious or dead"
	case health < 0.25:
		if lang.IsGerman() {
			return "schwer verwundet"
		}
		return "severely wounded"
	case health < 0.5:
		if lang.IsGerman() {
			return "verwundet"
		}
		return "wounded"
	case health < 0.8:
		if lang.IsGerman() {
			return "leicht verletzt"
		}
		return "lightly wounded"
	case health < 1.0:
		if lang.IsGerman() {
			return "leicht angeschlagen"
		}
		return "slightly bruised"
	default:
		if lang.IsGerman() {
			return "gesund"
		}
		return "healthy"
	}
}

// DescribeFreshness returns a bilingual description of a character's freshness (0..1).
func DescribeFreshness(freshness float64, lang text.Lang) string {
	switch {
	case freshness < 0.25:
		if lang.IsGerman() {
			return "völlig erschöpft"
		}
		return "exhausted"
	case freshness < 0.5:
		if lang.IsGerman() {
			return "müde"
		}
		return "tired"
	case freshness < 0.8:
		if lang.IsGerman() {
			return "etwas müde"
		}
		return "somewhat tired"
	default:
		if lang.IsGerman() {
			return "ausgeruht"
		}
		return "well rested"
	}
}

// DescribeMorale returns a bilingual description of a group's morale (1..6 scale).
func DescribeMorale(morale float64, lang text.Lang) string {
	return text.LevelsAsStandardText(morale, text.LevelsBadToGood, 1, 6, 5).Choose(lang)
}

// DescribeCharacter builds a concise bilingual natural-language summary of a
// character (mstd_description read/describe subset).
func DescribeCharacter(c CharacterReport, lang text.Lang) string {
	health := DescribeHealth(c.Health, lang)
	fresh := DescribeFreshness(c.Freshness, lang)
	var parts []string

	if lang.IsGerman() {
		desc := c.NamePresented
		if c.CharacterClass != "" {
			desc += fmt.Sprintf(" (%s", c.CharacterClass)
			if c.Race != "" {
				desc += ", " + stripID(c.Race)
			}
			desc += ")"
		}
		parts = append(parts, desc)
		parts = append(parts, fmt.Sprintf("Zustand: %s, %s", health, fresh))
		if len(c.Skills) > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", len(c.Skills), text.Pluralize(len(c.Skills), "Fertigkeit", lang, "s", "en")))
		}
		if len(c.Items) > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", len(c.Items), text.Pluralize(len(c.Items), "Gegenstand", lang, "s", "e")))
		}
		return strings.Join(parts, " — ")
	}

	desc := c.NamePresented
	if c.CharacterClass != "" {
		desc += fmt.Sprintf(" (%s", c.CharacterClass)
		if c.Race != "" {
			desc += ", " + stripID(c.Race)
		}
		desc += ")"
	}
	parts = append(parts, desc)
	parts = append(parts, fmt.Sprintf("Condition: %s, %s", health, fresh))
	if len(c.Skills) > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", len(c.Skills), text.Pluralize(len(c.Skills), "skill", lang, "s", "e")))
	}
	if len(c.Items) > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", len(c.Items), text.Pluralize(len(c.Items), "item", lang, "s", "e")))
	}
	return strings.Join(parts, " — ")
}

// DescribeGroup builds a concise bilingual summary of a group.
func DescribeGroup(g GroupReport, lang text.Lang) string {
	morale := DescribeMorale(g.Morale, lang)
	if lang.IsGerman() {
		return fmt.Sprintf("Anführer: %s — %d %s — Moral: %s (%s)",
			g.LeadingCharacter,
			len(g.Members),
			text.Pluralize(len(g.Members), "Mitglied", lang, "s", "er"),
			morale,
			text.FormatNumber(ReportRound(g.Morale, 2), lang, 2, false),
		)
	}
	return fmt.Sprintf("Leader: %s — %d %s — Morale: %s (%s)",
		g.LeadingCharacter,
		len(g.Members),
		text.Pluralize(len(g.Members), "member", lang, "s", "e"),
		morale,
		text.FormatNumber(ReportRound(g.Morale, 2), lang, 2, false),
	)
}

// DescribeHabitation builds a concise bilingual summary of a habitation.
func DescribeHabitation(h HabitationReport, lang text.Lang) string {
	if lang.IsGerman() {
		return fmt.Sprintf("%s (%s) — %s Einwohner",
			h.Name, h.Location, text.FormatNumber(float64(h.Inhabitants), lang, 0, true))
	}
	return fmt.Sprintf("%s (%s) — %s inhabitants",
		h.Name, h.Location, text.FormatNumber(float64(h.Inhabitants), lang, 0, true))
}

// DescribeBuilding builds a concise bilingual summary of a building.
func DescribeBuilding(b BuildingReport, lang text.Lang) string {
	if b.BuildingType != "" {
		return fmt.Sprintf("%s (%s) — %s", b.Name, b.BuildingType, b.Location)
	}
	return fmt.Sprintf("%s — %s", b.Name, b.Location)
}

// DescribeEstate builds a concise bilingual summary of an estate.
func DescribeEstate(e EstateReport, lang text.Lang) string {
	return fmt.Sprintf("%s — %s", e.Name, e.Location)
}

func stripID(s string) string {
	if idx := strings.Index(s, " ("); idx > 0 {
		return s[:idx]
	}
	return s
}
