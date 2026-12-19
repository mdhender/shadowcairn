package setup

import (
	"fmt"
	"math"
	"slices"
	"strconv"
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
	// MessageGerman follows the German texts of tfix_setup_text (SC-P2-10).
	MessageGerman string `json:"message_german"`
}

// germanName is a choice's German name, else its English one.
func germanName(c Choice) string {
	if c.NameGerman != "" {
		return c.NameGerman
	}
	return c.Name
}

// germanNumber formats v with a decimal comma.
func germanNumber(v float64, digits int) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', digits, 64), ".", ",", 1)
}

// Constants of the PHP Setup System (myrDefinitions.php and the class files).
const (
	LiteracySkillID          = 21
	MaxDivineGrace           = 4
	MaxSkillLevel            = 10
	MaxAttribute             = 10
	CharacterMinSizeFactor   = 0.75
	CharacterMaxSizeFactor   = 1.25
	SkillRelationUnrelated   = 0
	SkillRelationRelated     = 1
	SkillRelationBasic       = 2
	standardLoyalty          = 3
	groupBasicCost           = 15
	estateBasicCost          = 50
	habitationBasicCost      = 80
	attributeLoyalty         = "loyalty"
	attributeLife            = "life"
	attributeSize            = "size"
	attributeSupernaturalism = "supernaturalism"
)

// AttributeMorality is chosen freely, at no cost; RaceStandards also holds
// each race's morality.
const AttributeMorality = "morality"

// AttributeNames lists the attributes a character buys, in the order of
// class.myrCharacter.php updateAttributesSetupCost().
var AttributeNames = []string{
	"charisma", "intelligence", "willpower", "supernaturalism", "consistency", "loyalty", "agility",
	"beauty", "constitution", "life", "quickness", "strength", "perception", "size",
}

// GamePricing holds a game's setup prices (tkey_stp_conf_game).
type GamePricing struct {
	ClassLevelBasicCost             float64
	ClassLevelCostExponent          float64
	BasicSkillBasicCost             float64
	BasicSkillCostExponent          float64
	RelatedSkillBasicCost           float64
	RelatedSkillCostExponent        float64
	UnrelatedSkillBasicCost         float64
	UnrelatedSkillCostExponent      float64
	AttributeBonusThreshold         float64
	AttributeAboveBasicCost         float64
	AttributeAboveCostExponent      float64
	AttributeBelowBasicCost         float64
	AttributeBelowCostExponent      float64
	AttributeMinimum                float64
	MoralityMinimum                 float64
	MoralityMaximum                 float64
	DivineGraceNonFanaticBaseCost   float64
	DivineGraceFanaticBaseCost      float64
	FreeDivineGraceNonFanaticPriest float64
	FreeDivineGraceFanaticPriest    float64
	MonthlyWageCostPerMoney         float64
	MainCharacterPurchaseMinimum    float64
	NonMainCharacterPurchaseMinimum float64
	CharacterNegativePointsLimit    float64
	LoyaltyBonusFactor              float64
	LanguageCostBasic               float64
	LanguageCostFluent              float64
	MoneyCost                       float64
	AdditionalRuralPopCost          float64
	EstateIncludedPopulation        int
	EstateIncludedBuildingCost      float64
	AdditionalUrbanPopCost          float64
	HabitationIncludedPop           int
	HabitationIncludedBldgCost      float64
	HabitationFreeTownCost          float64
	HabitationGivesUpCharter        float64
	HabitationWallCost              float64
	HabitationHarborCost            float64
}

