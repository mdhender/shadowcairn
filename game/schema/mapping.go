// Package schema exposes the generated mapping between legacy SQL Server
// table/column names and the application's SQLite schema.
package schema

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed mapping.json
var mappingJSON []byte

type Mapping struct {
	Tables []Table `json:"tables"`

	byLegacy map[string]*Table
	byName   map[string]*Table
}

type Table struct {
	Legacy      string       `json:"legacy"`
	Name        string       `json:"name"`
	Category    string       `json:"category"` // reference, world, relation, runtime
	Scoped      bool         `json:"scoped"`
	AddedGameID bool         `json:"added_game_id"`
	PrimaryKey  []string     `json:"primary_key"`
	Columns     []Column     `json:"columns"`
	ForeignKeys []ForeignKey `json:"foreign_keys,omitempty"`
}

type Column struct {
	Legacy   string `json:"legacy"`
	Name     string `json:"name"`
	SQLType  string `json:"sql_type"`
	Nullable bool   `json:"nullable"`
}

type ForeignKey struct {
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefTable   string   `json:"ref_table"`
	RefColumns []string `json:"ref_columns"`
}

var (
	once   sync.Once
	loaded *Mapping
)

// Load returns the parsed legacy-to-new schema mapping.
func Load() *Mapping {
	once.Do(func() {
		var m Mapping
		if err := json.Unmarshal(mappingJSON, &m); err != nil {
			panic("game/schema: invalid embedded mapping.json: " + err.Error())
		}
		m.byLegacy = make(map[string]*Table, len(m.Tables))
		m.byName = make(map[string]*Table, len(m.Tables))
		for i := range m.Tables {
			t := &m.Tables[i]
			m.byLegacy[strings.ToLower(t.Legacy)] = t
			m.byName[strings.ToLower(t.Name)] = t
		}
		loaded = &m
	})
	return loaded
}

// ByLegacy looks up a table by its legacy SQL Server name (case-insensitive).
func (m *Mapping) ByLegacy(name string) (*Table, bool) {
	t, ok := m.byLegacy[strings.ToLower(name)]
	return t, ok
}

// ByName looks up a table by its new application name (case-insensitive).
func (m *Mapping) ByName(name string) (*Table, bool) {
	t, ok := m.byName[strings.ToLower(name)]
	return t, ok
}
