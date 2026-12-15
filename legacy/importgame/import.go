package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"app/game/schema"
)

type importStats struct {
	Tables          int
	Rows            int64
	Counts          map[string]int64
	SyncedModuleDay int64
}

type execQuerier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

func importGame(ctx context.Context, src *sql.DB, dst *sql.DB, gameID int64, syncDate bool) (importStats, error) {
	tx, err := dst.BeginTx(ctx, nil)
	if err != nil {
		return importStats{}, err
	}
	defer tx.Rollback()

	stats, err := importGameTx(ctx, src, tx, gameID, syncDate)
	if err != nil {
		return stats, err
	}
	if err := tx.Commit(); err != nil {
		return stats, err
	}
	return stats, nil
}

func importGameTx(ctx context.Context, src *sql.DB, dst execQuerier, gameID int64, syncDate bool) (importStats, error) {
	mapping := schema.Load()
	srcTables, err := existingTables(ctx, src)
	if err != nil {
		return importStats{}, err
	}

	stats := importStats{Counts: make(map[string]int64)}
	for i := range mapping.Tables {
		t := &mapping.Tables[i]
		if !t.Scoped {
			continue
		}
		if !srcTables[strings.ToLower(t.Legacy)] {
			continue
		}
		n, err := copyScopedTable(ctx, src, dst, t, gameID)
		if err != nil {
			return stats, fmt.Errorf("%s (%s): %w", t.Name, t.Legacy, err)
		}
		stats.Tables++
		stats.Rows += n
		stats.Counts[t.Name] = n
	}

	if syncDate {
		day, err := syncCurrentModuleDate(ctx, dst, gameID)
		if err != nil {
			return stats, fmt.Errorf("sync games.current_module_date: %w", err)
		}
		stats.SyncedModuleDay = day
	}
	return stats, nil
}

func syncCurrentModuleDate(ctx context.Context, dst execQuerier, gameID int64) (int64, error) {
	var maxDay sql.NullInt64
	if err := dst.QueryRowContext(ctx, `SELECT MAX(module_day) FROM simulation_logs WHERE game_id = ?`, gameID).Scan(&maxDay); err != nil {
		return 0, err
	}
	if !maxDay.Valid {
		return 0, nil
	}
	res, err := dst.ExecContext(ctx, `UPDATE games SET current_module_date = ? WHERE id = ?`, maxDay.Int64, gameID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return 0, nil
	}
	return maxDay.Int64, nil
}

func copyScopedTable(ctx context.Context, src *sql.DB, dst execQuerier, t *schema.Table, gameID int64) (int64, error) {
	if _, err := dst.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s WHERE game_id = ?", quoteIdent(t.Name)), gameID); err != nil {
		return 0, err
	}

	srcColsSet, err := tableColumns(ctx, src, t.Legacy)
	if err != nil {
		return 0, err
	}

	var srcCols, dstCols, placeholders []string
	if t.AddedGameID {
		dstCols = append(dstCols, `"game_id"`)
		placeholders = append(placeholders, "?")
	}
	hasLegacyGame := false
	for _, c := range t.Columns {
		if !srcColsSet[strings.ToLower(c.Legacy)] {
			continue
		}
		if strings.EqualFold(c.Legacy, "fi_game") {
			hasLegacyGame = true
		}
		srcCols = append(srcCols, quoteIdent(c.Legacy))
		dstCols = append(dstCols, quoteIdent(c.Name))
		placeholders = append(placeholders, "?")
	}
	if len(srcCols) == 0 {
		return 0, nil
	}

	query := fmt.Sprintf("SELECT %s FROM %s", strings.Join(srcCols, ", "), quoteIdent(t.Legacy))
	var queryArgs []any
	if !t.AddedGameID && hasLegacyGame {
		query += ` WHERE "fi_game" = ?`
		queryArgs = append(queryArgs, gameID)
	}

	rows, err := src.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	stmt, err := dst.PrepareContext(ctx, fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		quoteIdent(t.Name), strings.Join(dstCols, ", "), strings.Join(placeholders, ", ")))
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	raw := make([]any, len(srcCols))
	ptrs := make([]any, len(srcCols))
	for i := range raw {
		ptrs[i] = &raw[i]
	}
	args := make([]any, len(dstCols))

	var count int64
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return count, err
		}
		if t.AddedGameID {
			args[0] = gameID
			copy(args[1:], raw)
		} else {
			copy(args, raw)
		}
		if _, err := stmt.ExecContext(ctx, args...); err != nil {
			return count, err
		}
		count++
	}
	return count, rows.Err()
}

func existingTables(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out[strings.ToLower(name)] = true
	}
	return out, rows.Err()
}

func tableColumns(ctx context.Context, db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", quoteIdent(table)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, typ string
		var notnull, pk int
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		out[strings.ToLower(name)] = true
	}
	return out, rows.Err()
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