// DefaultPricing returns game 10's setup prices, which the restarted game
// keeps (#94; hextra/content/handbook/reference/setup-points.md).
func DefaultPricing() GamePricing {
	return GamePricing{
		ClassLevelBasicCost:             4,
		ClassLevelCostExponent:          2,
		BasicSkillBasicCost:             3,
		BasicSkillCostExponent:          2,
		RelatedSkillBasicCost:           6,
		RelatedSkillCostExponent:        2,
		UnrelatedSkillBasicCost:         12,
		UnrelatedSkillCostExponent:      2,
		AttributeBonusThreshold:         1,
		AttributeAboveBasicCost:         5,
		AttributeAboveCostExponent:      2,
		AttributeBelowBasicCost:         5,
		AttributeBelowCostExponent:      1,
		AttributeMinimum:                0.5,
		MoralityMinimum:                 1,
		MoralityMaximum:                 9,
		DivineGraceNonFanaticBaseCost:   10,
		DivineGraceFanaticBaseCost:      5,
		FreeDivineGraceNonFanaticPriest: 0.5,
		FreeDivineGraceFanaticPriest:    1,
		MonthlyWageCostPerMoney:         -0.1,
		MainCharacterPurchaseMinimum:    0,
		NonMainCharacterPurchaseMinimum: 5,
		CharacterNegativePointsLimit:    20,
		LoyaltyBonusFactor:              0.5,
		LanguageCostBasic:               3,
		LanguageCostFluent:              6,
		MoneyCost:                       0.005,
		AdditionalRuralPopCost:          0.02,
		EstateIncludedPopulation:        500,
		EstateIncludedBuildingCost:      10,
		AdditionalUrbanPopCost:          0.04,
		HabitationIncludedPop:           500,
		HabitationIncludedBldgCost:      20,
		HabitationFreeTownCost:          5,
		HabitationGivesUpCharter:        -10,
		HabitationWallCost:              10,
		HabitationHarborCost:            10,
	}
}

// MaxSetupPoints mirrors class.myrGame.php getMaxSetupPoints(): a game's
// budget grows by its progression for each day between the scenario start
// and the next date new positions enter, so late joiners catch up.
func MaxSetupPoints(setupPoints float64, scenarioDateStart, nextEntryDate int64, progression float64) float64 {
	return setupPoints + float64(nextEntryDate-scenarioDateStart)*progression
}

// Choice is one option a game offers in the Setup System, with its setup
// cost, or its price in shillings for items.
type Choice struct {
	ID                  int     `json:"id"`
	Name                string  `json:"name"`
	NameGerman          string  `json:"name_german"`
	Cost                float64 `json:"cost"`
	LanguageID          int     `json:"language_id,omitempty"`
	OppositeID          int     `json:"opposite_id,omitempty"`
	SkillID             int     `json:"skill_id,omitempty"`
	LiteracyNeeded      bool    `json:"literacy_needed,omitempty"`
	Divisible           bool    `json:"divisible,omitempty"`
	Priest              bool    `json:"priest,omitempty"`
	RaceID              int     `json:"race_id,omitzero"`
	PeopleRestrictionID int     `json:"people_restriction_id,omitzero"`
}

// Catalog holds what one game offers in the Setup System and the tables its
// prices and checks look up (the tfix_stp_conf_*, tkey_stp_conf_* and
// trel_stp_conf_* tables of myr_setup).
type Catalog struct {
	Races              []Choice                   `json:"races"`
	Sexes              []Choice                   `json:"sexes"`
	AgePhases          []Choice                   `json:"age_phases"`
	Peoples            []Choice                   `json:"peoples"`
	CharacterClasses   []Choice                   `json:"character_classes"`
	SocialClasses      []Choice                   `json:"social_classes"`
	Faiths             []Choice                   `json:"faiths"`
	Skills             []Choice                   `json:"skills"`
	Traits             []Choice                   `json:"traits"`
	Languages          []Choice                   `json:"languages"`
	SpellSymbols       []Choice                   `json:"spell_symbols"`
	Items              []Choice                   `json:"items"`
	SoldierTypes       []Choice                   `json:"soldier_types"`
	ExperienceLevels   []Choice                   `json:"experience_levels"`
	RaceStandards      map[int]map[string]float64 `json:"race_standards"`
	RaceSexes          [][2]int                   `json:"race_sexes"`
	RacePeoples        [][2]int                   `json:"race_peoples"`
	ClassSocialClasses [][2]int                   `json:"class_social_classes"`
	SkillRelations     map[int]map[int]int        `json:"skill_relations"`
}

func findChoice(list []Choice, id int) (Choice, bool) {
	for _, c := range list {
		if c.ID == id {
			return c, true
		}
	}
	return Choice{}, false
}

