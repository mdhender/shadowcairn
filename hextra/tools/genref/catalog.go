package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Reference pages from the tfix_* tables that are not about orders or skills:
// ailments, advancements, building types, character traits and special abilities.

// pageRef links to another generated reference page.
func pageRef(name string) string {
	return relref("/handbook/reference/" + name + ".md")
}

// pct writes a fraction as a percentage, to two decimals at most.
func pct(f float64) string {
	return number(math.Round(f*10000)/100) + "%"
}

// effect is one numeric column and how to describe a value that differs from its neutral value.
type effect struct {
	col, label string
	neutral    float64
	format     func(float64) string
}

func times(f float64) string { return "×" + number(f) }

func plus(f float64) string {
	if f < 0 {
		return number(f)
	}
	return "+" + number(f)
}

// effects lists the non-neutral effects of a row, such as "strength ×0.5".
func effects(r row, list []effect) []string {
	var out []string
	for _, e := range list {
		if v := r.num(e.col); v != e.neutral {
			out = append(out, e.label+" "+e.format(v))
		}
	}
	return out
}

// sortByName orders rows by a text column, keeping the table's order for ties.
func sortByName(rows []row, col string) []row {
	out := slices.Clone(rows)
	slices.SortStableFunc(out, func(a, b row) int {
		return cmp.Compare(strings.ToLower(a.str(col)), strings.ToLower(b.str(col)))
	})
	return out
}

// ailmentAttributes are the attributes an ailment multiplies, in the order of the other pages.
var ailmentAttributes = []string{
	"charisma", "intelligence", "supernaturalism", "willpower", "morality",
	"agility", "beauty", "constitution", "quickness", "strength", "perception", "weight",
}

func (src *sources) ailmentsPage() (string, error) {
	ailments, err := src.load("tfix_ailment", "id_ailment", "id_ailment")
	if err != nil {
		return "", err
	}
	var attrs []effect
	for _, a := range ailmentAttributes {
		attrs = append(attrs, effect{"dn_" + a + "_factor", a, 1, times})
	}
	other := []effect{
		{"dn_magic_resist_factor", "magic resistance", 1, times},
		{"dn_spread_rate", "spread rate", 0, number},
		{"dn_rural_population_reduction", "rural population", 0, func(f float64) string { return "−" + pct(f) }},
		{"dn_urban_population_reduction", "urban population", 0, func(f float64) string { return "−" + pct(f) }},
	}

	var b strings.Builder
	frontMatter(&b, "Ailments", 130)
	writeNotes(&b, ailments)
	b.WriteString(`
<!-- source: tfix_ailment; msim_day_begin Apply_Health_And_Fatigue_Loss_By_Ailments (VBA, 2008) -->

This page lists the ailments that characters and soldiers can suffer: diseases, poisoning, lost and crippled limbs, scars, madness and others.
The [characters]({{< relref "/handbook/explanation/characters.md#condition-health-freshness-ailments-and-age" >}}) page explains how they fit with health and ableness.

- Daily losses are the share of health and of freshness an ailment takes each day.
  The 2008 engine works these losses out at the start of each day but never saves them, so in practice ailments did not drain health or freshness.
- Healing by itself is the chance that the ailment ends without treatment.
- Attribute factors multiply the character's attributes while the ailment lasts.
  Factors of 1 are left out.
- An ailment that is part of a worse one, such as a missing hand within a missing arm, names the worse one under "part of".

| Ailment | German | Daily health loss | Daily freshness loss | Heals by itself | Attribute factors | Other effects |
|---|---|---|---|---|---|---|
`)
	for _, r := range ailments.rows {
		if r.id("id_ailment") == 0 {
			continue
		}
		var notes []string
		if r.flag("db_body_zone_actually_missing") {
			notes = append(notes, "body part missing")
		}
		switch {
		case r.flag("db_disables_left_hand") && r.flag("db_disables_right_hand"):
			notes = append(notes, "disables both hands")
		case r.flag("db_disables_left_hand"):
			notes = append(notes, "disables the left hand")
		case r.flag("db_disables_right_hand"):
			notes = append(notes, "disables the right hand")
		}
		if r.flag("db_contagious") {
			notes = append(notes, "contagious")
		}
		if r.flag("db_allow_multiple_applications") {
			notes = append(notes, "can be suffered more than once")
		}
		notes = append(notes, effects(r, other)...)
		if in := r.id("fi_ailment_already_included_by"); in > 0 {
			notes = append(notes, "part of "+ailments.nameOf(in, "ds_ailment_name"))
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s |\n",
			cell(r.str("ds_ailment_name")), cell(r.str("ds_ailment_name_german")),
			pctOrDash(r.num("dn_health_loss")), pctOrDash(r.num("dn_fatigue_reduction")),
			pctOrDash(r.num("dn_self_heal_probability")),
			cell(strings.Join(effects(r, attrs), ", ")), cell(strings.Join(notes, "; ")))
	}
	return b.String(), nil
}

