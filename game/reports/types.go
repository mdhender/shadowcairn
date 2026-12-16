// Package reports generates structured and plain-text bilingual player turn
// reports for a Mysticora position, matching the legacy Access report tables
// (tbl_position, tbl_game_object_summary, tbl_character, tbl_group,
// tbl_building, tbl_habitation, tbl_estate, tbl_order_to_be_executed,
// tbl_report).
//
// Ported from morg_player_report_generate_all, morg_player_report_std,
// mstd_report, and the read/describe subset of mstd_description.
// Map/chart image rendering (Create_Area_Explored_Maps / Generate_Report_Map_Sections)
// is deferred to Phase 5.12.
package reports

import (
	"fmt"
	"strings"

	"app/game/objects"
	"app/game/text"
)

// PositionReport is the complete generated report for one position on a given day.
type PositionReport struct {
	GameID          int64              `json:"game_id"`
	PositionID      int64              `json:"position_id"`
	PositionName    string             `json:"position_name"`
	Lang            text.Lang          `json:"lang"`
	TurnNumber      int                `json:"turn_number"`
	ReportDate      int                `json:"report_date"`
	ReportDateFancy string             `json:"report_date_fancy"`
	MainCharacter   string             `json:"main_character"`
	Summary         []ObjectSummary    `json:"summary"`
	Characters      []CharacterReport  `json:"characters"`
	Groups          []GroupReport      `json:"groups"`
	Buildings       []BuildingReport   `json:"buildings"`
	Habitations     []HabitationReport `json:"habitations"`
	Estates         []EstateReport     `json:"estates"`
	Orders          []OrderReport      `json:"orders"`
	Events          []EventReport      `json:"events"`
}

// ObjectSummary mirrors tbl_game_object_summary.
type ObjectSummary struct {
	ObjectType     objects.Type `json:"object_type"`
	ObjectTypeName string       `json:"object_type_name"`
	ObjectID       int64        `json:"object_id"`
	Name           string       `json:"name"`
	Location       string       `json:"location"`
}

// CharacterReport mirrors tbl_character and its sub-tables.
type CharacterReport struct {
	ID                   int64              `json:"id"`
	NamePresented        string             `json:"name_presented"`
	FirstName            string             `json:"first_name"`
	FamilyName           string             `json:"family_name"`
	Appellation          string             `json:"appellation"`
	BodyLocation         string             `json:"body_location"`
	SoulLocation         string             `json:"soul_location"`
	CharacterClass       string             `json:"character_class"`
	ClassLevel           float64            `json:"class_level"`
	Race                 string             `json:"race"`
	People               string             `json:"people"`
	Faith                string             `json:"faith"`
	Sex                  string             `json:"sex"`
	SocialClass          string             `json:"social_class"`
	CelestialRank        string             `json:"celestial_rank"`
	TitleOfChoice        string             `json:"title_of_choice"`
	ControllingCharacter string             `json:"controlling_character"`
	Age                  float64            `json:"age"`
	Health               float64            `json:"health"`    // a fraction, shown as a percentage
	Freshness            float64            `json:"freshness"` // a fraction, shown as a percentage
	Attributes           Attributes         `json:"attributes"`
	DivineGrace          float64            `json:"divine_grace"`
	Prestige             float64            `json:"prestige"`
	Power                float64            `json:"power"`
	Authority            float64            `json:"authority"`
	Wealth               float64            `json:"wealth"`
	Imprisoned           bool               `json:"imprisoned"`
	AppearanceText       string             `json:"appearance_text"`
	BackgroundText       string             `json:"background_text"`
	GreetingText         string             `json:"greeting_text"`
	SummaryDescription   string             `json:"summary_description"`
	Skills               []CharacterSkill   `json:"skills"`
	Items                []InventoryItem    `json:"items"`
	Languages            []CharacterLang    `json:"languages"`
	Rumors               []CharacterRumor   `json:"rumors"`
	Traits               []string           `json:"traits"`
	SpellSymbols         []SpellSymbolEntry `json:"spell_symbols"`
	Titles               []string           `json:"titles"`
}