func hasPair(pairs [][2]int, a, b int) bool {
	for _, p := range pairs {
		if p[0] == a && p[1] == b {
			return true
		}
	}
	return false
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
	ID               int64                  `json:"id"`
	SetupPositionID  int64                  `json:"setup_position_id"`
	IsMain           bool                   `json:"is_main"`
	FirstName        string                 `json:"first_name"`
	FamilyName       string                 `json:"family_name"`
	Appellation      string                 `json:"appellation"`
	UseFirstName     bool                   `json:"use_first_name"`
	UseFamilyName    bool                   `json:"use_family_name"`
	UseAppellation   bool                   `json:"use_appellation"`
	RaceID           int                    `json:"race_id"`
	SexID            int                    `json:"sex_id"`
	AgePhaseID       int                    `json:"age_phase_id"`
	PeopleID         int                    `json:"people_id"`
	CharacterClassID int                    `json:"character_class_id"`
	SocialClassID    int                    `json:"social_class_id"`
	FaithID          int                    `json:"faith_id"`
	Fanatic          bool                   `json:"fanatic"`
	RealmID          int                    `json:"realm_id"`
	ClassLevel       float64                `json:"class_level"`
	Morality         float64                `json:"morality"`
	Attributes       map[string]float64     `json:"attributes"`
	MonthlyPay       float64                `json:"monthly_pay"`
	DivineGrace      float64                `json:"divine_grace"`
	Skills           []CharacterSkill       `json:"skills"`
	Traits           []CharacterTrait       `json:"traits"`
	Languages        []CharacterLanguage    `json:"languages"`
	SpellSymbols     []CharacterSpellSymbol `json:"spell_symbols"`
	Items            []CharacterItem        `json:"items"`
	Costs            CharacterCosts         `json:"costs"`
	SetupCost        float64                `json:"setup_cost"`
}

type CharacterSkill struct {
	ID                  int64   `json:"id"`
	SkillID             int     `json:"skill_id"`
	Level               float64 `json:"level"`
	GrantedByClassLevel bool    `json:"granted_by_class_level"`
}

type CharacterTrait struct {
	ID      int64 `json:"id"`
	TraitID int   `json:"trait_id"`
}

type CharacterLanguage struct {
	ID         int64 `json:"id"`
	LanguageID int   `json:"language_id"`
	Fluent     bool  `json:"fluent"`
}

type CharacterSpellSymbol struct {
	ID            int64 `json:"id"`
	SpellSymbolID int   `json:"spell_symbol_id"`
}

type CharacterItem struct {
	ID     int64   `json:"id"`
	ItemID int     `json:"item_id"`
	Amount float64 `json:"amount"`
}

