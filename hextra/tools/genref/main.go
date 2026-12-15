// Command genref generates the handbook's reference pages (orders, order
// constants, skills, character classes, terrain, ailments, advancements,
// building types, character traits, special abilities, races, soldier types,
// items, languages and titles) from the tfix_* and tkey_* reference tables of
// the recovered Mysticora game database.
//
// Run it from anywhere inside the repository:
//
//	go -C tools/genref run .
//
// It finds the repository root by looking upward for hugo.yaml. It opens the
// database read-only, applies tools/genref/corrections.yaml, adds the
// hand-written order notes in tools/genref/notes.yaml, writes only the
// pages whose content changed, removes order pages it no longer generates,
// and prints a JSON summary.
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type summary struct {
	Written   []string `json:"written"`
	Unchanged int      `json:"unchanged"`
	Removed   []string `json:"removed"`
	Lost      []string `json:"lost"` // damaged values left out of the pages
}

func main() {
	root, err := findRoot()
	if err != nil {
		fail(err)
	}
	dbPath := flag.String("db", filepath.Join(root, "..", "data", "myr_nm_2008.sqlite"), "game database `file` to read")
	out := flag.String("out", filepath.Join(root, "content", "handbook", "reference"), "reference `directory` to write")
	corr := flag.String("corrections", filepath.Join(root, "tools", "genref", "corrections.yaml"), "corrections `file`")
	notes := flag.String("notes", filepath.Join(root, "tools", "genref", "notes.yaml"), "order notes `file`")
	flag.Parse()

	s, err := run(*dbPath, *out, *corr, *notes)
	if err != nil {
		fail(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(s)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "genref:", err)
	os.Exit(1)
}

func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "hugo.yaml")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no hugo.yaml found above the current directory")
		}
		dir = parent
	}
}

func openReadOnly(path string) (*sql.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	return sql.Open("sqlite", "file:"+path+"?mode=ro&_pragma=query_only(1)")
}

func run(dbPath, out, corrPath, notesPath string) (summary, error) {
	var s summary
	db, err := openReadOnly(dbPath)
	if err != nil {
		return s, err
	}
	defer db.Close()
	corrections, err := loadCorrections(corrPath)
	if err != nil {
		return s, err
	}
	src := &sources{db: db, sum: &s, corrections: corrections, tables: map[string]*table{}}
	orders, err := loadOrders(db)
	if err != nil {
		return s, fmt.Errorf("orders: %w", err)
	}
	if err := applyOrderCorrections(orders, corrections); err != nil {
		return s, err
	}
	notes, err := loadNotes(notesPath)
	if err != nil {
		return s, err
	}
	if err := attachNotes(orders, notes); err != nil {
		return s, err
	}
	dropDamaged(orders, src)
	sortOrders(orders)
	links, err := src.constantLinks()
	if err != nil {
		return s, fmt.Errorf("constant links: %w", err)
	}
	attachConstants(orders, links)

	pages := map[string]string{}
	ordersDir := filepath.Join(out, "orders")
	pages[filepath.Join(ordersDir, "_index.md")] = ordersIndex(orders)
	for i, o := range orders {
		path := filepath.Join(ordersDir, o.Slug+".md")
		if _, dup := pages[path]; dup {
			return s, fmt.Errorf("orders: two orders share the slug %q", o.Slug)
		}
		pages[path] = orderPage(o, (i+1)*10)
	}
	for name, gen := range map[string]func() (string, error){
		"order-constants.md":   func() (string, error) { return src.constantsPage(orders, links) },
		"skills.md":            src.skillsPage,
		"character-classes.md": src.classesPage,
		"terrain.md":           src.terrainPage,
		"ailments.md":          src.ailmentsPage,
		"advancements.md":      src.advancementsPage,
		"building-types.md":    src.buildingsPage,
		"character-traits.md":  src.traitsPage,
		"special-abilities.md": src.abilitiesPage,
		"races.md":             src.racesPage,
		"soldier-types.md":     src.soldierTypesPage,
		"items.md":             src.itemsPage,
		"languages.md":         src.languagesPage,
		"titles.md":            src.titlesPage,
	} {
		page, err := gen()
		if err != nil {
			return s, fmt.Errorf("%s: %w", name, err)
		}
		pages[filepath.Join(out, name)] = page
	}

	for name := range corrections.Tables {
		if _, ok := src.tables[name]; !ok {
			return s, fmt.Errorf("corrections: no page reads table %s", name)
		}
	}

	if err := os.MkdirAll(ordersDir, 0o755); err != nil {
		return s, err
	}
	for _, path := range sortedKeys(pages) {
		old, err := os.ReadFile(path)
		if err == nil && bytes.Equal(old, []byte(pages[path])) {
			s.Unchanged++
			continue
		}
		if err := os.WriteFile(path, []byte(pages[path]), 0o644); err != nil {
			return s, err
		}
		s.Written = append(s.Written, rel(out, path))
	}

	stale, err := filepath.Glob(filepath.Join(ordersDir, "*.md"))
	if err != nil {
		return s, err
	}
	for _, path := range stale {
		if _, keep := pages[path]; keep {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return s, err
		}
		if !strings.Contains(string(data), generatedNotice) {
			continue // written by hand: leave it alone
		}
		if err := os.Remove(path); err != nil {
			return s, err
		}
		s.Removed = append(s.Removed, rel(out, path))
	}
	return s, nil
}

func rel(base, path string) string {
	if r, err := filepath.Rel(base, path); err == nil {
		return r
	}
	return path
}
