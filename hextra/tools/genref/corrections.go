package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Corrections are the fixes applied to legacy data on every run. Each one
// carries the reason it departs from the source.
type Corrections struct {
	Orders map[string]OrderCorrection `yaml:"orders"`
	// Tables fixes rows of the other reference tables: table name, then row id.
	Tables map[string]map[string]RowCorrection `yaml:"tables"`
}

// RowCorrection fixes one row of a reference table.
type RowCorrection struct {
	Set     map[string]string  `yaml:"set"` // column: new value
	Reason  string             `yaml:"reason"`
	Replace []FieldReplacement `yaml:"replace"`
}

// FieldReplacement replaces text that must occur exactly once in one column.
type FieldReplacement struct {
	Column string `yaml:"column"`
	Find   string `yaml:"find"`
	With   string `yaml:"with"`
	Reason string `yaml:"reason"`
}

// OrderCorrection fixes one order, keyed by its English order code.
type OrderCorrection struct {
	Title       string        `yaml:"title"`
	Slug        string        `yaml:"slug"`
	Syntax      string        `yaml:"syntax"`
	Description string        `yaml:"description"`
	Summary     string        `yaml:"summary"`
	Skills      string        `yaml:"skills"`
	Legality    string        `yaml:"legality"`
	Reason      string        `yaml:"reason"`
	Replace     []Replacement `yaml:"replace"`
}

// Replacement replaces text that must occur exactly once in the order's description.
type Replacement struct {
	Find   string `yaml:"find"`
	With   string `yaml:"with"`
	Reason string `yaml:"reason"`
}

func loadCorrections(path string) (Corrections, error) {
	var c Corrections
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	for code, oc := range c.Orders {
		if (oc.Title != "" || oc.Slug != "" || oc.Syntax != "" || oc.Description != "" || oc.Summary != "" || oc.Skills != "" || oc.Legality != "") && oc.Reason == "" {
			return c, fmt.Errorf("%s: order %s: an override needs a reason", path, code)
		}
		for _, r := range oc.Replace {
			if r.Find == "" || r.Reason == "" {
				return c, fmt.Errorf("%s: order %s: a replacement needs find and reason", path, code)
			}
		}
	}
	for name, rows := range c.Tables {
		for id, rc := range rows {
			if len(rc.Set) > 0 && rc.Reason == "" {
				return c, fmt.Errorf("%s: %s %s: set needs a reason", path, name, id)
			}
			if len(rc.Set) == 0 && len(rc.Replace) == 0 {
				return c, fmt.Errorf("%s: %s %s: nothing to correct", path, name, id)
			}
			for _, r := range rc.Replace {
				if r.Column == "" || r.Find == "" || r.Reason == "" {
					return c, fmt.Errorf("%s: %s %s: a replacement needs column, find and reason", path, name, id)
				}
			}
		}
	}
	return c, nil
}

// apply applies an order's corrections and returns the reasons for the page.
func (oc OrderCorrection) apply(o *order) ([]string, error) {
	var reasons []string
	if oc.Reason != "" {
		reasons = append(reasons, oc.Reason)
	}
	if oc.Title != "" {
		o.Title = oc.Title
	}
	if oc.Slug != "" {
		o.Slug = oc.Slug
	}
	if oc.Syntax != "" {
		o.SyntaxOverride = oc.Syntax
	}
	if oc.Description != "" {
		o.Description = normalize(oc.Description)
	}
	if oc.Summary != "" {
		o.Summary = oc.Summary
	}
	if oc.Skills != "" {
		o.Skills = oc.Skills
	}
	if oc.Legality != "" {
		o.Legality = oc.Legality
	}
	for _, r := range oc.Replace {
		if n := strings.Count(o.Description, r.Find); n != 1 {
			return nil, fmt.Errorf("order %s: %q occurs %d times in the description, want 1", o.Code, r.Find, n)
		}
		o.Description = strings.Replace(o.Description, r.Find, r.With, 1)
		reasons = append(reasons, r.Reason)
	}
	return reasons, nil
}
