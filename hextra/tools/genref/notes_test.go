package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func notesFile(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "notes.yaml")
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadNotes(t *testing.T) {
	n, err := loadNotes(notesFile(t, "visit_taverns: |\n  First sentence.\n  Second sentence.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := n["visit_taverns"], "First sentence.\nSecond sentence.\n"; got != want {
		t.Errorf("note = %q, want %q", got, want)
	}

	for name, text := range map[string]string{
		"empty note":   "visit_taverns: \"  \"\n",
		"not a string": "visit_taverns: [a, b]\n",
	} {
		if _, err := loadNotes(notesFile(t, text)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestAttachNotes(t *testing.T) {
	o := &order{Code: "VTAV", Name: "visit_taverns"}
	if err := attachNotes([]*order{o}, Notes{"visit_taverns": "A note.\n"}); err != nil {
		t.Fatal(err)
	}
	if o.Notes != "A note." {
		t.Errorf("Notes = %q", o.Notes)
	}
	if err := attachNotes([]*order{o}, Notes{"visit_tavern": "Typo."}); err == nil {
		t.Error("unknown order name: no error")
	}
}

func TestOrderPageNotes(t *testing.T) {
	o := &order{Code: "VTAV", Name: "visit_taverns", Title: "visit_taverns", Slug: "visit-taverns", Kind: kindCharacterAction,
		Routine: "myr_Visit_TAVerns", Notes: "See [rumors]({{< relref \"/handbook/explanation/rumors-and-stories.md\" >}}).\nSecond line."}
	page := orderPage(o, 10)
	want := "\n## Notes\n\nSee [rumors]({{< relref \"/handbook/explanation/rumors-and-stories.md\" >}}).\nSecond line.\n\n## At a glance\n"
	if !strings.Contains(page, want) {
		t.Errorf("page lacks the notes section before the table:\n%s", page)
	}
	if m := plainLink.FindString(page); m != "" {
		t.Errorf("page has a plain link %s", m)
	}

	o.Notes = ""
	if strings.Contains(orderPage(o, 10), "## Notes") {
		t.Error("page without notes has a Notes heading")
	}
}