func pctOrDash(f float64) string {
	if f == 0 {
		return "–"
	}
	return pct(f)
}

var advancementEffects = []effect{
	{"dd_numeric_exactness", "numeric exactness", 0, plus},
	{"dn_mining_depth", "mining depth", 0, plus},
	{"dn_administrative_abilities", "administrative abilities", 0, plus},
	{"dn_building_abilities", "building abilities", 0, plus},
	{"dn_scholastic_abilities", "scholastic abilities", 0, plus},
	{"dn_seafaring_abilities", "seafaring abilities", 0, plus},
	{"dn_siege_warfare_abilities", "siege warfare abilities", 0, plus},
	{"dn_land_transport_speed", "land transport speed", 0, plus},
	{"dn_economic_productivity_factor", "economic productivity", 1, times},
	{"dn_agricultural_yield_factor", "agricultural yield", 1, times},
	{"dn_agricultural_workarea_factor", "farmland a worker can work", 1, times},
	{"dn_urban_infrastructure_max_bonus", "maximum urban infrastructure bonus", 0, plus},
	{"dn_rural_infrastructure_max_bonus", "maximum rural infrastructure bonus", 0, plus},
	{"dn_investment_productivity_max_bonus", "maximum investment productivity bonus", 0, plus},
}

func (src *sources) advancementsPage() (string, error) {
	adv, err := src.load("tfix_advancement", "id_advancement", "id_advancement")
	if err != nil {
		return "", err
	}
	items, err := src.load("tkey_item", "id_item", "id_item")
	if err != nil {
		return "", err
	}
	tillage, err := src.load("tfix_tillage_type", "id_tillage_type", "id_tillage_type")
	if err != nil {
		return "", err
	}
	civ, err := src.load("tfix_civilization", "id_civilization", "id_civilization")
	if err != nil {
		return "", err
	}
	links, err := src.db.Query(`SELECT fi_advancement, fi_civilization, db_necessary
		FROM trel_advancement_x_civilization WHERE fi_civilization > 0 ORDER BY fi_civilization`)
	if err != nil {
		return "", err
	}
	defer links.Close()
	civs := map[int64][]string{}
	for links.Next() {
		var a, c int64
		var necessary bool
		if err := links.Scan(&a, &c, &necessary); err != nil {
			return "", err
		}
		name := civ.nameOf(c, "ds_civilization_name")
		if necessary {
			name = "**" + name + "**"
		}
		civs[a] = append(civs[a], name)
	}
	if err := links.Err(); err != nil {
		return "", err
	}

	var b strings.Builder
	frontMatter(&b, "Advancements", 140)
	writeNotes(&b, adv)
	b.WriteString(`
<!-- source: tfix_advancement; trel_advancement_x_civilization; mstd_advancement Has_Advancement and Advancement_Factor_by_People_and_Region (VBA, 2008) -->

This page lists the advancements, the inventions and skills a people can gain, such as iron working or currency.
The [game world]({{< relref "/handbook/explanation/the-game-world.md#peoples-faiths-and-civilizations" >}}) page explains how peoples gain them.

- "Requires" names the advancements the table gives as prerequisites.
  The 2008 engine never checks them.
- "Enables" names the item or kind of farming the advancement makes possible.
- Effects are added up, or multiplied for the effects marked ×, over all the advancements a people and region have.
- Civilizations are the ones the table links the advancement to.
  Every people of a civilization in bold has the advancement; the engine ignores the other links.

{{< callout type="info" >}}
The 2008 data lists **advanced close combat weapons** as its own prerequisite alongside iron working.
The likely prerequisite is **close combat weapons**, just as advanced armor making lists armor making.
This apparent error has no effect because the engine ignores prerequisites.
{{< /callout >}}

| Advancement | German | Requires | Enables | Description and effects | Civilizations |
|---|---|---|---|---|---|
`)
	for _, r := range sortByName(adv.rows, "ds_advancement_name") {
		id := r.id("id_advancement")
		if id == 0 {
			continue
		}
		var req []string
		for _, col := range []string{"fi_prerequisite_advancement", "fi_other_prerequisite_advancement"} {
			if p := r.id(col); p > 0 {
				req = append(req, adv.nameOf(p, "ds_advancement_name"))
			}
		}
		var enables []string
		if i := r.id("fi_item"); i > 0 {
			enables = append(enables, items.nameOf(i, "ds_item_name"))
		}
		if t := r.id("fi_tillage_type"); t > 0 {
			enables = append(enables, tillage.nameOf(t, "ds_tillage_type_name"))
		}
		desc := capitalize(strings.TrimSpace(r.str("dm_explanation_text")))
		if desc != "" && !strings.HasSuffix(desc, ".") {
			desc += "."
		}
		desc = joinNonEmpty(" ", desc, capitalize(strings.Join(effects(r, advancementEffects), ", ")))
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			cell(r.str("ds_advancement_name")), cell(r.str("ds_advancement_name_german")),
			cell(strings.Join(req, ", ")), cell(strings.Join(enables, ", ")), cell(desc),
			strings.Join(civs[id], ", "))
	}
	return b.String(), nil
}

