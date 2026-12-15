package main

import "testing"

func TestMapTableName(t *testing.T) {
	cases := map[string]string{
		"tkey_character":                      "characters",
		"tfix_order":                          "orders",
		"tdta_report":                         "reports",
		"tdta_order_to_be_executed":           "scheduled_orders",
		"tfix_setup_soldier_experience_level": "setup_soldier_experience_levels",
		"trel_setup_soldier_experience_level": "setup_soldier_experience_level_rules",
		"tkey_habitation":                     "habitations",
		"tfix_month":                          "months",
		"trel_character_x_skill":              "character_x_skills",
	}
	for legacy, want := range cases {
		if got := mapTableName(legacy); got != want {
			t.Errorf("mapTableName(%q) = %q, want %q", legacy, got, want)
		}
	}
}

func TestMapColumnNames(t *testing.T) {
	cols := []colInfo{
		{Name: "id_character"},
		{Name: "ds_name"},
		{Name: "fi_habitation"},
		{Name: "dm_text"},
		{Name: "dn_age"},
		{Name: "db_alive"},
	}
	m := mapColumnNames(cols, []string{"id_character"}, true)
	want := map[string]string{
		"id_character":  "id",
		"ds_name":       "name",
		"fi_habitation": "habitation_id",
		"dm_text":       "text",
		"dn_age":        "age",
		"db_alive":      "alive",
	}
	for legacy, w := range want {
		if got := m[legacy]; got != w {
			t.Errorf("col %q -> %q, want %q", legacy, got, w)
		}
	}
}
