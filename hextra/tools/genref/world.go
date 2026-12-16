package main

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Reference pages from the tkey_* tables, which hold the game world's own
// data: races, soldier types, items, languages and titles.

// raceAttributes are the race columns shown as attributes, in the skills page's order, then life.
var raceAttributes = append(slices.Clone(attributes), "life")

func (src *sources) racesPage() (string, error) {
	races, err := src.load("tkey_race", "id_race", "id_race")
	if err != nil {
		return "", err
	}
	var peoples, monsters []row
	for _, r := range sortByName(races.rows, "ds_race_name") {
		switch {
		case r.id("id_race") == 0:
		case r.flag("db_monster_type"):
			monsters = append(monsters, r)
		default:
			peoples = append(peoples, r)
		}
	}

	var b strings.Builder
	frontMatter(&b, "Races", 180)
	writeNotes(&b, races)
	b.WriteString(`
<!-- source: tkey_race -->

This page lists the races of the 2008 game world: first the races that peoples, animals and other beings belong to, then the monster races.
In game terms a monster is a character of a monster race, as the [characters]({{< relref "/handbook/explanation/characters.md" >}}) page explains.

## Races

Size and weight are a typical adult's; weight is in kilograms.
Life span and maturity are in years.

| Race | German | Plural | Size | Weight | Life span | Maturity | Traits |
|---|---|---|---|---|---|---|---|
`)
	for _, r := range peoples {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s |\n",
			cell(r.str("ds_race_name")), cell(r.str("ds_race_name_german")), cell(r.str("ds_race_name_plural")),
			number(r.num("dn_size")), number(round3(r.num("dn_weight"))), number(r.num("dn_life_span")),
			number(r.num("dn_maturity_age")), cell(strings.Join(raceTraits(r), ", ")))
	}

	b.WriteString(`
### Attributes

These are each race's standard attributes, from which a character's own attributes are set.
<!-- source: tkey_race dn_* attribute columns; mysticora.com character.html (reports show values that differ from the race's) -->

`)
	b.WriteString("| Race |")
	for _, a := range raceAttributes {
		b.WriteString(" " + capitalize(a) + " |")
	}
	b.WriteString("\n|---|" + strings.Repeat("---|", len(raceAttributes)) + "\n")
	for _, r := range peoples {
		b.WriteString("| " + cell(r.str("ds_race_name")) + " |")
		for _, a := range raceAttributes {
			b.WriteString(" " + number(round3(r.num("dn_"+a))) + " |")
		}
		b.WriteString("\n")
	}

	b.WriteString(`
## Monsters

| Monster | German | Plural | Size | Life span | Traits |
|---|---|---|---|---|---|
`)
	for _, r := range monsters {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			cell(r.str("ds_race_name")), cell(r.str("ds_race_name_german")), cell(r.str("ds_race_name_plural")),
			number(r.num("dn_size")), number(r.num("dn_life_span")), cell(strings.Join(raceTraits(r), ", ")))
	}
	return b.String(), nil
}

