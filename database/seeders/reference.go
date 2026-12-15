package seeders

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"go.laravel.com/db"
	_ "modernc.org/sqlite"

	"app/game/schema"
)

const defaultLegacyExport = "data/myr_nm_2008.sqlite"

func referenceData(ctx context.Context) error {
	path := os.Getenv("LEGACY_EXPORT_PATH")
	if path == "" {
		path = defaultLegacyExport
	}
	return SeedReferenceDataFrom(ctx, path)
}

// SeedReferenceDataFrom loads all reference tables (tfix_* and trel_setup_*)
// from a bakdump SQLite export into the application database.
func SeedReferenceDataFrom(ctx context.Context, exportPath string) error {
	src, err := sql.Open("sqlite", "file:"+exportPath+"?mode=ro")
	if err != nil {
		return fmt.Errorf("open legacy export %s: %w", exportPath, err)
	}
	defer src.Close()

	mapping := schema.Load()
	return db.Transaction(ctx, func(ctx context.Context) error {
		dst := db.From(ctx)
		for i := range mapping.Tables {
			t := &mapping.Tables[i]
			if t.Category != "reference" {
				continue
			}
			if err := copyReferenceTable(ctx, src, dst, t); err != nil {
				return fmt.Errorf("seed %s (%s): %w", t.Name, t.Legacy, err)
			}
		}
		return nil
	})
}

func copyReferenceTable(ctx context.Context, src *sql.DB, dst *db.DB, t *schema.Table) error {
	srcCols := make([]string, len(t.Columns))
	dstCols := make([]string, len(t.Columns))
	placeholders := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		srcCols[i] = quoteIdent(c.Legacy)
		dstCols[i] = quoteIdent(c.Name)
		placeholders[i] = "?"
	}

	rows, err := src.QueryContext(ctx, fmt.Sprintf("SELECT %s FROM %s",
		strings.Join(srcCols, ", "), quoteIdent(t.Legacy)))
	if err != nil {
		return err
	}
	defer rows.Close()

	stmt, err := dst.PrepareContext(ctx, fmt.Sprintf("INSERT OR REPLACE INTO %s (%s) VALUES (%s)",
		quoteIdent(t.Name), strings.Join(dstCols, ", "), strings.Join(placeholders, ", ")))
	if err != nil {
		return err
	}
	defer stmt.Close()

	raw := make([]any, len(t.Columns))
	ptrs := make([]any, len(t.Columns))
	for i := range raw {
		ptrs[i] = &raw[i]
	}

	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, raw...); err != nil {
			return err
		}
	}
	return rows.Err()
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
