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
}

// OrderCorrection fixes one order, keyed by its English order code.
type OrderCorrection struct {
	Title       string        `yaml:"title"`
	Slug        string        `yaml:"slug"`
	Syntax      string        `yaml:"syntax"`
	Description string        `yaml:"description"`
	Summary     string        `yaml:"summary"`
	Skills      string        `yaml:"skills"`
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
		if (oc.Title != "" || oc.Slug != "" || oc.Syntax != "" || oc.Description != "" || oc.Summary != "" || oc.Skills != "") && oc.Reason == "" {
			return c, fmt.Errorf("%s: order %s: an override needs a reason", path, code)
		}
		for _, r := range oc.Replace {
			if r.Find == "" || r.Reason == "" {
				return c, fmt.Errorf("%s: order %s: a replacement needs find and reason", path, code)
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
	for _, r := range oc.Replace {
		if n := strings.Count(o.Description, r.Find); n != 1 {
			return nil, fmt.Errorf("order %s: %q occurs %d times in the description, want 1", o.Code, r.Find, n)
		}
		o.Description = strings.Replace(o.Description, r.Find, r.With, 1)
		reasons = append(reasons, r.Reason)
	}
	return reasons, nil
}