// CharacterCosts holds the subtotals of tkey_stp_play_character
// (dn_*_setup_cost). Negative sums the points given back by descriptors,
// attributes and traits, which the 20-point limit applies to.
type CharacterCosts struct {
	Descriptors  float64 `json:"descriptors"`
	Languages    float64 `json:"languages"`
	Attributes   float64 `json:"attributes"`
	Skills       float64 `json:"skills"`
	SpellSymbols float64 `json:"spell_symbols"`
	Traits       float64 `json:"traits"`
	Items        float64 `json:"items"`
	Total        float64 `json:"total"`
	Negative     float64 `json:"negative"`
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

// StandardAttributes returns the attributes a new character of the race
// starts with; a follower's loyalty includes the free bonus from the
// controlling character's charisma (saveAttributes).
func StandardAttributes(cat *Catalog, raceID int, controllerCharisma float64, p GamePricing) map[string]float64 {
	attrs := make(map[string]float64, len(AttributeNames))
	for _, name := range AttributeNames {
		attrs[name] = cat.RaceStandards[raceID][name]
	}
	attrs[attributeLoyalty] += controllerCharisma * p.LoyaltyBonusFactor
	return attrs
}

type GroupDraft struct {
	ID              int64              `json:"id"`
	SetupPositionID int64              `json:"setup_position_id"`
	Name            string             `json:"name"`
	NameGerman      string             `json:"name_german"`
	ItemsCost       float64            `json:"items_cost"`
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

func (pos *PositionDraft) CanRecruit(cat *Catalog, unit SoldierUnitDraft) bool {
	typ, typeOK := findChoice(cat.SoldierTypes, unit.SoldierTypeID)
	_, levelOK := findChoice(cat.ExperienceLevels, unit.ExperienceLevelID)
	// INTENT: Setup Points and game 10's fi_race and fi_people_restriction
	// limit recruitment. class.myrSoldierUnit.php filtered only by people.
	return typeOK && levelOK && unit.Amount > 0 && slices.ContainsFunc(pos.Characters, func(c CharacterDraft) bool {
		return c.IsMain && c.RaceID == typ.RaceID && (typ.PeopleRestrictionID == 0 || typ.PeopleRestrictionID == c.PeopleID)
	})
}

// GroupCost mirrors class.myrGroup.php::updateSetupCost().
func GroupCost(g *GroupDraft, cat *Catalog) float64 {
	soldiersCost := 0.0
	for i := range g.SoldierUnits {
		u := &g.SoldierUnits[i]
		typ, _ := findChoice(cat.SoldierTypes, u.SoldierTypeID)
		level, _ := findChoice(cat.ExperienceLevels, u.ExperienceLevelID)
		u.TypeCost, u.LevelCost = typ.Cost, level.Cost
		u.SetupCost = roundCost(float64(max(0, u.Amount)) * (typ.Cost + level.Cost))
		soldiersCost += u.SetupCost
	}
	return roundCost(groupBasicCost + soldiersCost + g.ItemsCost)
}

// EstateCost mirrors class.myrEstate.php::updateSetupCost(); the residence
// is priced as a building of its own.
func EstateCost(e EstateDraft, p GamePricing) float64 {
	cost := estateBasicCost - p.EstateIncludedBuildingCost
	extraPop := max(0, e.Inhabitants-p.EstateIncludedPopulation)
	cost += float64(extraPop) * p.AdditionalRuralPopCost
	return roundCost(cost)
}

// HabitationCost mirrors class.myrHabitation.php::updateSetupCost(); the
// residence is priced as a building of its own.
func HabitationCost(h HabitationDraft, p GamePricing) float64 {
	cost := habitationBasicCost - p.HabitationIncludedBldgCost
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

// SkillCost prices one bought skill level by its relation to the
// character's class (getBasicSkillCost, getRelatedSkillCost,
// getUnrelatedSkillCost).
func SkillCost(level float64, relation int, p GamePricing) float64 {
	switch relation {
	case SkillRelationBasic:
		return p.BasicSkillBasicCost * math.Pow(level, p.BasicSkillCostExponent)
	case SkillRelationRelated:
		return p.RelatedSkillBasicCost * math.Pow(level, p.RelatedSkillCostExponent)
	default:
		return p.UnrelatedSkillBasicCost * math.Pow(level, p.UnrelatedSkillCostExponent)
	}
}

// SkillRelation returns how a skill relates to a character class
// (trel_stp_conf_skill_x_character_class); unlisted skills are unrelated.
func (cat *Catalog) SkillRelation(classID, skillID int) int {
	return cat.SkillRelations[classID][skillID]
}

// CanGrantSkill follows class.myrCharacter.php::makeSkills.
func (c *CharacterDraft) CanGrantSkill(cat *Catalog, skillID int) bool {
	return c.ClassLevel >= 1 && cat.SkillRelation(c.CharacterClassID, skillID) == SkillRelationBasic
}

func (c *CharacterDraft) NeedsLiteracy(cat *Catalog) bool {
	return slices.ContainsFunc(c.Skills, func(s CharacterSkill) bool {
		skill, _ := findChoice(cat.Skills, s.SkillID)
		return skill.LiteracyNeeded
	})
}

func (cat *Catalog) NativeLanguage(peopleID int) int {
	people, _ := findChoice(cat.Peoples, peopleID)
	return people.LanguageID
}

// ItemPrice returns an item's setup price in shillings. Money is priced by
// its fixed value (shilling 1, gildling 50), not its market price.
func (cat *Catalog) ItemPrice(itemID int) float64 {
	item, _ := findChoice(cat.Items, itemID)
	return item.Cost
}

// CharacterCost mirrors class.myrCharacter.php::recalculateSetupCost().
// controllerCharisma is the charisma of the character a follower obeys, 0
// for the main character.
func CharacterCost(c CharacterDraft, controllerCharisma float64, cat *Catalog, p GamePricing) CharacterCosts {
	var costs CharacterCosts

	// updateDescriptorsSetupCost
	class, _ := findChoice(cat.CharacterClasses, c.CharacterClassID)
	free := 0.0
	if class.Priest {
		free = p.FreeDivineGraceNonFanaticPriest
		if c.Fanatic {
			free = p.FreeDivineGraceFanaticPriest
		}
	}
	if grace := c.DivineGrace - free; grace > 0 {
		base := p.DivineGraceNonFanaticBaseCost
		if c.Fanatic {
			base = p.DivineGraceFanaticBaseCost
		}
		costs.Descriptors += math.Pow(base, grace-1)
	}
	costs.Descriptors += roundCost(p.ClassLevelBasicCost * math.Pow(c.ClassLevel, p.ClassLevelCostExponent))
	ageCost := 0.0
	if age, ok := findChoice(cat.AgePhases, c.AgePhaseID); ok {
		ageCost = age.Cost
	}
	// INTENT: SC-P2-07 follows class.myrCharacter.php's controlled-character
	// wage field, despite one recovered main character receiving a credit.
	payCost := 0.0
	if !c.IsMain {
		payCost = c.MonthlyPay * p.MonthlyWageCostPerMoney
	}
	socialCost := 0.0
	if social, ok := findChoice(cat.SocialClasses, c.SocialClassID); ok {
		socialCost = social.Cost
	}
	for _, cost := range []float64{ageCost, payCost, socialCost} {
		costs.Descriptors += cost
		if cost < 0 {
			costs.Negative += cost
		}
	}

	// updateLanguagesSetupCost: the people's language is native and free.
	native := cat.NativeLanguage(c.PeopleID)
	for _, l := range c.Languages {
		if l.LanguageID == native {
			continue
		}
		if l.Fluent {
			costs.Languages += p.LanguageCostFluent
		} else {
			costs.Languages += p.LanguageCostBasic
		}
	}

	// updateAttributesSetupCost
	if std, ok := cat.RaceStandards[c.RaceID]; ok {
		for _, name := range AttributeNames {
			if c.IsMain && name == attributeLoyalty {
				continue
			}
			cost := attributeCost(name, c.Attributes[name]-std[name], controllerCharisma, p)
			costs.Attributes += cost
			if cost < 0 {
				costs.Negative += cost
			}
		}
	}

	// updateSkillsSetupCost: literacy at level 1 is free when a skill needs it.
	freeLiteracyCost := 0.0
	for _, s := range c.Skills {
		if s.GrantedByClassLevel && c.CanGrantSkill(cat, s.SkillID) {
			continue
		}
		relation := cat.SkillRelation(c.CharacterClassID, s.SkillID)
		costs.Skills += SkillCost(s.Level, relation, p)
		if s.SkillID == LiteracySkillID {
			freeLiteracyCost = SkillCost(1, relation, p)
		}
	}
	if c.NeedsLiteracy(cat) {
		costs.Skills -= freeLiteracyCost
	}

	// updateSpellSymbolsSetupCost
	for _, s := range c.SpellSymbols {
		symbol, _ := findChoice(cat.SpellSymbols, s.SpellSymbolID)
		costs.SpellSymbols += symbol.Cost
	}

	// updateTraitsSetupCost
	for _, t := range c.Traits {
		trait, _ := findChoice(cat.Traits, t.TraitID)
		costs.Traits += trait.Cost
		if trait.Cost < 0 {
			costs.Negative += trait.Cost
		}
	}

	// updateItemsSetupCost
	for _, it := range c.Items {
		costs.Items += cat.ItemPrice(it.ItemID) * p.MoneyCost * it.Amount
	}

	costs.Total = roundCost(costs.Descriptors + costs.Languages + costs.Attributes + costs.Skills +
		costs.SpellSymbols + costs.Traits + costs.Items)
	return costs
}

// attributeCost mirrors class.myrCharacter.php::calcAttributeCost() for an
// attribute diff points above (or below) the racial standard.
func attributeCost(name string, diff, controllerCharisma float64, p GamePricing) float64 {
	if name == attributeLoyalty {
		diff -= controllerCharisma * p.LoyaltyBonusFactor
	}
	if name == attributeLife {
		diff = math.Abs(diff)
	}
	var cost float64
	if math.Abs(diff) <= p.AttributeBonusThreshold {
		cost = p.AttributeBelowBasicCost * math.Pow(math.Abs(diff), p.AttributeBelowCostExponent)
	} else {
		cost = p.AttributeAboveBasicCost * math.Pow(math.Abs(diff), p.AttributeAboveCostExponent)
	}
	if diff < 0 {
		if name == attributeSize || name == attributeSupernaturalism {
			return 0
		}
		cost = -cost
	}
	return cost
}

func mainCharisma(pos *PositionDraft) float64 {
	for _, c := range pos.Characters {
		if c.IsMain {
			return c.Attributes["charisma"]
		}
	}
	return 0
}

// RecalculatePositionCost mirrors class.myrPosition.php::recalculateSetupCost().
func RecalculatePositionCost(pos *PositionDraft, cat *Catalog, p GamePricing) float64 {
	controllerCharisma := mainCharisma(pos)
	total := 0.0
	for i := range pos.Characters {
		c := &pos.Characters[i]
		charisma := controllerCharisma
		if c.IsMain {
			charisma = 0
		}
		c.Costs = CharacterCost(*c, charisma, cat, p)
		c.SetupCost = c.Costs.Total
		total += c.SetupCost
	}
	for i := range pos.Groups {
		pos.Groups[i].SetupCost = GroupCost(&pos.Groups[i], cat)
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
// It reads the costs RecalculatePositionCost stored on the draft.
func CheckPosition(pos *PositionDraft, cat *Catalog, p GamePricing) []CheckMessage {
	var msgs []CheckMessage

	if strings.TrimSpace(pos.Name) == "" && strings.TrimSpace(pos.NameGerman) == "" {
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityError, Message: "Position name is required.", MessageGerman: "Die Position braucht einen Namen."})
	}

	mains := 0
	for _, c := range pos.Characters {
		if c.IsMain {
			mains++
		}
		msgs = append(msgs, checkCharacter(c, cat, p)...)
	}
	switch {
	case mains == 0:
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityError, Message: "Position must have a main character.", MessageGerman: "Die Position braucht einen Hauptcharakter."})
	case mains > 1:
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityError, Message: "Position must have only one main character.", MessageGerman: "Die Position darf nur einen Hauptcharakter haben."})
	}

	for _, g := range pos.Groups {
		scope := fmt.Sprintf("group:%d", g.ID)
		if strings.TrimSpace(g.Name) == "" && strings.TrimSpace(g.NameGerman) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Group name is required.", MessageGerman: "Die Gruppe braucht einen Namen."})
		}
		groupGerman := g.NameGerman
		if groupGerman == "" {
			groupGerman = g.Name
		}
		soldiers := 0
		for _, unit := range g.SoldierUnits {
			if !pos.CanRecruit(cat, unit) {
				msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: fmt.Sprintf("%s: remove unavailable soldier unit #%d and choose another.", g.Name, unit.ID),
					MessageGerman: fmt.Sprintf("%s: Entferne den nicht verfügbaren Trupp #%d und wähle einen anderen.", groupGerman, unit.ID)})
				continue
			}
			soldiers += unit.Amount
		}
		if soldiers < 5 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: fmt.Sprintf("%s needs at least 5 soldiers across its units (currently %d).", g.Name, soldiers),
				MessageGerman: fmt.Sprintf("%s braucht in allen Trupps zusammen mindestens 5 Soldaten (derzeit %d).", groupGerman, soldiers)})
		}
	}

	for _, b := range pos.Buildings {
		scope := fmt.Sprintf("building:%d", b.ID)
		if strings.TrimSpace(b.Name) == "" && strings.TrimSpace(b.NameGerman) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Building name is required.", MessageGerman: "Das Gebäude braucht einen Namen."})
		}
		if b.BuildingTypeID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Building type is required.", MessageGerman: "Das Gebäude braucht einen Gebäudetyp."})
		}
	}

	for _, h := range pos.Habitations {
		scope := fmt.Sprintf("habitation:%d", h.ID)
		if strings.TrimSpace(h.Name) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Habitation name is required.", MessageGerman: "Die Stadt braucht einen Namen."})
		}
	}

	for _, e := range pos.Estates {
		scope := fmt.Sprintf("estate:%d", e.ID)
		if strings.TrimSpace(e.Name) == "" {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Estate name is required.", MessageGerman: "Das Landgut braucht einen Namen."})
		}
		if e.TillageTypeID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityError, Message: "Estate tillage type is required.", MessageGerman: "Das Landgut braucht eine Art des Anbaus."})
		}
		if e.SpecialProduceID <= 0 {
			msgs = append(msgs, CheckMessage{Scope: scope, Severity: SeverityWarning, Message: "Estate has no special produce selected.", MessageGerman: "Für das Landgut ist kein spezielles Produkt gewählt."})
		}
	}

	maxPts := pos.MaxSetupPoints
	if pos.SetupPointsUsed > maxPts {
		msgs = append(msgs, CheckMessage{
			Scope:    "position",
			Severity: SeverityError,
			Message:  fmt.Sprintf("Setup points used (%.2f) exceed maximum allowed (%.2f).", pos.SetupPointsUsed, maxPts),
			MessageGerman: fmt.Sprintf("Die verwendeten Aufstellungspunkte (%s) übersteigen das Maximum (%s).",
				germanNumber(pos.SetupPointsUsed, 2), germanNumber(maxPts, 2)),
		})
	} else {
		remaining := math.Max(0, maxPts-math.Ceil(pos.SetupPointsUsed*10)/10)
		if remaining >= 1 {
			msgs = append(msgs, CheckMessage{
				Scope:         "position",
				Severity:      SeverityWarning,
				Message:       fmt.Sprintf("%.1f setup points remain unspent.", remaining),
				MessageGerman: germanNumber(remaining, 1) + " Aufstellungspunkte sind noch frei.",
			})
		}
	}

	if len(pos.ReportFormats) == 0 {
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityError, Message: "At least one report file format must be selected.", MessageGerman: "Wähle mindestens ein Berichtsdateiformat."})
	}

	if len(msgs) == 0 {
		msgs = append(msgs, CheckMessage{Scope: "position", Severity: SeverityOK, Message: "Position setup passes all checks.", MessageGerman: "Die Position erfüllt alle Aufstellungsregeln."})
	}
	return msgs
}

