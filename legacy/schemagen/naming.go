package main

import (
	"fmt"
	"strings"
)

// tableCategory classifies a legacy table into one of the four migration groups.
type tableCategory string

const (
	catReference tableCategory = "reference" // tfix_*, trel_setup_*
	catWorld     tableCategory = "world"     // tkey_*
	catRelation  tableCategory = "relation"  // trel_* (non-setup)
	catRuntime   tableCategory = "runtime"   // tdta_*
)

func classifyTable(legacy string) tableCategory {
	switch {
	case strings.HasPrefix(legacy, "tfix_"), strings.HasPrefix(legacy, "trel_setup_"):
		return catReference
	case strings.HasPrefix(legacy, "tkey_"):
		return catWorld
	case strings.HasPrefix(legacy, "trel_"):
		return catRelation
	default:
		return catRuntime
	}
}

func needsGameID(cat tableCategory) bool {
	return cat != catReference
}

// explicitTableNames resolves prefix-stripping collisions and awkward plurals.
var explicitTableNames = map[string]string{
	"tfix_setup_soldier_experience_level": "setup_soldier_experience_levels",
	"trel_setup_soldier_experience_level": "setup_soldier_experience_level_rules",
	"tdta_order_to_be_executed":           "scheduled_orders",
	"tkey_people":                         "peoples",
	"tfix_people_x_faith":                 "people_x_faiths",
	"tfix_status":                         "statuses",
	"tdta_autosimulation":                 "autosimulations",
}

// mapTableName converts a legacy SQL Server table name to a plain snake_case plural name.
func mapTableName(legacy string) string {
	lower := strings.ToLower(legacy)
	if name, ok := explicitTableNames[lower]; ok {
		return name
	}
	base := lower
	for _, p := range []string{"tfix_", "tkey_", "trel_", "tdta_"} {
		if strings.HasPrefix(base, p) {
			base = strings.TrimPrefix(base, p)
			break
		}
	}
	return pluralize(base)
}

func pluralize(s string) string {
	if s == "" {
		return s
	}
	parts := strings.Split(s, "_")
	last := parts[len(parts)-1]
	switch {
	case last == "status":
		last = "statuses"
	case last == "class":
		last = "classes"
	case last == "bonus":
		last = "bonuses"
	case last == "series" || last == "species" || last == "news" || last == "data" || last == "equipment" || last == "money" || last == "info" || last == "media" || last == "stuff" || last == "wildlife" || last == "weather" || last == "faith" || last == "justice" || last == "magic" || last == "food" || last == "karma" || last == "armor" || last == "armour":
		// uncountable or already plural-like; keep as-is unless we want consistent plural
		if !strings.HasSuffix(last, "s") {
			last += "s"
		}
	case strings.HasSuffix(last, "s") || strings.HasSuffix(last, "x") || strings.HasSuffix(last, "z") || strings.HasSuffix(last, "ch") || strings.HasSuffix(last, "sh"):
		if !strings.HasSuffix(last, "s") {
			last += "es"
		}
	case strings.HasSuffix(last, "y") && len(last) > 1 && !isVowel(last[len(last)-2]):
		last = last[:len(last)-1] + "ies"
	default:
		last += "s"
	}
	parts[len(parts)-1] = last
	return strings.Join(parts, "_")
}

func isVowel(b byte) bool {
	return b == 'a' || b == 'e' || b == 'i' || b == 'o' || b == 'u'
}

// mapColumnNames converts all legacy column names in a table to plain snake_case
// names, avoiding intra-table collisions and respecting reserved "game_id".
func mapColumnNames(cols []colInfo, pkCols []string, addGameID bool) map[string]string {
	pkSet := make(map[string]bool, len(pkCols))
	for _, c := range pkCols {
		pkSet[strings.ToLower(c)] = true
	}
	singlePK := len(pkCols) == 1

	used := make(map[string]bool, len(cols)+1)
	if addGameID {
		used["game_id"] = true
	}

	out := make(map[string]string, len(cols))
	for _, col := range cols {
		lower := strings.ToLower(col.Name)
		cand := mapSingleColumn(lower, singlePK && pkSet[lower])
		if lower == "fi_game" {
			cand = "game_id"
			out[col.Name] = cand
			used[cand] = true
			continue
		}
		if used[cand] {
			// Fall back to keeping the legacy prefix (lowercased) to guarantee uniqueness.
			cand = lower
			for used[cand] {
				cand = fmt.Sprintf("%s_col", cand)
			}
		}
		used[cand] = true
		out[col.Name] = cand
	}
	return out
}

func mapSingleColumn(lower string, isSinglePK bool) string {
	switch {
	case strings.HasPrefix(lower, "id_"):
		if isSinglePK {
			return "id"
		}
		return strings.TrimPrefix(lower, "id_") + "_id"
	case strings.HasPrefix(lower, "fi_"):
		base := strings.TrimPrefix(lower, "fi_")
		if strings.HasSuffix(base, "_id") {
			return base
		}
		return base + "_id"
	case strings.HasPrefix(lower, "cf_"):
		return strings.TrimPrefix(lower, "cf_")
	}
	for _, p := range []string{"dn_", "db_", "ds_", "dl_", "dd_", "di_", "dm_", "dy_", "dt_", "do_", "dh_"} {
		if strings.HasPrefix(lower, p) {
			return strings.TrimPrefix(lower, p)
		}
	}
	return lower
}
