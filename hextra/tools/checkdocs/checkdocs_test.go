package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasTwoSentences(t *testing.T) {
	tests := []struct {
		line string
		want bool
	}{
		{"One sentence.", false},
		{"One sentence. Another one.", true},
		{"Is it? Yes.", true},
		{"Use a magic skill, e.g. Sorcery, to cast.", false},
		{"1. Start from the days a traveler needs.", false},
		{"- **Ride.** Equip a mount.", true},
		{"Give `\"prana vata. Agni\"` as the formula.", false},
		{"The default value is $SLIGHT_DANGER.", false},
		{`It says "stop." Then it stops.`, true},
		{"Use version 1.5 here.", false},
	}
	for _, tt := range tests {
		if got := hasTwoSentences(tt.line); got != tt.want {
			t.Errorf("hasTwoSentences(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

func TestLongLinesSkipsExemptBlocks(t *testing.T) {
	doc := "---\ntitle: \"A. B\"\n---\n\n# Head. Ing\n\n```text\nx. Y\n```\n\n<!-- a. B\nc. D -->\n\n| a. B |\n\nFine. Not fine.\n"
	got := longLines(doc)
	if len(got) != 1 || got[0].Line != 16 {
		t.Fatalf("longLines = %+v, want one finding at line 16", got)
	}
}

func TestCheckLinks(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", `<a href=/guide/>g</a><a href="https://example.org/guide/#top">x</a><a href=https://other.org/>o</a>`)
	write("guide/index.html", `<h2 id=top>T</h2><a href="../missing/">m</a><a href="#nope">n</a><a href="#top">t</a>`)

	pages, broken, err := checkLinks(dir, "https://example.org/")
	if err != nil {
		t.Fatal(err)
	}
	if pages != 2 {
		t.Errorf("pages = %d, want 2", pages)
	}
	want := map[string]string{"../missing/": "no such page", "#nope": "no such anchor"}
	if len(broken) != len(want) {
		t.Fatalf("broken = %+v, want %v", broken, want)
	}
	for _, b := range broken {
		if want[b.Href] != b.Reason {
			t.Errorf("unexpected %+v", b)
		}
	}
}

func TestCheckLinksUnderBasePath(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", `<a href=/docs/guide/>g</a><a href=/docs>r</a><a href="https://example.org/docs/guide/#top">x</a><a href=/guide/>o</a><a href=/docsx/>d</a>`)
	write("guide/index.html", `<h2 id=top>T</h2><a href="../">up</a><a href=/docs/missing/>m</a>`)

	_, broken, err := checkLinks(dir, "https://example.org/docs/")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"/guide/":        "outside the site",
		"/docsx/":        "outside the site",
		"/docs/missing/": "no such page",
	}
	if len(broken) != len(want) {
		t.Fatalf("broken = %+v, want %v", broken, want)
	}
	for _, b := range broken {
		if want[b.Href] != b.Reason {
			t.Errorf("unexpected %+v", b)
		}
	}
}

func TestReadHugoConfig(t *testing.T) {
	file := filepath.Join(t.TempDir(), "hugo.yaml")
	body := "baseURL: \"https://example.org/docs/\"\ntitle: X\npublishDir: ../public/docs\nparams:\n  publishDir: nested\n"
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := readHugoConfig(file)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "https://example.org/docs/" || cfg.PublishDir != "../public/docs" {
		t.Errorf("cfg = %+v", cfg)
	}

	if err := os.WriteFile(file, []byte("baseURL: /\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if cfg, _ := readHugoConfig(file); cfg.PublishDir != "public" {
		t.Errorf("default publishDir = %q, want public", cfg.PublishDir)
	}
}
