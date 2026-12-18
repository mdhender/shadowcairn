package seeders

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/legacy/mysqldump"
)

const defaultWebsiteDump = "channing/mysticora.com/myr_website.sql.zip"

func websiteData(ctx context.Context) error {
	path := os.Getenv("LEGACY_WEBSITE_DUMP")
	if path == "" {
		path = defaultWebsiteDump
	}
	return SeedWebsiteFrom(ctx, path)
}

// SeedWebsiteFrom fills the public site's news. News posts are the placeholder
// blurbs in placeholderNews, not the legacy news. Move news comes from the
// zipped myr_website.sql dump into game_move_logs, which the simulation writes
// for every day it sends out. Rows already present are left alone, so the
// seeder can run again.
func SeedWebsiteFrom(ctx context.Context, zipPath string) error {
	rows, err := readWebsiteDump(zipPath, "tdta_move_news")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		dst := db.From(ctx)
		if err := seedNews(ctx, dst); err != nil {
			return fmt.Errorf("news: %w", err)
		}
		if err := seedMoveNews(ctx, dst, rows["tdta_move_news"]); err != nil {
			return fmt.Errorf("move news: %w", err)
		}
		return nil
	})
}

// readWebsiteDump returns the rows of the named tables from the dump's INSERT statements.
func readWebsiteDump(zipPath string, tables ...string) (map[string][][]any, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open website dump %s: %w", zipPath, err)
	}
	defer zr.Close()
	if len(zr.File) != 1 {
		return nil, fmt.Errorf("website dump %s holds %d files, want one .sql file", zipPath, len(zr.File))
	}
	f, err := zr.File[0].Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	rows := make(map[string][][]any, len(tables))
	for _, t := range tables {
		rows[t] = nil
	}
	for _, stmt := range mysqldump.Statements(string(raw)) {
		if !strings.HasPrefix(strings.ToUpper(stmt), "INSERT INTO") {
			continue
		}
		tbl, _, tuples, err := mysqldump.ParseInsert(stmt)
		if err != nil {
			return nil, fmt.Errorf("website dump: %w", err)
		}
		if _, ok := rows[tbl]; ok {
			rows[tbl] = append(rows[tbl], tuples...)
		}
	}
	return rows, nil
}

// seedNews writes placeholderNews into news_posts oldest first, so the news
// pages, which list the highest id first, show the newest blurb on top.
func seedNews(ctx context.Context, dst *db.DB) error {
	for _, n := range placeholderNews {
		if _, err := dst.ExecContext(ctx, `
			INSERT INTO news_posts (title, body, body_german, category, published_at, created_at, updated_at)
			SELECT '', ?, ?, 'news', ?, ?, ?
			WHERE NOT EXISTS (SELECT 1 FROM news_posts WHERE published_at = ? AND body = ?)`,
			n.body, n.bodyGerman, n.date, n.date, n.date, n.date, n.body,
		); err != nil {
			return err
		}
	}
	return nil
}

// seedMoveNews imports tdta_move_news (id_move_news, dt_date, ds_game,
// ds_game_german, di_game_number, dl_game_date, ds_game_date_text,
// ds_game_date_text_german, dl_moves_sent_out). The app names the game and
// writes the in-game date from its own scenario and calendar.
func seedMoveNews(ctx context.Context, dst *db.DB, rows [][]any) error {
	sortByLegacyID(rows)
	for _, r := range rows {
		if len(r) != 9 {
			return fmt.Errorf("tdta_move_news row has %d values, want 9", len(r))
		}
		sent := dumpText(r[1])
		if _, err := dst.ExecContext(ctx, `
			INSERT INTO game_move_logs (game_id, game_date, moves_sent_out, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(game_id, game_date) DO NOTHING`,
			dumpText(r[4]), dumpText(r[5]), dumpText(r[8]), sent, sent,
		); err != nil {
			return err
		}
	}
	return nil
}

// sortByLegacyID orders rows by their first value, the legacy id the old site
// sorted by. The dump does not list them in that order.
func sortByLegacyID(rows [][]any) {
	slices.SortStableFunc(rows, func(a, b []any) int {
		x, _ := strconv.Atoi(dumpText(a[0]))
		y, _ := strconv.Atoi(dumpText(b[0]))
		return x - y
	})
}

func dumpText(v any) string {
	s, _ := v.(string)
	return s
}
