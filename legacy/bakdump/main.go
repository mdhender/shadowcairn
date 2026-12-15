// Command bakdump inspects a SQL Server 2000 backup file.
//
//	go run ./legacy/bakdump schema FILE.BAK   # tables and columns
//	go run ./legacy/bakdump counts FILE.BAK   # rows and decode errors per table
//	go run ./legacy/bakdump check FILE.BAK    # compare with sysindexes row counts
//	go run ./legacy/bakdump rows FILE.BAK TABLE [N]  # first N rows as JSON lines
//	go run ./legacy/bakdump export FILE.BAK OUT.sqlite  # every user table into a new SQLite database
package main

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"os"
	"strconv"

	"app/legacy/mssql2000"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: bakdump schema|counts|check FILE.BAK | rows FILE.BAK TABLE [N] | export FILE.BAK OUT.sqlite")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3:]); err != nil {
		fmt.Fprintln(os.Stderr, "bakdump:", err)
		os.Exit(1)
	}
}

func run(cmd, path string, args []string) error {
	b, err := mssql2000.Open(path)
	if err != nil {
		return err
	}
	cat, err := b.LoadCatalog()
	if err != nil {
		return err
	}
	switch cmd {
	case "rows":
		return printRows(b, cat, args)
	case "export":
		if len(args) != 1 {
			return fmt.Errorf("export needs an output file")
		}
		return export(b, cat, args[0])
	}
	fmt.Printf("-- %d pages, %d duplicate page IDs, %d objects with columns\n", b.PageCount(), b.Duplicates, len(cat.Tables))
	switch cmd {
	case "schema":
		for _, t := range cat.Tables {
			fmt.Printf("\n%s (%s, id %d)\n", t.Name, t.XType, t.ID)
			for _, c := range t.Columns {
				null := "NOT NULL"
				if c.Nullable {
					null = "NULL"
				}
				extra := ""
				if c.Computed {
					extra = " computed"
				}
				fmt.Printf("  %-40s %-16s %4d %-8s xoffset=%d%s\n", c.Name, c.TypeName(), c.Length, null, c.XOffset, extra)
			}
		}
	case "counts":
		for _, t := range cat.Tables {
			if t.XType != "U" {
				continue
			}
			rows, errs := 0, 0
			var first error
			for _, err := range b.Rows(t) {
				if err != nil {
					errs++
					first = cmp.Or(first, err)
					continue
				}
				rows++
			}
			fmt.Printf("%-50s %8d rows %6d errors", t.Name, rows, errs)
			if first != nil {
				fmt.Printf("  first: %v", first)
			}
			fmt.Println()
		}
	case "check":
		return check(b, cat)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
	return nil
}

// check compares each user table's row count with the count SQL Server kept
// in sysindexes, and looks for duplicate values in the table's first column.
func check(b *mssql2000.Backup, cat *mssql2000.Catalog) error {
	sysindexes, ok := cat.Table("sysindexes")
	if !ok {
		return fmt.Errorf("no sysindexes in catalog")
	}
	want := map[int64]int64{}
	for row, err := range b.Rows(sysindexes) {
		if err != nil {
			return err
		}
		if indid := row["indid"].(int64); indid == 0 || indid == 1 {
			want[row["id"].(int64)] = row["rowcnt"].(int64)
		}
	}
	mismatches, dupTables := 0, 0
	for _, t := range cat.Tables {
		if t.XType != "U" {
			continue
		}
		got := 0
		seen := map[any]int{}
		first := t.Columns[0].Name
		for row, err := range b.Rows(t) {
			if err != nil {
				return err
			}
			got++
			if v := row[first]; v != nil {
				seen[v]++
			}
		}
		dups := 0
		for _, n := range seen {
			if n > 1 {
				dups += n - 1
			}
		}
		if dups > 0 {
			dupTables++
		}
		if int64(got) != want[int64(t.ID)] || dups > 0 {
			mismatches++
			fmt.Printf("%-50s rows %8d  sysindexes %8d  duplicate %s values %d\n", t.Name, got, want[int64(t.ID)], first, dups)
		}
	}
	fmt.Printf("%d tables differ from sysindexes or have duplicate first-column values (%d with duplicates)\n", mismatches, dupTables)
	return nil
}

func printRows(b *mssql2000.Backup, cat *mssql2000.Catalog, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("rows needs a table name")
	}
	t, ok := cat.Table(args[0])
	if !ok {
		return fmt.Errorf("no table %q", args[0])
	}
	limit := 10
	if len(args) > 1 {
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("row count: %w", err)
		}
		limit = n
	}
	for row, err := range b.Rows(t) {
		if err != nil {
			return err
		}
		if limit == 0 {
			break
		}
		limit--
		line, err := json.Marshal(row, json.Deterministic(true))
		if err != nil {
			return err
		}
		fmt.Println(string(line))
	}
	return nil
}