// buildingUses are the building type flags that say what a building offers.
var buildingUses = []struct{ col, label string }{
	{"db_public", "public"},
	{"db_workshop", "workshop"},
	{"db_mine", "mine"},
	{"db_mill", "mill"},
	{"db_bank", "bank"},
	{"db_hospitalization", "hospital"},
	{"db_entertainment", "entertainment"},
	{"db_lodging", "lodging"},
	{"db_serve_intoxicants", "serves drink"},
	{"db_serve_food", "serves food"},
	{"db_knowledge_gain", "knowledge"},
	{"db_religious_practice", "worship"},
	{"db_spell_effect_on_demand", "spells on demand"},
	{"db_miracle_on_demand", "miracles on demand"},
	{"db_water_supply", "water supply"},
}

var buildingNumbers = []effect{
	{"dn_area_of_site", "site area", 0, number},
	{"di_number_of_towers", "towers", 0, number},
	{"di_number_of_docks", "docks", 0, number},
	{"dl_maximum_residents", "residents", 0, number},
	{"dl_maximum_visitors", "visitors", 0, number},
	{"dn_maximum_storage", "storage", 0, number},
	{"dl_workers", "workers", 0, number},
	{"dl_craftsmen", "craftsmen", 0, number},
	{"dl_other_inhabitants", "other inhabitants", 0, number},
	{"dd_gross_earnings", "gross earnings", 0, number},
	{"dd_upkeep_cost", "upkeep", 0, number},
	{"dn_economic_productivity", "economic productivity", 1, times},
	{"dn_morale_bonus", "morale", 0, plus},
	{"dn_loyalty_bonus", "loyalty", 0, plus},
	{"dn_recognition_level", "recognition level", 0, number},
}

func (src *sources) buildingsPage() (string, error) {
	types, err := src.load("tfix_building_type", "id_building_type", "id_building_type")
	if err != nil {
		return "", err
	}
	sites, err := src.load("tfix_building_site", "id_building_site", "id_building_site")
	if err != nil {
		return "", err
	}
	forts, err := src.load("tfix_fortification_type", "id_fortification_type", "id_fortification_type")
	if err != nil {
		return "", err
	}
	adv, err := src.load("tfix_advancement", "id_advancement", "id_advancement")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	frontMatter(&b, "Building Types", 150)
	writeNotes(&b, types)
	b.WriteString(`
<!-- source: tfix_building_type; tfix_building_site; tfix_fortification_type -->

This page lists the building types, from huts and taverns to castles and cathedrals.
The [ownership and location]({{< relref "/handbook/explanation/ownership-and-location.md" >}}) page explains who owns buildings and where they stand.

- The standard price is in shillings.
- Uses say what a building offers its owner or visitors.
- Residents and visitors are the most people the building holds.
- A special site is a place, such as a battlefield or a stone circle, rather than a building.

| Building type | German | Standard price | Uses | Details |
|---|---|---|---|---|
`)
	for _, r := range sortByName(types.rows, "ds_type_name") {
		if r.id("id_building_type") == 0 {
			continue
		}
		var uses []string
		for _, u := range buildingUses {
			if r.flag(u.col) {
				uses = append(uses, u.label)
			}
		}
		var details []string
		if r.flag("db_special_site") {
			details = append(details, "special site")
		}
		if r.flag("db_must_be_coast_or_river") {
			details = append(details, "on a coast or river")
		}
		if s := r.id("fi_default_building_site"); s > 0 {
			details = append(details, "usually "+sites.nameOf(s, "ds_site_description"))
		}
		if g := r.num("dy_number_of_gates"); g != 1 {
			details = append(details, "gates "+number(g))
		}
		details = append(details, effects(r, buildingNumbers)...)
		for _, f := range []struct{ col, label string }{
			{"fi_outer_ward_fortification_type", "outer ward"},
			{"fi_inner_ward_fortification_type", "inner ward"},
			{"fi_keep_fortification_type", "keep"},
		} {
			if id := r.id(f.col); id > 0 {
				details = append(details, f.label+": "+forts.nameOf(id, "ds_fortification_type_name"))
			}
		}
		if r.flag("db_multiple_effect") {
			details = append(details, "effects add up when there are several")
		}
		if a := r.id("fi_advancement_restriction"); a > 0 {
			details = append(details, "needs "+adv.nameOf(a, "ds_advancement_name"))
		}
		price := "–"
		if p := r.num("dd_standard_price"); p > 0 {
			price = number(p)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			cell(r.str("ds_type_name")), cell(r.str("ds_type_name_german")), price,
			cell(strings.Join(uses, ", ")), cell(strings.Join(details, "; ")))
	}
	return b.String(), nil
}

