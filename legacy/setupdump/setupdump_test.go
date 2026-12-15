package main

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestImportSQL(t *testing.T) {
	dump := `
# Comment with umlaut: für
DROP TABLE IF EXISTS sample;
CREATE TABLE sample (
   id int(11) DEFAULT '0' NOT NULL auto_increment,
   name varchar(50) NOT NULL,
   note text,
   PRIMARY KEY (id),
   KEY idx_name (name)
);
INSERT INTO sample VALUES (1, 'O\'Brien', 'line1\nline2');
INSERT INTO sample VALUES (2, 'Ümlaut', NULL);
`
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	stats, err := importSQL(db, dump)
	if err != nil {
		t.Fatalf("importSQL: %v", err)
	}
	if stats.Tables != 1 || stats.Rows != 2 {
		t.Fatalf("got %+v, want 1 table 2 rows", stats)
	}
	var name string
	var note sql.NullString
	if err := db.QueryRow(`SELECT name, note FROM sample WHERE id = 1`).Scan(&name, &note); err != nil {
		t.Fatal(err)
	}
	if name != "O'Brien" || note.String != "line1\nline2" {
		t.Errorf("row 1 = (%q, %q)", name, note.String)
	}
	if err := db.QueryRow(`SELECT name, note FROM sample WHERE id = 2`).Scan(&name, &note); err != nil {
		t.Fatal(err)
	}
	if name != "Ümlaut" || note.Valid {
		t.Errorf("row 2 = (%q, valid=%v)", name, note.Valid)
	}
}