// checkCharacter mirrors class.myrCharacter.php::check(). The PHP app
// enforced trait pairs and spell symbol skills when saving them; the port
// checks them here so the rule holds whichever way the data arrived.
func checkCharacter(c CharacterDraft, cat *Catalog, p GamePricing) []CheckMessage {
	var msgs []CheckMessage
	scope := fmt.Sprintf("character:%d", c.ID)
	label := c.DisplayName()
	report := func(severity Severity, en, de string) {
		name, nameGerman := label, label
		if name == "" {
			name, nameGerman = "Unnamed character", "Unbenannter Charakter"
		}
		msgs = append(msgs, CheckMessage{Scope: scope, Severity: severity, Message: name + ": " + en, MessageGerman: nameGerman + ": " + de})
	}

	if label == "" {
		report(SeverityError, "Character must have a name.", "Der Charakter braucht einen Namen.")
	}
	if c.IsMain && c.MonthlyPay != 0 {
		report(SeverityError, "Only followers can receive wages. Save the main character again to clear the wage.",
			"Nur Gefolgsleute erhalten Lohn. Speichere den Hauptcharakter erneut, um den Lohn zu löschen.")
	}
	if c.IsMain && c.Attributes[attributeLoyalty] != cat.RaceStandards[c.RaceID][attributeLoyalty] {
		report(SeverityError, "Save the main character again to restore the race’s standard loyalty.",
			"Speichere den Hauptcharakter erneut, um die Loyalität auf den Standardwert der Rasse zurückzusetzen.")
	}
	if !c.UseFirstName && !c.UseFamilyName && !c.UseAppellation {
		report(SeverityError, "Character must enable at least one name option.", "Mindestens eine Namenseinstellung muss aktiv sein.")
	}
	if (c.UseFirstName && strings.TrimSpace(c.FirstName) == "") ||
		(c.UseFamilyName && strings.TrimSpace(c.FamilyName) == "") ||
		(c.UseAppellation && strings.TrimSpace(c.Appellation) == "") {
		report(SeverityError, "Enabled character name option is blank.", "Eine aktive Namenseinstellung ist leer.")
	}
	if c.RaceID <= 0 {
		report(SeverityError, "Character race is required.", "Der Charakter braucht eine Rasse.")
	}
	if _, ok := findChoice(cat.AgePhases, c.AgePhaseID); !ok {
		report(SeverityError, "Character age phase is required.", "Der Charakter braucht ein Alter.")
	}
	if c.SexID <= 0 {
		report(SeverityError, "Character sex is required.", "Der Charakter braucht ein Geschlecht.")
	} else if c.RaceID > 0 && !hasPair(cat.RaceSexes, c.RaceID, c.SexID) {
		report(SeverityError, "Character sex does not exist for the race.", "Die Rasse kennt das gewählte Geschlecht nicht.")
	}
	if c.CharacterClassID <= 0 {
		report(SeverityError, "Character class is required.", "Der Charakter braucht eine Charakterklasse.")
	}
	if c.PeopleID <= 0 {
		report(SeverityError, "Character people is required.", "Der Charakter braucht ein Volk.")
	} else if c.RaceID > 0 && !hasPair(cat.RacePeoples, c.RaceID, c.PeopleID) {
		report(SeverityError, "Character people does not belong to the race.", "Das Volk passt nicht zur Rasse.")
	}
	if c.SocialClassID <= 0 {
		report(SeverityError, "Character social class is required.", "Der Charakter braucht eine soziale Klasse.")
	} else if c.CharacterClassID > 0 && !hasPair(cat.ClassSocialClasses, c.CharacterClassID, c.SocialClassID) {
		report(SeverityError, "Character social class does not suit the character class.", "Die soziale Klasse ist für die Charakterklasse nicht erlaubt.")
	}
	if c.FaithID <= 0 {
		report(SeverityError, "Character faith is required.", "Der Charakter braucht einen Glauben.")
	}

	if len(c.Skills) == 0 {
		report(SeverityWarning, "Character has no skills.", "Der Charakter hat keine Fertigkeiten.")
	}
	if c.NeedsLiteracy(cat) && !slices.ContainsFunc(c.Skills, func(s CharacterSkill) bool { return s.SkillID == LiteracySkillID && s.Level >= 1 }) {
		report(SeverityError, "A skill requires literacy at level 1 or higher.",
			"Eine Fertigkeit erfordert Lesen und Schreiben auf Stufe 1 oder höher.")
	}
	granted := 0
	grantedSquares := 0.0
	for _, s := range c.Skills {
		if s.GrantedByClassLevel {
			if !c.CanGrantSkill(cat, s.SkillID) {
				skill, _ := findChoice(cat.Skills, s.SkillID)
				report(SeverityError, fmt.Sprintf("The current class cannot grant %s. Save the skill without the grant.", skill.Name),
					fmt.Sprintf("Die aktuelle Klasse kann %s nicht gewähren. Speichere die Fertigkeit ohne Gewährung.", germanName(skill)))
			}
			granted++
			grantedSquares += s.Level * s.Level
		}
	}
	if granted > 2 {
		report(SeverityError, "At most two skills can be granted by the class level.", "Die Klassenstufe gewährt höchstens zwei Fertigkeiten.")
	} else if grantedSquares > 2*c.ClassLevel*c.ClassLevel {
		report(SeverityError, fmt.Sprintf("The skills granted by the class level exceed what class level %.1f grants.", c.ClassLevel),
			"Die gewährten Fertigkeiten übersteigen, was Klassenstufe "+germanNumber(c.ClassLevel, 1)+" gewährt.")
	}

	for _, t := range c.Traits {
		trait, _ := findChoice(cat.Traits, t.TraitID)
		for _, other := range c.Traits {
			if trait.OppositeID != 0 && other.TraitID == trait.OppositeID && t.TraitID < other.TraitID {
				opposite, _ := findChoice(cat.Traits, other.TraitID)
				report(SeverityError, fmt.Sprintf("Character cannot be both %s and %s.", trait.Name, opposite.Name),
					fmt.Sprintf("Der Charakter kann nicht zugleich %s und %s sein.", germanName(trait), germanName(opposite)))
			}
		}
	}

	for _, s := range c.SpellSymbols {
		symbol, _ := findChoice(cat.SpellSymbols, s.SpellSymbolID)
		if !slices.ContainsFunc(c.Skills, func(s CharacterSkill) bool { return s.SkillID == symbol.SkillID }) {
			skill, _ := findChoice(cat.Skills, symbol.SkillID)
			report(SeverityError, fmt.Sprintf("Spell symbol %s needs the skill %s.", symbol.Name, skill.Name),
				fmt.Sprintf("Das Zaubersymbol %s braucht die Fertigkeit %s.", germanName(symbol), germanName(skill)))
		}
	}

	for _, it := range c.Items {
		if it.Amount <= 0 {
			item, _ := findChoice(cat.Items, it.ItemID)
			report(SeverityError, fmt.Sprintf("Item %s needs an amount above zero.", item.Name),
				fmt.Sprintf("Für den Gegenstand %s fehlt eine Mengenangabe.", germanName(item)))
		}
	}

	minimum := p.NonMainCharacterPurchaseMinimum
	if c.IsMain {
		minimum = p.MainCharacterPurchaseMinimum
	}
	if c.SetupCost < minimum {
		report(SeverityError, fmt.Sprintf("Character must cost at least %.2f setup points.", minimum),
			"Der Charakter muss mindestens "+germanNumber(minimum, 2)+" Aufstellungspunkte kosten.")
	}
	if c.Costs.Negative < -p.CharacterNegativePointsLimit {
		report(SeverityError, fmt.Sprintf("Character can give back at most %.2f setup points.", p.CharacterNegativePointsLimit),
			"Der Charakter darf höchstens "+germanNumber(p.CharacterNegativePointsLimit, 2)+" Aufstellungspunkte zurückgeben.")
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
