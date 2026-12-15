// Command schemagen reads legacy_columns, legacy_indexes, and legacy_foreign_keys
// from a bakdump SQLite export and generates Laravel for Go migrations plus the
// embedded legacy-to-new schema mapping in game/schema/mapping.json.
//
//	go run ./legacy/schemagen data/myr_nm_2008.sqlite
package main

import (
	"bytes"
	"cmp"
	"database/sql"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"slices"
	"strings"

	_ "modernc.org/sqlite"
)

type colInfo struct {
	Name     string
	ColID    int
	SQLType  string
	Length   int
	Prec     int
	Scale    int
	Nullable bool
}

type idxInfo struct {
	Name      string
	IndID     int
	Primary   bool
	Unique    bool
	Clustered bool
	Columns   []string
}

type fkInfo struct {
	Name       string
	Columns    []string
	RefTable   string
	RefColumns []string
}

type tableSpec struct {
	LegacyName  string
	NewName     string
	Category    tableCategory
	Scoped      bool // true for world/relation/runtime tables carrying game_id
	AddedGameID bool // true when game_id was synthesized (no legacy fi_game)
	Columns     []colInfo
	ColMap      map[string]string // legacy -> new
	Indexes     []idxInfo
	ForeignKeys []fkInfo
}

// MappingFile is written to game/schema/mapping.json for seeders, importers, and porting.
type MappingFile struct {
	Tables []TableMapping `json:"tables"`
}

type TableMapping struct {
	Legacy      string            `json:"legacy"`
	Name        string            `json:"name"`
	Category    string            `json:"category"`
	Scoped      bool              `json:"scoped"`
	AddedGameID bool              `json:"added_game_id"`
	PrimaryKey  []string          `json:"primary_key"`
	Columns     []ColumnMapping   `json:"columns"`
	ForeignKeys []ForeignKeyEntry `json:"foreign_keys,omitempty"`
}

type ColumnMapping struct {
	Legacy   string `json:"legacy"`
	Name     string `json:"name"`
	SQLType  string `json:"sql_type"`
	Nullable bool   `json:"nullable"`
}

