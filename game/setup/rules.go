package setup

import (
	"fmt"
	"math"
	"strings"
)

// Severity mirrors MYR_OK / MYR_WARNING / MYR_ERROR in the PHP Setup System.
type Severity string

const (
	SeverityOK      Severity = "ok"
	SeverityWarning Severity = "warning"
	SeverityError   Severity = "error"
)

// CheckMessage is a single validation diagnostic produced by CheckPosition.
type CheckMessage struct {
	Scope    string   `json:"scope"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
}

// GamePricing holds the per-game setup point parameters from tkey_stp_conf_game.
type GamePricing struct {
	MaxSetupPoints             float64
	MoneyCost                  float64
	AdditionalRuralPopCost     float64
	EstateIncludedPopulation   int
	EstateIncludedBuildingCost float64
	AdditionalUrbanPopCost     float64
	HabitationIncludedPop      int
	HabitationIncludedBldgCost float64
	HabitationFreeTownCost     float64
	HabitationGivesUpCharter   float64
	HabitationWallCost         float64
	HabitationHarborCost       float64
}

// DefaultPricing returns standard Mysticora game-10 setup pricing parameters.
func DefaultPricing(maxSetupPoints float64) GamePricing {
	if maxSetupPoints <= 0 {
		maxSetupPoints = 100
	}
	return GamePricing{
		MaxSetupPoints:             maxSetupPoints,
		MoneyCost:                  0.01,
		AdditionalRuralPopCost:     0.05,
		EstateIncludedPopulation:   100,
		EstateIncludedBuildingCost: 10,
		AdditionalUrbanPopCost:     0.05,
		HabitationIncludedPop:      200,
		HabitationIncludedBldgCost: 15,
		HabitationFreeTownCost:     20,
		HabitationGivesUpCharter:   -10,
		HabitationWallCost:         25,
		HabitationHarborCost:       15,
	}
}

// PositionDraft holds a player's in-progress or submitted setup position.
type PositionDraft struct {
	ID                  int64             `json:"id"`
	GameID              int64             `json:"game_id"`
	AccountID           int64             `json:"account_id"`
	Name                string            `json:"name"`
	NameGerman          string            `json:"name_german"`
	AlternativeLanguage bool              `json:"alternative_language"`
	Submitted           bool              `json:"submitted"`
	Downloaded          bool              `json:"downloaded"`
	ImportedPositionID  *int64            `json:"imported_position_id"`
	SetupPointsUsed     float64           `json:"setup_points_used"`
	MaxSetupPoints      float64           `json:"max_setup_points"`
	ReportFormats       []string          `json:"report_formats"`
	Characters          []CharacterDraft  `json:"characters"`
	Groups              []GroupDraft      `json:"groups"`
	Habitations         []HabitationDraft `json:"habitations"`
	Estates             []EstateDraft     `json:"estates"`
	Buildings           []BuildingDraft   `json:"buildings"`
}

type CharacterDraft struct {
	ID               int64   `json:"id"`
	SetupPositionID  int64   `json:"setup_position_id"`
	IsMain           bool    `json:"is_main"`
	FirstName        string  `json:"first_name"`
	FamilyName       string  `json:"family_name"`
	Appellation      string  `json:"appellation"`
	UseFirstName     bool    `json:"use_first_name"`
	UseFamilyName    bool    `json:"use_family_name"`
	UseAppellation   bool    `json:"use_appellation"`
	RaceID           int     `json:"race_id"`
	SexID            int     `json:"sex_id"`
	AgePhaseID       int     `json:"age_phase_id"`
	PeopleID         int     `json:"people_id"`
	CharacterClassID int     `json:"character_class_id"`
	SocialClassID    int     `json:"social_class_id"`
	FaithID          int     `json:"faith_id"`
	RealmID          int     `json:"realm_id"`
	ClassLevel       int     `json:"class_level"`
	Strength         float64 `json:"strength"`
	Dexterity        float64 `json:"dexterity"`
	Constitution     float64 `json:"constitution"`
	Intelligence     float64 `json:"intelligence"`
	Charisma         float64 `json:"charisma"`
	Willpower        float64 `json:"willpower"`
	Perception       float64 `json:"perception"`
	Age              float64 `json:"age"`
	Money            float64 `json:"money"`
	MonthlyPay       float64 `json:"monthly_pay"`
	DivineGrace      float64 `json:"divine_grace"`
	SetupCost        float64 `json:"setup_cost"`
}

func (c CharacterDraft) DisplayName() string {
	var parts []string
	if c.UseAppellation && strings.TrimSpace(c.Appellation) != "" {
		parts = append(parts, strings.TrimSpace(c.Appellation))
	}
	if c.UseFirstName && strings.TrimSpace(c.FirstName) != "" {
		parts = append(parts, strings.TrimSpace(c.FirstName))
	}
	if c.UseFamilyName && strings.TrimSpace(c.FamilyName) != "" {
		parts = append(parts, strings.TrimSpace(c.FamilyName))
	}
	if len(parts) > 0 {
		return strings.Join(parts, " ")
	}
	fallback := strings.TrimSpace(strings.Join([]string{c.Appellation, c.FirstName, c.FamilyName}, " "))
	return fallback
}

type GroupDraft struct {
	ID              int64              `json:"id"`
	SetupPositionID int64              `json:"setup_position_id"`
	Name            string             `json:"name"`
	NameGerman      string             `json:"name_german"`
	SetupCost       float64            `json:"setup_cost"`
	SoldierUnits    []SoldierUnitDraft `json:"soldier_units"`
}

type SoldierUnitDraft struct {
	ID                int64   `json:"id"`
	SetupGroupID      int64   `json:"setup_group_id"`
	SoldierTypeID     int     `json:"soldier_type_id"`
	ExperienceLevelID int     `json:"experience_level_id"`
	Amount            int     `json:"amount"`
	TypeCost          float64 `json:"type_cost"`
	LevelCost         float64 `json:"level_cost"`
	SetupCost         float64 `json:"setup_cost"`
}

type HabitationDraft struct {
	ID                  int64   `json:"id"`
	SetupPositionID     int64   `json:"setup_position_id"`
	Name                string  `json:"name"`
	Inhabitants         int     `json:"inhabitants"`
	IsFreeTown          bool    `json:"is_free_town"`
	GivesUpLegalCharter bool    `json:"gives_up_legal_charter"`
	HasWall             bool    `json:"has_wall"`
	HasHarbor           bool    `json:"has_harbor"`
	SetupCost           float64 `json:"setup_cost"`
}

type EstateDraft struct {
	ID               int64   `json:"id"`
	SetupPositionID  int64   `json:"setup_position_id"`
	Name             string  `json:"name"`
	TillageTypeID    int     `json:"tillage_type_id"`
	SpecialProduceID int     `json:"special_produce_id"`
	Inhabitants      int     `json:"inhabitants"`
	SetupCost        float64 `json:"setup_cost"`
}

type BuildingDraft struct {
	ID              int64   `json:"id"`
	SetupPositionID int64   `json:"setup_position_id"`
	Name            string  `json:"name"`
	NameGerman      string  `json:"name_german"`
	BuildingTypeID  int     `json:"building_type_id"`
	SetupCost       float64 `json:"setup_cost"`
}

// SoldierUnitCost mirrors class.myrSoldierUnit.php::updateSetupCost().
func SoldierUnitCost(u SoldierUnitDraft) float64 {
	if u.Amount <= 0 {
		return 0
	}
	return roundCost(float64(u.Amount) * (u.LevelCost + u.TypeCost))
}

// GroupCost mirrors class.myrGroup.php::updateSetupCost().
func GroupCost(g *GroupDraft) float64 {
	soldiersCost := 0.0
	for i := range g.SoldierUnits {
		g.SoldierUnits[i].SetupCost = SoldierUnitCost(g.SoldierUnits[i])
		soldiersCost += g.SoldierUnits[i].SetupCost
	}
	return roundCost(15 + soldiersCost)
}

// EstateCost mirrors class.myrEstate.php::updateSetupCost().
func EstateCost(e EstateDraft, p GamePricing) float64 {
	cost := 50 - p.EstateIncludedBuildingCost
	extraPop := max(0, e.Inhabitants-p.EstateIncludedPopulation)
	cost += float64(extraPop) * p.AdditionalRuralPopCost
	return roundCost(cost)
}

// HabitationCost mirrors class.myrHabitation.php::updateSetupCost().
func HabitationCost(h HabitationDraft, p GamePricing) float64 {
	cost := 70 - p.HabitationIncludedBldgCost
	if h.IsFreeTown {
		cost += p.HabitationFreeTownCost
	}
	if h.GivesUpLegalCharter {
		cost += p.HabitationGivesUpCharter
	}
	if h.HasWall {
		cost += p.HabitationWallCost
	}
	if h.HasHarbor {
		cost += p.HabitationHarborCost
	}
	extraPop := max(0, h.Inhabitants-p.HabitationIncludedPop)
	cost += float64(extraPop) * p.AdditionalUrbanPopCost
	return roundCost(cost)
}

// CharacterCost mirrors class.myrCharacter.php::recalculateSetupCost() using
// class level, attribute offsets from baseline 10, money, and divine grace.
func CharacterCost(c CharacterDraft, p GamePricing) float64 {
	base := 10.0
	if !c.IsMain {
		base = 5.0
	}
	level := max(1, c.ClassLevel)
	levelCost := float64(level-1) * 5.0

	attrs := []float64{c.Strength, c.Dexterity, c.Constitution, c.Intelligence, c.Charisma, c.Willpower, c.Perception}
	attrCost := 0.0
	for _, v := range attrs {
		if v > 10 {
			attrCost += (v - 10) * 1.5
		} else if v < 10 {
			attrCost -= (10 - v) * 0.75
		}
	}

	moneyCost := math.Max(0, c.Money) * p.MoneyCost
	graceCost := math.Max(0, c.DivineGrace) * 0.5
	total := base + levelCost + attrCost + moneyCost + graceCost
	if total < 0 {
		total = 0
	}
	return roundCost(total)
}

// RecalculatePositionCost mirrors class.myrPosition.php::recalculateSetupCost().
func RecalculatePositionCost(pos *PositionDraft, p GamePricing) float64 {
	total := 0.0
	for i := range pos.Characters {
		pos.Characters[i].SetupCost = CharacterCost(pos.Characters[i], p)
		total += pos.Characters[i].SetupCost
	}
	for i := range pos.Groups {
		pos.Groups[i].SetupCost = GroupCost(&pos.Groups[i])
		total += pos.Groups[i].SetupCost
	}
	for i := range pos.Habitations {
		pos.Habitations[i].SetupCost = HabitationCost(pos.Habitations[i], p)
		total += pos.Habitations[i].SetupCost
	}
	for i := range pos.Estates {
		pos.Estates[i].SetupCost = EstateCost(pos.Estates[i], p)
		total += pos.Estates[i].SetupCost
	}
	for i := range pos.Buildings {
		if pos.Buildings[i].SetupCost <= 0 {
			pos.Buildings[i].SetupCost = 10
		}
		total += pos.Buildings[i].SetupCost
	}
	pos.SetupPointsUsed = roundCost(total)
	return pos.SetupPointsUsed
}

// CheckPosition mirrors class.myrPosition.php::check() and the entity check()
// methods in class.myrCharacter, myrGroup, myrBuilding, myrHabitation, myrEstate.
func CheckPosition(pos *PositionDraft, p GamePricing) []CheckMessage {
	var msgs []CheckMessage

	if strings.TrimSpace(pos.Name) == "" && strings.TrimSpace(pos.NameGerman) == "" {
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityError, Message: "Position name is required."})
	}

	hasMain := false
	for _, c := range pos.Characters {
		if c.IsMain {
			hasMain = true
		}
		scope := fmt.Sprintf("character:%d", c.ID)
		label := c.DisplayName()
		if label == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character must have a name."})
		}
		if !c.UseFirstName && !c.UseFamilyName && !c.UseAppellation {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character must enable at least one name option."})
		}
		if (c.UseFirstName && strings.TrimSpace(c.FirstName) == "") ||
			(c.UseFamilyName && strings.TrimSpace(c.FamilyName) == "") ||
			(c.UseAppellation && strings.TrimSpace(c.Appellation) == "") {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Enabled character name option is blank."})
		}
		if c.RaceID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character race is required."})
		}
		if c.AgePhaseID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character age phase is required."})
		}
		if c.SexID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character sex is required."})
		}
		if c.CharacterClassID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character class is required."})
		}
		if c.PeopleID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character people is required."})
		}
		if c.SocialClassID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Character social class is required."})
		}
	}
	if !hasMain {
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityError, Message: "Position must have a main character."})
	}

	for _, g := range pos.Groups {
		scope := fmt.Sprintf("group:%d", g.ID)
		if strings.TrimSpace(g.Name) == "" && strings.TrimSpace(g.NameGerman) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Group name is required."})
		}
	}

	for _, b := range pos.Buildings {
		scope := fmt.Sprintf("building:%d", b.ID)
		if strings.TrimSpace(b.Name) == "" && strings.TrimSpace(b.NameGerman) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Building name is required."})
		}
		if b.BuildingTypeID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Building type is required."})
		}
	}

	for _, h := range pos.Habitations {
		scope := fmt.Sprintf("habitation:%d", h.ID)
		if strings.TrimSpace(h.Name) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Habitation name is required."})
		}
	}

	for _, e := range pos.Estates {
		scope := fmt.Sprintf("estate:%d", e.ID)
		if strings.TrimSpace(e.Name) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Estate name is required."})
		}
		if e.TillageTypeID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Estate tillage type is required."})
		}
		if e.SpecialProduceID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityWarning, Message: "Estate has no special produce selected."})
		}
	}

	maxPts := p.MaxSetupPoints
	if pos.MaxSetupPoints > 0 {
		maxPts = pos.MaxSetupPoints
	}
	if pos.SetupPointsUsed > maxPts {
		msgs = append(msgs, CheckMessage{
			Scope:    "position",
			Severity: SeverityError,
			Message:  fmt.Sprintf("Setup points used (%.2f) exceed maximum allowed (%.2f).", pos.SetupPointsUsed, maxPts),
		})
	} else {
		remaining := math.Max(0, maxPts-math.Ceil(pos.SetupPointsUsed*10)/10)
		if remaining >= 1 {
			msgs = append(msgs, CheckMessage{
				Scope:    "position",
				Severity: SeverityWarning,
				Message:  fmt.Sprintf("%.1f setup points remain unspent.", remaining),
			})
		}
	}

	if len(pos.ReportFormats) == 0 {
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityError, Message: "At least one report file format must be selected."})
	}

	if len(msgs) == 0 {
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityOK, Message: "Position setup passes all checks."})
	}
	return msgs
}

// HasErrors returns true if any check message has SeverityError.
func HasErrors(msgs []CheckMessage) bool {
	for _, m := range msgs {
		if m.Severity == SeverityError {
			return true
		}
	}
	return false
}

func roundCost(v float64) float64 {
	return math.Round(v*100) / 100
}