func (src *sources) traitsPage() (string, error) {
	traits, err := src.load("tfix_character_trait", "id_character_trait", "id_character_trait")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	frontMatter(&b, "Character Traits", 160)
	writeNotes(&b, traits)
	b.WriteString(`
<!-- source: tfix_character_trait -->

This page lists the character traits.
Traits come in opposed pairs, and a character can have one side of a pair, mildly or extremely, or neither.
The [characters]({{< relref "/handbook/explanation/characters.md#personality-traits-morality-and-faith" >}}) page explains how the game uses them.

| Trait | German | Opposite | Effects |
|---|---|---|---|
`)
	for _, r := range traits.rows {
		if r.id("id_character_trait") == 0 {
			continue
		}
		effect := capitalize(strings.TrimSpace(r.str("dm_effect_information")))
		if effect != "" && !strings.HasSuffix(effect, ".") {
			effect += "."
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n",
			cell(r.str("ds_character_trait_name")), cell(r.str("ds_character_trait_name_german")),
			cell(traits.nameOf(r.id("fi_opposite_trait"), "ds_character_trait_name")), cell(effect))
	}
	return b.String(), nil
}

func (src *sources) abilitiesPage() (string, error) {
	abilities, err := src.load("tfix_special_ability", "id_special_ability", "id_special_ability")
	if err != nil {
		return "", err
	}
	skills, err := src.load("tfix_skill", "id_skill", "ds_skill_name")
	if err != nil {
		return "", err
	}
	needs := map[int64][]string{}
	for _, s := range skills.rows {
		if a := s.id("fi_special_ability_needed"); a > 0 && s.id("id_skill") > 0 {
			name := s.str("ds_skill_name")
			needs[a] = append(needs[a], fmt.Sprintf("[%s](%s)", name, relref("/handbook/reference/skills.md#"+slugify(name))))
		}
	}

	var b strings.Builder
	frontMatter(&b, "Special Abilities", 170)
	writeNotes(&b, abilities)
	b.WriteString(`
<!-- source: tfix_special_ability; tfix_skill.fi_special_ability_needed -->

This page lists the special abilities, inborn gifts such as second sight or night vision.
A character can have one of their own, from their race or from a mutation.

- "Magical when from" says for which of these sources the table counts the ability as magical.
- The hiding factor is the table's factor for how the ability helps its owner hide.
  Factors of 1 are left out.
- Some [skills](` + pageRef("skills") + `) can only be learned with a particular ability.

| Ability | German | Magical when from | Hiding factor | Needed for |
|---|---|---|---|---|
`)
	for _, r := range abilities.rows {
		id := r.id("id_special_ability")
		if id == 0 {
			continue
		}
		var magical []string
		for _, m := range []struct{ col, label string }{
			{"db_magical_if_by_character", "character"},
			{"db_magical_if_by_race", "race"},
			{"db_magical_if_by_mutation", "mutation"},
		} {
			if r.flag(m.col) {
				magical = append(magical, m.label)
			}
		}
		hide := ""
		if h := r.num("dn_hide_factor"); h != 1 {
			hide = times(h)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			cell(r.str("ds_special_ability_name")), cell(r.str("ds_special_ability_name_german")),
			cmp.Or(strings.Join(magical, ", "), "never"), hide, strings.Join(needs[id], ", "))
	}
	return b.String(), nil
}

// formatRange writes a range of numbers, or one number if they are equal.
func formatRange(lo, hi float64) string {
	lo, hi = round3(lo), round3(hi)
	if lo == hi {
		return number(lo)
	}
	return number(lo) + "–" + number(hi)
}

// round3 rounds to three significant digits, so that legacy float noise does not reach a page.
func round3(f float64) float64 {
	if f == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'g', 3, 64), 64)
	return v
}
