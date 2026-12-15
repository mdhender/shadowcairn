package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Notes are hand-written Markdown added to order pages, keyed by the order's
// English name as players write it (tfix_order.ds_order_name), such as
// visit_taverns. Each note is rendered under a "Notes" heading.
type Notes map[string]string

func loadNotes(path string) (Notes, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var n Notes
	dec := yaml.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&n); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for name, text := range n {
		if strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("%s: order %s: empty note", path, name)
		}
	}
	return n, nil
}

// attachNotes gives each order its note, and fails on a note for an order
// that does not exist, so a typo cannot silently drop a note.
func attachNotes(orders []*order, n Notes) error {
	byName := map[string]*order{}
	for _, o := range orders {
		byName[o.Name] = o
	}
	for _, name := range sortedKeys(n) {
		o, ok := byName[name]
		if !ok {
			return fmt.Errorf("notes: unknown order %s", name)
		}
		o.Notes = strings.TrimSpace(n[name])
	}
	return nil
}
