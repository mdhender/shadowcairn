package reports

import (
	"fmt"
	"strings"

	"app/game/text"
)

// DescribeMorale returns a bilingual description of a group's morale (1..6 scale).
func DescribeMorale(morale float64, lang text.Lang) string {
	return text.LevelsAsStandardText(morale, text.LevelsBadToGood, 1, 6, 5).Choose(lang)
}

// DescribeCharacter builds a concise bilingual natural-language summary of a
// character (mstd_description read/describe subset).
func DescribeCharacter(c CharacterReport, lang text.Lang) string {
	health := FormatPercent(c.Health, lang)
	fresh := FormatPercent(c.Freshness, lang)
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
		parts = append(parts, fmt.Sprintf("Gesundheit %s, Frische %s", health, fresh))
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
	parts = append(parts, fmt.Sprintf("Health %s, freshness %s", health, fresh))
	if len(c.Skills) > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", len(c.Skills), text.Pluralize(len(c.Skills), "skill", lang, "s", "e")))
	}
	if len(c.Items) > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", len(c.Items), text.Pluralize(len(c.Items), "item", lang, "s", "e")))
	}
	return strings.Join(parts, " — ")
}

// DescribeAttributes lists a character's attributes with two decimals, as the
// legacy character report shows them.
func DescribeAttributes(a Attributes, lang text.Lang) string {
	type attr struct {
		en, de string
		v      float64
	}
	attrs := []attr{
		{"Charisma", "Charisma", a.Charisma}, {"Intelligence", "Intelligenz", a.Intelligence},
		{"Supernaturalism", "Übernatürlichkeit", a.Supernaturalism}, {"Willpower", "Willenskraft", a.Willpower},
		{"Morality", "Moralität", a.Morality}, {"Consistency", "Beständigkeit", a.Consistency},
		{"Loyalty", "Loyalität", a.Loyalty}, {"Agility", "Geschicklichkeit", a.Agility},
		{"Beauty", "Schönheit", a.Beauty}, {"Constitution", "Konstitution", a.Constitution},
		{"Life", "Lebenskraft", a.Life}, {"Quickness", "Schnelligkeit", a.Quickness},
		{"Strength", "Stärke", a.Strength}, {"Perception", "Sinnesschärfe", a.Perception},
	}
	parts := make([]string, len(attrs))
	for i, at := range attrs {
		label := at.en
		if lang.IsGerman() {
			label = at.de
		}
		parts[i] = label + " " + text.FormatNumber(at.v, lang, 2, false)
	}
	return strings.Join(parts, ", ")
}

// DescribeStanding gives a character's divine grace, prestige, power and authority.
func DescribeStanding(c CharacterReport, lang text.Lang) string {
	grace := text.FormatNumber(c.DivineGrace, lang, 2, false)
	prestige := text.FormatNumber(c.Prestige, lang, -1, true)
	power := text.FormatNumber(c.Power, lang, -1, true)
	authority := text.FormatNumber(c.Authority, lang, -1, true)
	if lang.IsGerman() {
		return fmt.Sprintf("göttliche Gnade %s, Prestige %s, Macht %s, Autorität %s", grace, prestige, power, authority)
	}
	return fmt.Sprintf("Divine grace %s, prestige %s, power %s, authority %s", grace, prestige, power, authority)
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
			text.FormatNumber(ReportRound(g.Morale, AttributeExactness), lang, 2, false),
		)
	}
	return fmt.Sprintf("Leader: %s — %d %s — Morale: %s (%s)",
		g.LeadingCharacter,
		len(g.Members),
		text.Pluralize(len(g.Members), "member", lang, "s", "e"),
		morale,
		text.FormatNumber(ReportRound(g.Morale, AttributeExactness), lang, 2, false),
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
