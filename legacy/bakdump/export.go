package main

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"app/legacy/mssql2000"
)

// export writes every user table to a new SQLite database at out, plus a
// legacy_columns table recording each column's original SQL Server type.
func export(b *mssql2000.Backup, cat *mssql2000.Catalog, out string) error {
	if _, err := os.Stat(out); err == nil {
		return fmt.Errorf("%s already exists; export writes a new database", out)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	db, err := sql.Open("sqlite", out)
	if err != nil {
		return err
	}
	defer db.Close()

	if _, err := db.Exec(`CREATE TABLE legacy_columns (
		table_name TEXT NOT NULL, column_name TEXT NOT NULL, colid INTEGER NOT NULL,
		sql_type TEXT NOT NULL, length INTEGER NOT NULL, prec INTEGER NOT NULL,
		scale INTEGER NOT NULL, nullable INTEGER NOT NULL,
		PRIMARY KEY (table_name, column_name))`); err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE TABLE legacy_indexes (
		table_name TEXT NOT NULL, index_name TEXT NOT NULL, indid INTEGER NOT NULL,
		is_primary INTEGER NOT NULL, is_unique INTEGER NOT NULL, is_clustered INTEGER NOT NULL,
		key_pos INTEGER NOT NULL, column_name TEXT NOT NULL,
		PRIMARY KEY (table_name, index_name, key_pos))`); err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE TABLE legacy_foreign_keys (
		table_name TEXT NOT NULL, fk_name TEXT NOT NULL, key_pos INTEGER NOT NULL,
		column_name TEXT NOT NULL, ref_table TEXT NOT NULL, ref_column TEXT NOT NULL,
		PRIMARY KEY (table_name, fk_name, key_pos))`); err != nil {
		return err
	}
	for _, t := range cat.Tables {
		if t.XType != "U" {
			continue
		}
		n, err := exportTable(db, b, t)
		if err != nil {
			return fmt.Errorf("%s: %w", t.Name, err)
		}
		fmt.Printf("%-50s %8d rows\n", t.Name, n)
	}
	return nil
}

func exportTable(db *sql.DB, b *mssql2000.Backup, t *mssql2000.Table) (int, error) {
	cols := t.Stored()
	defs := make([]string, len(cols))
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = quote(c.Name)
		defs[i] = names[i] + " " + sqliteType(c)
		if !c.Nullable {
			defs[i] += " NOT NULL"
		}
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(fmt.Sprintf("CREATE TABLE %s (%s)", quote(t.Name), strings.Join(defs, ", "))); err != nil {
		return 0, err
	}
	for _, c := range cols {
		if _, err := tx.Exec(`INSERT INTO legacy_columns VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			t.Name, c.Name, c.ColID, c.TypeName(), c.Length, c.Prec, c.Scale, c.Nullable); err != nil {
			return 0, err
		}
	}
	for _, idx := range t.Indexes {
		for pos, col := range idx.Columns {
			if _, err := tx.Exec(`INSERT INTO legacy_indexes VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				t.Name, idx.Name, idx.IndID, idx.PrimaryKey, idx.Unique, idx.Clustered, pos+1, col); err != nil {
				return 0, err
			}
		}
	}
	for _, fk := range t.ForeignKeys {
		for pos, col := range fk.Columns {
			if _, err := tx.Exec(`INSERT INTO legacy_foreign_keys VALUES (?, ?, ?, ?, ?, ?)`,
				t.Name, fk.Name, pos+1, col, fk.RefTable, fk.RefColumns[pos]); err != nil {
				return 0, err
			}
		}
	}
	insert, err := tx.Prepare(fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		quote(t.Name), strings.Join(names, ", "), strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")))
	if err != nil {
		return 0, err
	}
	n := 0
	args := make([]any, len(cols))
	for row, err := range b.Rows(t) {
		if err != nil {
			return 0, err
		}
		for i, c := range cols {
			args[i] = sqliteValue(row[c.Name])
		}
		if _, err := insert.Exec(args...); err != nil {
			return 0, err
		}
		n++
	}
	return n, tx.Commit()
}

func sqliteType(c mssql2000.Column) string {
	switch c.TypeName() {
	case "tinyint", "smallint", "int", "bigint", "bit":
		return "INTEGER"
	case "real", "float":
		return "REAL"
	case "image", "binary", "varbinary", "timestamp":
		return "BLOB"
	default: // strings, text, datetime (ISO 8601), decimal and money (exact text)
		return "TEXT"
	}
}

func sqliteValue(v any) any {
	switch v := v.(type) {
	case time.Time:
		return v.Format("2006-01-02T15:04:05.000")
	case mssql2000.Money:
		return v.String()
	default:
		return v
	}
}

func quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
