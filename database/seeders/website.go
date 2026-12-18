package seeders

import (
	"archive/zip"
	"context"
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/legacy/mysqldump"
)

const defaultWebsiteDump = "channing/mysticora.com/myr_website.sql.zip"

// advertisingNewsID is the last legacy news row: an advertising slot, "(advertising space)"
// on the English site and a Midgard download offer on the German one, not news about the game.
const advertisingNewsID = 34

func websiteData(ctx context.Context) error {
	path := os.Getenv("LEGACY_WEBSITE_DUMP")
	if path == "" {
		path = defaultWebsiteDump
	}
	return SeedWebsiteFrom(ctx, path)
}

// SeedWebsiteFrom loads the news and move news the legacy public site showed
// from the zipped myr_website.sql dump. News goes into news_posts and move news
// into game_move_logs, which the simulation writes for every day it sends out.
// Rows already present are left alone, so the seeder can run again.
func SeedWebsiteFrom(ctx context.Context, zipPath string) error {
	rows, err := readWebsiteDump(zipPath, "tdta_news", "tdta_move_news")
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		dst := db.From(ctx)
		if err := seedNews(ctx, dst, rows["tdta_news"]); err != nil {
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

// seedNews imports tdta_news (id_news, dt_date, dm_text, dm_text_german) in
// legacy id order, so the news pages, which list the highest id first, keep
// the old site's order.
func seedNews(ctx context.Context, dst *db.DB, rows [][]any) error {
	sortByLegacyID(rows)
	for _, r := range rows {
		if len(r) != 4 {
			return fmt.Errorf("tdta_news row has %d values, want 4", len(r))
		}
		if id, _ := strconv.Atoi(dumpText(r[0])); id == advertisingNewsID {
			continue
		}
		date, body, bodyGerman := dumpText(r[1]), plainNewsText(dumpText(r[2])), plainNewsText(dumpText(r[3]))
		if _, err := dst.ExecContext(ctx, `
			INSERT INTO news_posts (title, body, body_german, category, published_at, created_at, updated_at)
			SELECT '', ?, ?, 'news', ?, ?, ?
			WHERE NOT EXISTS (SELECT 1 FROM news_posts WHERE published_at = ? AND body = ?)`,
			body, bodyGerman, date, date, date, date, body,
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

var (
	reBreak      = regexp.MustCompile(`(?i)<br\s*/?>`)
	reTag        = regexp.MustCompile(`<[^>]*>`)
	reSpaces     = regexp.MustCompile(`[ \t]+`)
	reLineSpaces = regexp.MustCompile(` *\n *`)
)

// plainNewsText turns a legacy news item's HTML into the plain text the news
// pages show, keeping each link's text.
//
// SIMPLIFIED: the links themselves are dropped. They point at the retired
// cjgames.com setup system and forum and at pages of the old site.
func plainNewsText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = reBreak.ReplaceAllString(s, "\n")
	s = html.UnescapeString(reTag.ReplaceAllString(s, ""))
	s = reSpaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(reLineSpaces.ReplaceAllString(s, "\n"))
}