// Attributes are a character's attributes on the 0-6+ scale. The report
// rounds all but beauty with ReportRound to AttributeExactness, as
// Fill_Report_Table did.
type Attributes struct {
	Charisma        float64 `json:"charisma"`
	Intelligence    float64 `json:"intelligence"`
	Supernaturalism float64 `json:"supernaturalism"`
	Willpower       float64 `json:"willpower"`
	Morality        float64 `json:"morality"`
	Consistency     float64 `json:"consistency"`
	Loyalty         float64 `json:"loyalty"`
	Agility         float64 `json:"agility"`
	Beauty          float64 `json:"beauty"`
	Constitution    float64 `json:"constitution"`
	Life            float64 `json:"life"`
	Quickness       float64 `json:"quickness"`
	Strength        float64 `json:"strength"`
	Perception      float64 `json:"perception"`
}

type CharacterSkill struct {
	SkillID        int64   `json:"skill_id"`
	Name           string  `json:"name"`
	EffectiveLevel float64 `json:"effective_level"`
}

type InventoryItem struct {
	ItemID      int64   `json:"item_id"`
	Name        string  `json:"name"`
	Amount      float64 `json:"amount"`
	Condition   float64 `json:"condition"`
	TotalWeight float64 `json:"total_weight"`
}

type CharacterLang struct {
	LanguageID int64  `json:"language_id"`
	Name       string `json:"name"`
	Fluent     bool   `json:"fluent"`
	Literate   bool   `json:"literate"`
}

type CharacterRumor struct {
	RumorID      int64  `json:"rumor_id"`
	Text         string `json:"text"`
	SecrecyLevel int64  `json:"secrecy_level"`
}

type SpellSymbolEntry struct {
	SpellSymbolID int64   `json:"spell_symbol_id"`
	MemoryCost    float64 `json:"memory_cost"`
}

// GroupReport mirrors tbl_group and its member/inventory sub-tables.
type GroupReport struct {
	ID                 int64           `json:"id"`
	Name               string          `json:"name"`
	Location           string          `json:"location"`
	LeadingCharacter   string          `json:"leading_character"`
	Strategy           string          `json:"strategy"`
	DefaultStrategy    string          `json:"default_strategy"`
	Tactic             string          `json:"tactic"`
	TravelMode         string          `json:"travel_mode"`
	OperationalFeint   string          `json:"operational_feint"`
	Morale             float64         `json:"morale"`
	CurrentlyMoving    bool            `json:"currently_moving"`
	SummaryDescription string          `json:"summary_description"`
	Members            []GroupMember   `json:"members"`
	Items              []InventoryItem `json:"items"`
}

type GroupMember struct {
	CharacterID   int64   `json:"character_id"`
	NamePresented string  `json:"name_presented"`
	Imprisoned    bool    `json:"imprisoned"`
	CurrentHealth float64 `json:"current_health"`
}

// BuildingReport mirrors tbl_building.
type BuildingReport struct {
	ID                 int64           `json:"id"`
	Name               string          `json:"name"`
	BuildingType       string          `json:"building_type"`
	Location           string          `json:"location"`
	SummaryDescription string          `json:"summary_description"`
	Items              []InventoryItem `json:"items"`
}

// HabitationReport mirrors tbl_habitation.
type HabitationReport struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Location           string `json:"location"`
	Inhabitants        int64  `json:"inhabitants"`
	SummaryDescription string `json:"summary_description"`
}

// EstateReport mirrors tbl_estate.
type EstateReport struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	Location           string `json:"location"`
	SummaryDescription string `json:"summary_description"`
}

// OrderReport mirrors tbl_order_to_be_executed.
type OrderReport struct {
	ID               int64   `json:"id"`
	OrderName        string  `json:"order_name"`
	ExecutionStatus  string  `json:"execution_status"`
	ModuleDay        int     `json:"module_day"`
	ModuleDayFancy   string  `json:"module_day_fancy"`
	RetriesLeft      int     `json:"retries_left"`
	RepeatsLeft      int     `json:"repeats_left"`
	LineCost         float64 `json:"line_cost"`
	PresentationLine string  `json:"presentation_line"`
}

