// Command setupdump imports a legacy phpMyAdmin MySQL dump (myr_setup.sql)
// into a SQLite database in data/, decoding Windows-1252 text and MySQL
// backslash escapes cleanly.
//
//	go run ./legacy/setupdump "channing/mysticora/Setup System/myr_setup.sql" data/myr_setup.sqlite
package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	_ "modernc.org/sqlite"

	"app/legacy/mssql2000"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: setupdump INPUT.sql OUT.sqlite")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "setupdump:", err)
		os.Exit(1)
	}
}

func run(inPath, outPath string) error {
	if _, err := os.Stat(outPath); err == nil {
		return fmt.Errorf("%s already exists; setupdump writes a new database", outPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	raw, err := os.ReadFile(inPath)
	if err != nil {
		return err
	}
	text := mssql2000.DecodeCP1252(raw)

	db, err := sql.Open("sqlite", outPath)
	if err != nil {
		return err
	}
	defer db.Close()

	stats, err := importSQL(db, text)
	if err != nil {
		os.Remove(outPath)
		return err
	}
	fmt.Printf("imported %d tables, %d rows into %s\n", stats.Tables, stats.Rows, outPath)
	return nil
}