func plural(n float64, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func raceTraits(r row) []string {
	var out []string
	for _, f := range []struct{ col, label string }{
		{"db_magical", "magical"},
		{"db_artificial", "artificial"},
		{"db_nocturnal", "nocturnal"},
		{"db_drown", "cannot swim"},
	} {
		if r.flag(f.col) {
			out = append(out, f.label)
		}
	}
	if !r.flag("db_cross_river") {
		out = append(out, "cannot cross rivers")
	}
	if !r.flag("db_sexes") {
		out = append(out, "no sexes")
	}
	return out
}

func (src *sources) soldierTypesPage() (string, error) {
	types, err := src.load("tkey_soldier_type", "id_soldier_type", "id_soldier_type")
	if err != nil {
		return "", err
	}
	tables := map[string]*table{}
	for _, t := range []struct{ name, key string }{
		{"tfix_soldier_type_category", "id_soldier_type_category"},
		{"tfix_soldier_experience_level", "id_soldier_experience_level"},
		{"tfix_civilization", "id_civilization"},
		{"tfix_advancement", "id_advancement"},
		{"tkey_race", "id_race"},
		{"tkey_mutation", "id_mutation"},
		{"tkey_people", "id_people"},
		{"tkey_item", "id_item"},
	} {
		if tables[t.name], err = src.load(t.name, t.key, t.key); err != nil {
			return "", err
		}
	}
	cats, items := tables["tfix_soldier_type_category"], tables["tkey_item"]

	var b strings.Builder
	frontMatter(&b, "Soldier Types", 190)
	writeNotes(&b, types)
	b.WriteString(`
<!-- source: tkey_soldier_type; tfix_soldier_type_category -->

This page lists the soldier types of the 2008 game world, grouped by category.
The [armies and war]({{< relref "/handbook/explanation/armies-and-war.md#soldier-types" >}}) page explains soldiers, soldier units and their categories.

- Race and people say who the soldiers are, and which people can raise them.
- Equipment is the weapons and mount each soldier carries.
- Ferocity, discipline, endurance and loyalty are ratings on which most soldier types have 3.
- Daily pay is in shillings per soldier.

<!-- source: tkey_soldier_type 6507–6511, 7002 and 11000; tkey_item; tfix_weapon_type; tkey_mutation; msim_character_actions_training and mstd_item_and_possession_list (VBA) -->

{{< callout type="info" >}}
The category tables show the items the 2008 engine looked up, including test items and gems.
Seven soldier types appear to use weapon type numbers where the engine expects item numbers.
For example, item 21 is semiprecious gems, while weapon type 21 is a crossbow.
The Schreckenskaarst skeletons also have the mutation “test mutant” where other skeletons have “skeleton”.
{{< /callout >}}

{{% details title="Likely intended equipment for the seven soldier types" %}}

| Soldier type | Equipment inferred from weapon types |
|---|---|
| North Dwarven axefighters | dwarven war axe, dwarven war hammer |
| North Dwarven crossbowmen | dwarven war axe, crossbow |
| rocksmashers | dwarven great axe, dwarven war axe, hand axe |
| dragonslayers | dragonpike, dwarven great hammer, hand axe |
| battle engineers | hand axe, bardiche |
| Heinzchen Militia | knife, heinzchen-bow |
| Schreckenskaarst skeletons | broad axe |

The 2008 game lists the dragonpike and heinzchen-bow as weapon types but has no corresponding items.

{{% /details %}}

`)
	byCat := map[int64][]row{}
	for _, r := range sortByName(types.rows, "ds_soldier_type_name") {
		if r.id("id_soldier_type") == 0 || strings.HasPrefix(r.str("ds_soldier_type_name"), "test ") {
			continue
		}
		byCat[r.id("fi_soldier_type_category")] = append(byCat[r.id("fi_soldier_type_category")], r)
	}
	for _, c := range cats.rows {
		rows := byCat[c.id("id_soldier_type_category")]
		if len(rows) == 0 {
			continue
		}
		name := c.str("ds_category_name")
		if c.id("id_soldier_type_category") == 0 {
			name = "without a category"
		}
		fmt.Fprintf(&b, "## %s\n\n", capitalize(name))
		b.WriteString("| Soldier type | German | Race and people | Equipment | Ferocity | Discipline | Endurance | Loyalty | Daily pay | Notes |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|---|---|\n")
		for _, r := range rows {
			who := tables["tkey_race"].nameOf(r.id("fi_race"), "ds_race_name")
			if m := r.id("fi_mutation"); m > 0 {
				who += " (" + tables["tkey_mutation"].nameOf(m, "ds_mutation_name") + ")"
			}
			if p := r.id("fi_people_restriction"); p > 0 {
				who += ", " + tables["tkey_people"].nameOf(p, "ds_people_name")
			}
			var gear []string
			for _, col := range []string{"fi_clinch_weapon", "fi_melee_weapon", "fi_secondary_melee_weapon", "fi_ranged_weapon", "fi_mount"} {
				if id := r.id(col); id > 0 {
					gear = append(gear, items.nameOf(id, "ds_item_name"))
				}
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s | %s | %s |\n",
				cell(r.str("ds_soldier_type_name")), cell(r.str("ds_soldier_type_name_german")), cell(who),
				cell(strings.Join(gear, ", ")), number(r.num("dn_ferocity")), number(r.num("dn_discipline")),
				number(r.num("dn_endurance")), number(r.num("dn_loyalty")), number(r.num("dn_standard_daily_pay")),
				cell(strings.Join(soldierNotes(r, tables), "; ")))
		}
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}

func soldierNotes(r row, tables map[string]*table) []string {
	var out []string
	if x := r.id("dn_starting_experience_level"); x != 1 {
		out = append(out, "starts "+tables["tfix_soldier_experience_level"].nameOf(x, "ds_soldier_experience_level_name"))
	}
	if c := r.id("fi_civilization_restriction"); c > 0 {
		out = append(out, tables["tfix_civilization"].nameOf(c, "ds_civilization_name")+" peoples only")
	}
	if a := r.id("fi_advancement_restriction"); a > 0 {
		out = append(out, "needs "+tables["tfix_advancement"].nameOf(a, "ds_advancement_name"))
	}
	if r.flag("db_levy_possible") {
		out = append(out, "can be levied")
	}
	for _, f := range []struct{ col, label string }{
		{"db_prefer_charge", "prefers to charge"},
		{"db_prefer_distant_attacks", "prefers to fight at a distance"},
		{"db_prefer_fight_mounted", "prefers to fight mounted"},
	} {
		if r.flag(f.col) {
			out = append(out, f.label)
		}
	}
	if s := r.num("di_foot_speed_bonus"); s != 0 {
		out = append(out, "foot speed "+plus(s))
	}
	if s := r.num("di_mounted_speed_bonus"); s != 0 {
		out = append(out, "mounted speed "+plus(s))
	}
	return out
}

// item is one line of the items page: an item, or one item in all its sizes.
type item struct {
	Name, German       string
	Section            int
	PriceLo, PriceHi   float64
	WeightLo, WeightHi float64
	SizeLo, SizeHi     int
	Notes              string
}

// Sections of the items page, in page order.
const (
	sectionMoney = iota
	sectionTradeGoods
	sectionWeapons
	sectionArmor
	sectionAnimals
	sectionShips
	sectionMagical
	sectionOther
)

var itemSections = []string{"Money", "Trade goods", "Weapons", "Armor and clothing", "Animals and vehicles", "Ships", "Magical items", "Other items"}

// sized matches an item made in many sizes, such as "mail hauberk (size 22) of dwarven steel".
var sized = regexp.MustCompile(`^(.*?) ?\((?:size|Größe) (\d+)\)(.*)$`)

// placeholder matches the database's test and placeholder items.
var placeholder = regexp.MustCompile(`^(magic )?test item\d*$|^magic (armor|weapon|item|potion) \d+$`)

// collapseSizes merges the items of one section that differ only in size,
// and items that share a name, into one line with ranges.
func collapseSizes(in []item) []item {
	var out []item
	index := map[string]int{}
	for _, it := range in {
		if m := sized.FindStringSubmatch(it.Name); m != nil {
			it.Name = strings.TrimSpace(m[1] + m[3])
			it.SizeLo, _ = strconv.Atoi(m[2])
			it.SizeHi = it.SizeLo
		}
		if m := sized.FindStringSubmatch(it.German); m != nil {
			it.German = strings.TrimSpace(m[1] + m[3])
		}
		key := fmt.Sprint(it.Section, "\x00", it.Name)
		i, seen := index[key]
		if !seen {
			index[key] = len(out)
			out = append(out, it)
			continue
		}
		o := &out[i]
		o.German = cmp.Or(o.German, it.German)
		o.Notes = cmp.Or(o.Notes, it.Notes)
		o.PriceLo, o.PriceHi = min(o.PriceLo, it.PriceLo), max(o.PriceHi, it.PriceHi)
		o.WeightLo, o.WeightHi = min(o.WeightLo, it.WeightLo), max(o.WeightHi, it.WeightHi)
		if it.SizeLo > 0 {
			if o.SizeLo == 0 || it.SizeLo < o.SizeLo {
				o.SizeLo = it.SizeLo
			}
			o.SizeHi = max(o.SizeHi, it.SizeHi)
		}
	}
	return out
}

var supplyCategories = []struct{ col, label string }{
	{"db_arms_good", "arms"},
	{"db_food_good", "food"},
	{"db_manufactured_good", "manufactured goods"},
	{"db_raw_material", "raw materials"},
	{"db_luxury_good", "luxury goods"},
}

func itemSection(r row) int {
	switch {
	case r.flag("db_money"):
		return sectionMoney
	case r.id("fi_ship_type") > 0:
		return sectionShips
	case r.flag("db_animal") || r.id("fi_travel_mode") > 0:
		return sectionAnimals
	case r.id("fi_weapon_type") > 0:
		return sectionWeapons
	case r.id("fi_armor_protection_type") > 0:
		return sectionArmor
	}
	for _, s := range supplyCategories {
		if r.flag(s.col) {
			return sectionTradeGoods
		}
	}
	if r.flag("db_magical") {
		return sectionMagical
	}
	return sectionOther
}

func (src *sources) itemsPage() (string, error) {
	items, err := src.load("tkey_item", "id_item", "id_item")
	if err != nil {
		return "", err
	}
	weapons, err := src.load("tfix_weapon_type", "id_weapon_type", "id_weapon_type")
	if err != nil {
		return "", err
	}
	skills, err := src.load("tfix_skill", "id_skill", "id_skill")
	if err != nil {
		return "", err
	}

	var list []item
	for _, r := range items.rows {
		name := r.str("ds_item_name")
		if r.id("id_item") == 0 || r.flag("db_unique") || placeholder.MatchString(name) {
			continue
		}
		it := item{
			Name: name, German: r.str("ds_item_name_german"), Section: itemSection(r),
			PriceLo: r.num("dn_price"), PriceHi: r.num("dn_price"),
			WeightLo: r.num("dn_weight"), WeightHi: r.num("dn_weight"),
		}
		var notes []string
		if r.flag("db_magical") && it.Section != sectionMagical {
			notes = append(notes, "magical")
		}
		if w := weapons.get(r.id("fi_weapon_type")); w != nil && it.Section == sectionWeapons {
			if s := w.id("fi_skill"); s > 0 {
				notes = append(notes, "skill: "+skills.nameOf(s, "ds_skill_name"))
			}
			if h := w.num("dl_hands"); h > 0 {
				notes = append(notes, "hands: "+number(h))
			}
		}
		var supply []string
		for _, s := range supplyCategories {
			if r.flag(s.col) {
				supply = append(supply, s.label)
			}
		}
		if len(supply) > 0 {
			notes = append(notes, "supply: "+strings.Join(supply, ", "))
		}
		if v := r.num("dn_money_value"); r.flag("db_money") && v > 0 {
			notes = append(notes, "worth "+number(v)+" "+plural(v, "shilling", "shillings"))
			it.PriceLo, it.PriceHi = 0, 0 // money is worth its value, not a price
		}
		it.Notes = strings.Join(notes, "; ")
		list = append(list, it)
	}
	list = collapseSizes(list)
	slices.SortStableFunc(list, func(a, b item) int {
		return cmp.Or(cmp.Compare(a.Section, b.Section), cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)))
	})

	var b strings.Builder
	frontMatter(&b, "Items", 200)
	writeNotes(&b, items)
	b.WriteString(`
<!-- source: tkey_item; tfix_weapon_type -->

This page lists the items of the 2008 game world, grouped by kind.
It leaves out the one-of-a-kind items of game 10's world, and the database's test items.
The [economy]({{< relref "/handbook/explanation/economy.md" >}}) page explains supply categories, prices and money.

- The price is the standard price in shillings; market prices move around it.
- Weight is in kilograms.
- Armor and clothing come in sizes that fit the wearer, and their price and weight grow with the size.
  Such an item is listed once, with the range of its sizes, prices and weights.
- Supply says to which of the economy's supply categories a trade good counts.
`)
	section := -1
	for _, it := range list {
		if it.Section != section {
			section = it.Section
			fmt.Fprintf(&b, "\n## %s\n\n| Item | German | Price | Weight | Notes |\n|---|---|---|---|---|\n", itemSections[section])
		}
		notes := it.Notes
		if it.SizeLo > 0 {
			notes = joinNonEmpty("; ", "sizes "+formatRange(float64(it.SizeLo), float64(it.SizeHi)), notes)
		}
		price := "–"
		if it.PriceHi > 0 {
			price = formatRange(it.PriceLo, it.PriceHi)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			cell(it.Name), cell(it.German), price, formatRange(it.WeightLo, it.WeightHi), cell(notes))
	}
	return b.String(), nil
}