type ForeignKeyEntry struct {
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefTable   string   `json:"ref_table"`
	RefColumns []string `json:"ref_columns"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: schemagen EXPORT.sqlite")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "schemagen:", err)
		os.Exit(1)
	}
}

func run(exportPath string) error {
	db, err := sql.Open("sqlite", exportPath+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()

	specs, err := loadSpecs(db)
	if err != nil {
		return err
	}

	// Verify zero table name collisions.
	seenTables := make(map[string]string, len(specs))
	for _, s := range specs {
		if prev, dup := seenTables[s.NewName]; dup {
			return fmt.Errorf("table name collision: %s and %s both map to %s", prev, s.LegacyName, s.NewName)
		}
		seenTables[s.NewName] = s.LegacyName
	}

	groups := []struct {
		cat      tableCategory
		file     string
		funcName string
	}{
		{catReference, "database/migrations/2026_12_15_000001_create_reference_tables.go", "createReferenceTables"},
		{catWorld, "database/migrations/2026_12_15_000002_create_world_tables.go", "createWorldTables"},
		{catRelation, "database/migrations/2026_12_15_000003_create_relation_tables.go", "createRelationTables"},
		{catRuntime, "database/migrations/2026_12_15_000004_create_runtime_tables.go", "createRuntimeTables"},
	}

	for _, g := range groups {
		var subset []*tableSpec
		for _, s := range specs {
			if s.Category == g.cat {
				subset = append(subset, s)
			}
		}
		src, err := renderMigration(g.funcName, subset)
		if err != nil {
			return fmt.Errorf("rendering %s: %w", g.file, err)
		}
		if err := os.WriteFile(g.file, src, 0644); err != nil {
			return err
		}
		fmt.Printf("wrote %s (%d tables)\n", g.file, len(subset))
	}

	mapping := buildMapping(specs)
	if err := os.MkdirAll("game/schema", 0755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(mapping, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	mapPath := filepath.Join("game", "schema", "mapping.json")
	if err := os.WriteFile(mapPath, raw, 0644); err != nil {
		return err
	}
	fmt.Printf("wrote %s (%d tables)\n", mapPath, len(mapping.Tables))
	return nil
}

func loadSpecs(db *sql.DB) ([]*tableSpec, error) {
	colRows, err := db.Query(`SELECT table_name, column_name, colid, sql_type, length, prec, scale, nullable
		FROM legacy_columns
		WHERE table_name != 'dtproperties'
		ORDER BY table_name, colid`)
	if err != nil {
		return nil, err
	}
	defer colRows.Close()

	byTable := make(map[string]*tableSpec)
	var order []string
	for colRows.Next() {
		var tbl string
		var c colInfo
		var nullable int
		if err := colRows.Scan(&tbl, &c.Name, &c.ColID, &c.SQLType, &c.Length, &c.Prec, &c.Scale, &nullable); err != nil {
			return nil, err
		}
		c.Nullable = nullable != 0
		s, ok := byTable[tbl]
		if !ok {
			cat := classifyTable(tbl)
			s = &tableSpec{
				LegacyName: tbl,
				NewName:    mapTableName(tbl),
				Category:   cat,
				Scoped:     needsGameID(cat),
			}
			byTable[tbl] = s
			order = append(order, tbl)
		}
		s.Columns = append(s.Columns, c)
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	idxRows, err := db.Query(`SELECT table_name, index_name, indid, is_primary, is_unique, is_clustered, column_name
		FROM legacy_indexes
		WHERE table_name != 'dtproperties'
		ORDER BY table_name, is_primary DESC, indid, key_pos`)
	if err != nil {
		return nil, err
	}
	defer idxRows.Close()

	idxMap := make(map[string]map[string]*idxInfo)
	for idxRows.Next() {
		var tbl, idxName, colName string
		var indid, isPK, isUniq, isClust int
		if err := idxRows.Scan(&tbl, &idxName, &indid, &isPK, &isUniq, &isClust, &colName); err != nil {
			return nil, err
		}
		s, ok := byTable[tbl]
		if !ok {
			continue
		}
		tm := idxMap[tbl]
		if tm == nil {
			tm = make(map[string]*idxInfo)
			idxMap[tbl] = tm
		}
		info, ok := tm[idxName]
		if !ok {
			s.Indexes = append(s.Indexes, idxInfo{
				Name:      idxName,
				IndID:     indid,
				Primary:   isPK != 0,
				Unique:    isUniq != 0,
				Clustered: isClust != 0,
			})
			info = &s.Indexes[len(s.Indexes)-1]
			tm[idxName] = info
		}
		info.Columns = append(info.Columns, colName)
	}
	if err := idxRows.Err(); err != nil {
		return nil, err
	}

	fkRows, err := db.Query(`SELECT table_name, fk_name, column_name, ref_table, ref_column
		FROM legacy_foreign_keys
		WHERE table_name != 'dtproperties' AND ref_table != 'dtproperties'
		ORDER BY table_name, fk_name, key_pos`)
	if err != nil {
		return nil, err
	}
	defer fkRows.Close()

	fkMap := make(map[string]map[string]*fkInfo)
	for fkRows.Next() {
		var tbl, fkName, colName, refTbl, refCol string
		if err := fkRows.Scan(&tbl, &fkName, &colName, &refTbl, &refCol); err != nil {
			return nil, err
		}
		s, ok := byTable[tbl]
		if !ok {
			continue
		}
		tm := fkMap[tbl]
		if tm == nil {
			tm = make(map[string]*fkInfo)
			fkMap[tbl] = tm
		}
		info, ok := tm[fkName]
		if !ok {
			s.ForeignKeys = append(s.ForeignKeys, fkInfo{
				Name:     fkName,
				RefTable: refTbl,
			})
			info = &s.ForeignKeys[len(s.ForeignKeys)-1]
			tm[fkName] = info
		}
		info.Columns = append(info.Columns, colName)
		info.RefColumns = append(info.RefColumns, refCol)
	}
	if err := fkRows.Err(); err != nil {
		return nil, err
	}

	slices.Sort(order)
	specs := make([]*tableSpec, 0, len(order))
	for _, tbl := range order {
		s := byTable[tbl]
		var pkCols []string
		for _, idx := range s.Indexes {
			if idx.Primary {
				pkCols = idx.Columns
				break
			}
		}
		hasLegacyGame := false
		for _, c := range s.Columns {
			if strings.EqualFold(c.Name, "fi_game") {
				hasLegacyGame = true
				break
			}
		}
		s.AddedGameID = s.Scoped && !hasLegacyGame
		s.ColMap = mapColumnNames(s.Columns, pkCols, s.AddedGameID)
		specs = append(specs, s)
	}
	slices.SortFunc(specs, func(a, b *tableSpec) int { return cmp.Compare(a.NewName, b.NewName) })
	return specs, nil
}

func renderMigration(funcName string, specs []*tableSpec) ([]byte, error) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "// Code generated by legacy/schemagen; DO NOT EDIT.\n\n")
	fmt.Fprintf(&buf, "package migrations\n\n")
	fmt.Fprintf(&buf, "import (\n\t\"context\"\n\n\t\"go.laravel.com/schema\"\n)\n\n")
	fmt.Fprintf(&buf, "func %s(ctx context.Context) error {\n", funcName)
	for _, s := range specs {
		fmt.Fprintf(&buf, "\t// %s\n", s.LegacyName)
		fmt.Fprintf(&buf, "\tif err := schema.Create(ctx, %q, func(table *schema.Blueprint) {\n", s.NewName)
		if s.AddedGameID {
			fmt.Fprintf(&buf, "\t\ttable.BigInteger(\"game_id\").Default(0)\n")
		}
		pkSet := make(map[string]bool)
		for _, idx := range s.Indexes {
			if idx.Primary {
				for _, c := range idx.Columns {
					pkSet[strings.ToLower(c)] = true
				}
				break
			}
		}
		for _, c := range s.Columns {
			newCol := s.ColMap[c.Name]
			line := columnExpr(newCol, c)
			if strings.EqualFold(c.Name, "fi_game") && s.Scoped {
				// Scoped tables include game_id in composite PK/indexes, so make it non-null with default 0.
				line = fmt.Sprintf("table.BigInteger(%q).Default(0)", newCol)
			} else if c.Nullable {
				line += ".Nullable()"
			} else if !pkSet[strings.ToLower(c.Name)] {
				if def := zeroDefaultExpr(c); def != "" {
					line += def
				}
			}
			fmt.Fprintf(&buf, "\t\t%s\n", line)
		}

		// Primary key, unique indexes, and secondary indexes (deduplicated by column list).
		seenIdx := make(map[string]bool)
		idxSeq := 0
		for _, idx := range s.Indexes {
			mapped := make([]string, 0, len(idx.Columns)+1)
			if s.Scoped && !containsFold(idx.Columns, "fi_game") {
				mapped = append(mapped, "game_id")
			}
			for _, c := range idx.Columns {
				if nc, ok := s.ColMap[c]; ok {
					mapped = append(mapped, nc)
				}
			}
			if len(mapped) == 0 {
				continue
			}
			sig := fmt.Sprintf("%t:%t:%s", idx.Primary, idx.Unique, strings.Join(mapped, ","))
			if seenIdx[sig] {
				continue
			}
			seenIdx[sig] = true
			quoted := quoteList(mapped)
			switch {
			case idx.Primary:
				fmt.Fprintf(&buf, "\t\ttable.Primary(%s)\n", quoted)
			case idx.Unique:
				idxSeq++
				fmt.Fprintf(&buf, "\t\ttable.Unique(%s).Name(%q)\n", quoted, fmt.Sprintf("%s_u%d", s.NewName, idxSeq))
			default:
				idxSeq++
				fmt.Fprintf(&buf, "\t\ttable.Index(%s).Name(%q)\n", quoted, fmt.Sprintf("%s_i%d", s.NewName, idxSeq))
			}
		}
		fmt.Fprintf(&buf, "\t}); err != nil {\n\t\treturn err\n\t}\n")
	}
	fmt.Fprintf(&buf, "\treturn nil\n}\n")

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt: %w\n%s", err, buf.String())
	}
	return formatted, nil
}

func columnExpr(name string, c colInfo) string {
	switch strings.ToLower(c.SQLType) {
	case "bit":
		return fmt.Sprintf("table.Boolean(%q)", name)
	case "tinyint", "smallint", "int":
		return fmt.Sprintf("table.Integer(%q)", name)
	case "bigint":
		return fmt.Sprintf("table.BigInteger(%q)", name)
	case "real", "float":
		return fmt.Sprintf("table.Double(%q)", name)
	case "decimal", "numeric", "money", "smallmoney":
		return fmt.Sprintf("table.String(%q)", name) // exact decimal text matching bakdump export
	case "binary", "varbinary", "image", "timestamp":
		return fmt.Sprintf("table.Binary(%q)", name)
	case "text", "ntext":
		return fmt.Sprintf("table.Text(%q)", name)
	case "datetime", "smalldatetime":
		return fmt.Sprintf("table.String(%q)", name) // ISO 8601 text matching bakdump export
	default:
		if c.Length > 255 || c.Length <= 0 {
			return fmt.Sprintf("table.Text(%q)", name)
		}
		return fmt.Sprintf("table.String(%q)", name)
	}
}

func zeroDefaultExpr(c colInfo) string {
	switch strings.ToLower(c.SQLType) {
	case "bit":
		return ".Default(false)"
	case "tinyint", "smallint", "int", "bigint", "real", "float":
		return ".Default(0)"
	case "binary", "varbinary", "image", "timestamp":
		return ""
	default:
		return `.Default("")`
	}
}

func quoteList(items []string) string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(out, ", ")
}

func containsFold(items []string, target string) bool {
	for _, s := range items {
		if strings.EqualFold(s, target) {
			return true
		}
	}
	return false
}

func buildMapping(specs []*tableSpec) MappingFile {
	byLegacy := make(map[string]*tableSpec, len(specs))
	for _, s := range specs {
		byLegacy[s.LegacyName] = s
	}
	mf := MappingFile{Tables: make([]TableMapping, 0, len(specs))}
	for _, s := range specs {
		tm := TableMapping{
			Legacy:      s.LegacyName,
			Name:        s.NewName,
			Category:    string(s.Category),
			Scoped:      s.Scoped,
			AddedGameID: s.AddedGameID,
		}
		for _, idx := range s.Indexes {
			if idx.Primary {
				if s.Scoped && !containsFold(idx.Columns, "fi_game") {
					tm.PrimaryKey = append(tm.PrimaryKey, "game_id")
				}
				for _, c := range idx.Columns {
					if nc, ok := s.ColMap[c]; ok {
						tm.PrimaryKey = append(tm.PrimaryKey, nc)
					}
				}
				break
			}
		}
		for _, c := range s.Columns {
			tm.Columns = append(tm.Columns, ColumnMapping{
				Legacy:   c.Name,
				Name:     s.ColMap[c.Name],
				SQLType:  c.SQLType,
				Nullable: c.Nullable,
			})
		}
		for _, fk := range s.ForeignKeys {
			refSpec := byLegacy[fk.RefTable]
			if refSpec == nil {
				continue
			}
			entry := ForeignKeyEntry{
				Name:     fk.Name,
				RefTable: refSpec.NewName,
			}
			for i, col := range fk.Columns {
				entry.Columns = append(entry.Columns, s.ColMap[col])
				entry.RefColumns = append(entry.RefColumns, refSpec.ColMap[fk.RefColumns[i]])
			}
			tm.ForeignKeys = append(tm.ForeignKeys, entry)
		}
		mf.Tables = append(mf.Tables, tm)
	}
	return mf
}