// EventReport mirrors tbl_report.
type EventReport struct {
	ID                  int64  `json:"id"`
	ReportTypeID        int64  `json:"report_type_id"`
	ModuleDay           int    `json:"module_day"`
	ModuleDayFancy      string `json:"module_day_fancy"`
	Text                string `json:"text"`
	NonProportionalFont bool   `json:"non_proportional_font"`
}

// RenderText formats the PositionReport as a readable plain-text report
// suitable for email delivery or terminal inspection.
func (r *PositionReport) RenderText() string {
	var b strings.Builder
	hr := HorizontalRule(78)

	b.WriteString(hr + "\n")
	if r.Lang.IsGerman() {
		b.WriteString(CentrifyText(fmt.Sprintf("MYSTICORA AUSWERTUNG — SPIEL %d — POSITION %d", r.GameID, r.PositionID), 78) + "\n")
		b.WriteString(CentrifyText(fmt.Sprintf("%s (%s)", r.PositionName, r.ReportDateFancy), 78) + "\n")
	} else {
		b.WriteString(CentrifyText(fmt.Sprintf("MYSTICORA TURN REPORT — GAME %d — POSITION %d", r.GameID, r.PositionID), 78) + "\n")
		b.WriteString(CentrifyText(fmt.Sprintf("%s (%s)", r.PositionName, r.ReportDateFancy), 78) + "\n")
	}
	b.WriteString(hr + "\n\n")

	if len(r.Summary) > 0 {
		if r.Lang.IsGerman() {
			b.WriteString("ÜBERSICHT\n")
		} else {
			b.WriteString("POSITION SUMMARY\n")
		}
		for _, s := range r.Summary {
			idStr := text.ReportIDFormat(s.ObjectID, r.Lang, "", true)
			name := s.Name
			if name == "" {
				name = s.ObjectTypeName
			}
			b.WriteString(fmt.Sprintf("  - [%s] %s %s — %s\n", s.ObjectTypeName, name, idStr, s.Location))
		}
		b.WriteString("\n")
	}

	if len(r.Events) > 0 {
		if r.Lang.IsGerman() {
			b.WriteString("EREIGNISSE\n")
		} else {
			b.WriteString("EVENTS\n")
		}
		for _, ev := range r.Events {
			b.WriteString(fmt.Sprintf("[%s]\n%s\n\n", ev.ModuleDayFancy, strings.TrimSpace(ev.Text)))
		}
	}

	if len(r.Characters) > 0 {
		if r.Lang.IsGerman() {
			b.WriteString("CHARAKTERE\n")
		} else {
			b.WriteString("CHARACTERS\n")
		}
		for _, c := range r.Characters {
			b.WriteString(fmt.Sprintf("  %s %s — %s\n", c.NamePresented, text.ReportIDFormat(c.ID, r.Lang, "", true), c.BodyLocation))
			if c.SummaryDescription != "" {
				b.WriteString("    " + c.SummaryDescription + "\n")
			}
			b.WriteString("    " + DescribeAttributes(c.Attributes, r.Lang) + "\n")
			b.WriteString("    " + DescribeStanding(c, r.Lang) + "\n")
		}
		b.WriteString("\n")
	}

	if len(r.Groups) > 0 {
		if r.Lang.IsGerman() {
			b.WriteString("GRUPPEN\n")
		} else {
			b.WriteString("GROUPS\n")
		}
		for _, g := range r.Groups {
			name := g.Name
			if name == "" {
				name = text.ReportIDFormat(g.ID, r.Lang, "", false)
			}
			b.WriteString(fmt.Sprintf("  %s %s — %s\n", name, text.ReportIDFormat(g.ID, r.Lang, "", true), g.Location))
			if g.SummaryDescription != "" {
				b.WriteString("    " + g.SummaryDescription + "\n")
			}
		}
		b.WriteString("\n")
	}

	if len(r.Orders) > 0 {
		if r.Lang.IsGerman() {
			b.WriteString("GEPLANTE BEFEHLE\n")
		} else {
			b.WriteString("SCHEDULED ORDERS\n")
		}
		for _, o := range r.Orders {
			b.WriteString(fmt.Sprintf("  [%s] %s — %s\n", o.ModuleDayFancy, o.PresentationLine, o.ExecutionStatus))
		}
		b.WriteString("\n")
	}

	return b.String()
}