func (src *sources) languagesPage() (string, error) {
	langs, err := src.load("tkey_language", "id_language", "id_language")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	frontMatter(&b, "Languages", 210)
	writeNotes(&b, langs)
	b.WriteString(`
<!-- source: tkey_language -->

This page lists the languages of the 2008 game world.
Every people speaks a language, and characters can learn others, as the [hire and train]({{< relref "/guide/how-to/hire-and-train.md" >}}) guide shows.

- An ancient language is no longer spoken by any people.
- "Modeled on" names the real-world language the game language is based on, where the table gives one.
- The words for "of" and "commander" are the ones the game uses when it makes up names and ranks in that language.

| Language | German | Ancient | Modeled on | "of" | "commander" |
|---|---|---|---|---|---|
`)
	for _, r := range sortByName(langs.rows, "ds_language_name") {
		if r.id("id_language") == 0 {
			continue
		}
		ancient := ""
		if r.flag("db_ancient") {
			ancient = "yes"
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			cell(r.str("ds_language_name")), cell(r.str("ds_language_name_german")), ancient,
			cell(r.str("ds_real_world_equivalent")), cell(r.str("ds_of_word")), cell(r.str("ds_commander_word")))
	}
	return b.String(), nil
}

func (src *sources) titlesPage() (string, error) {
	titles, err := src.load("tkey_title", "id_title", "id_title")
	if err != nil {
		return "", err
	}
	types, err := src.load("tfix_title_type", "id_title_type", "id_title_type")
	if err != nil {
		return "", err
	}
	peoples, err := src.load("tkey_people", "id_people", "id_people")
	if err != nil {
		return "", err
	}
	races, err := src.load("tkey_race", "id_race", "id_race")
	if err != nil {
		return "", err
	}
	sexes, err := src.load("tfix_sex", "id_sex", "id_sex")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	frontMatter(&b, "Titles", 220)
	writeNotes(&b, titles)
	b.WriteString(`
<!-- source: tkey_title where db_prototype; tfix_title_type -->

This page lists the model titles of the 2008 game world, grouped by type.
A title held in the game, such as the barony of one estate, is made from one of these models.
The [ownership and location]({{< relref "/handbook/explanation/ownership-and-location.md#land-and-titles" >}}) page explains what titles do.

- The short form is what the game writes before or after the holder's name.
- Prestige and power are what holding the title adds to its holder's standing.
- "Only for" names the people, race or sex a title is limited to.

`)
	byType := map[int64][]row{}
	for _, r := range sortByName(titles.rows, "ds_full_title_name") {
		if r.flag("db_prototype") {
			byType[r.id("fi_title_type")] = append(byType[r.id("fi_title_type")], r)
		}
	}
	for _, t := range types.rows {
		rows := byType[t.id("id_title_type")]
		if len(rows) == 0 {
			continue
		}
		name := t.str("ds_type_description")
		if t.id("id_title_type") == 0 {
			name = "without a type"
		}
		fmt.Fprintf(&b, "## %s\n\n", capitalize(name))
		b.WriteString("| Title | Female title | Short form | Prestige | Power | Hereditary | Only for |\n|---|---|---|---|---|---|---|\n")
		last := ""
		for _, r := range rows {
			short := joinNonEmpty(" / ", r.str("ds_append"), r.str("ds_append_female"))
			if r.str("ds_append") == r.str("ds_append_female") {
				short = r.str("ds_append")
			}
			if short != "" {
				if r.flag("db_prefix") {
					short += " (before the name)"
				} else {
					short += " (after the name)"
				}
			}
			var only []string
			if p := r.id("fi_people_restriction"); p > 0 {
				only = append(only, peoples.nameOf(p, "ds_people_name"))
			}
			if x := r.id("fi_race_restriction"); x > 0 {
				only = append(only, races.nameOf(x, "ds_race_name_plural"))
			}
			if s := r.id("fi_sex_restriction"); s > 0 {
				only = append(only, sexes.nameOf(s, "ds_sex"))
			}
			line := fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s |\n",
				cell(r.str("ds_full_title_name")), cell(r.str("ds_full_title_name_female")), cell(short),
				number(r.num("dl_prestige_gained")), number(r.num("dl_power_gained")),
				yesNo(r.flag("db_hereditary")), cell(strings.Join(only, ", ")))
			if line != last { // models made for different modules are often identical
				b.WriteString(line)
			}
			last = line
		}
		b.WriteString("\n")
	}
	return strings.TrimSuffix(b.String(), "\n"), nil
}
