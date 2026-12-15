package text

import (
	"context"
	"database/sql"
	"fmt"
)

// Queryer is the minimal subset of *sql.DB / *db.DB needed to load texts
// without depending on the web framework.
type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Catalog caches bilingual text templates loaded from the application
// database's texts table (legacy tkey_text).
type Catalog struct {
	texts map[int64]TextList
}

// LoadCatalog loads all texts for gameID from the application database.
func LoadCatalog(ctx context.Context, q Queryer, gameID int64) (*Catalog, error) {
	rows, err := q.QueryContext(ctx, `SELECT id, COALESCE(text, ''), COALESCE(text_german, '') FROM texts WHERE game_id = ?`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	texts := make(map[int64]TextList)
	for rows.Next() {
		var id int64
		var tl TextList
		if err := rows.Scan(&id, &tl.EN, &tl.DE); err != nil {
			return nil, err
		}
		texts[id] = tl
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &Catalog{texts: texts}, nil
}

// Get returns the bilingual TextList for textID, matching mstd_string_and_text.Get_Text.
func (c *Catalog) Get(id int64) (TextList, bool) {
	if c == nil || id <= 0 {
		return TextList{}, false
	}
	tl, ok := c.texts[id]
	return tl, ok
}

// Len returns the number of loaded texts.
func (c *Catalog) Len() int {
	if c == nil {
		return 0
	}
	return len(c.texts)
}

// GetText loads a single text row directly from the database without loading
// the full catalog.
func GetText(ctx context.Context, q Queryer, gameID, textID int64) (TextList, error) {
	if textID <= 0 {
		return TextList{}, fmt.Errorf("invalid text id %d", textID)
	}
	var tl TextList
	err := q.QueryRowContext(ctx,
		`SELECT COALESCE(text, ''), COALESCE(text_german, '') FROM texts WHERE game_id = ? AND id = ?`,
		gameID, textID,
	).Scan(&tl.EN, &tl.DE)
	if err != nil {
		return TextList{}, err
	}
	return tl, nil
}
