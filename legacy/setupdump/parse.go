package main

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

type dumpStats struct {
	Tables int
	Rows   int
}

func importSQL(db *sql.DB, text string) (dumpStats, error) {
	tx, err := db.Begin()
	if err != nil {
		return dumpStats{}, err
	}
	defer tx.Rollback()

	var stats dumpStats
	stmts := splitStatements(text)
	for _, stmt := range stmts {
		s := strings.TrimSpace(stmt)
		if s == "" {
			continue
		}
		upper := strings.ToUpper(s)
		switch {
		case strings.HasPrefix(upper, "DROP TABLE"):
			continue
		case strings.HasPrefix(upper, "CREATE TABLE"):
			ddl, err := convertCreateTable(s)
			if err != nil {
				return stats, fmt.Errorf("convert CREATE TABLE: %w\n%s", err, s)
			}
			if _, err := tx.Exec(ddl); err != nil {
				return stats, fmt.Errorf("exec DDL: %w\n%s", err, ddl)
			}
			stats.Tables++
		case strings.HasPrefix(upper, "INSERT INTO"):
			tbl, cols, tuples, err := parseInsert(s)
			if err != nil {
				return stats, fmt.Errorf("parse INSERT: %w\n%.120s", err, s)
			}
			for _, vals := range tuples {
				var q string
				ph := strings.TrimSuffix(strings.Repeat("?, ", len(vals)), ", ")
				if len(cols) > 0 {
					q = fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", quote(tbl), strings.Join(cols, ", "), ph)
				} else {
					q = fmt.Sprintf("INSERT INTO %s VALUES (%s)", quote(tbl), ph)
				}
				if _, err := tx.Exec(q, vals...); err != nil {
					return stats, fmt.Errorf("insert into %s: %w", tbl, err)
				}
				stats.Rows++
			}
		}
	}
	return stats, tx.Commit()
}

// splitStatements splits a MySQL dump into semicolon-terminated statements,
// respecting single-quoted strings with backslash escapes and # / -- comments.
func splitStatements(text string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	lineStart := true

	for i := 0; i < len(text); i++ {
		c := text[i]
		if !inQuote && lineStart {
			if c == ' ' || c == '\t' || c == '\r' {
				continue
			}
			if c == '\n' {
				continue
			}
			if c == '#' || (c == '-' && i+1 < len(text) && text[i+1] == '-') {
				for i < len(text) && text[i] != '\n' {
					i++
				}
				continue
			}
		}
		if c == '\n' {
			lineStart = true
		} else if c != '\r' {
			lineStart = false
		}

		if inQuote {
			cur.WriteByte(c)
			if c == '\\' && i+1 < len(text) {
				i++
				cur.WriteByte(text[i])
				continue
			}
			if c == '\'' {
				if i+1 < len(text) && text[i+1] == '\'' {
					i++
					cur.WriteByte(text[i])
					continue
				}
				inQuote = false
			}
			continue
		}

		if c == '\'' {
			inQuote = true
			cur.WriteByte(c)
			continue
		}
		if c == ';' {
			if s := strings.TrimSpace(cur.String()); s != "" {
				out = append(out, s)
			}
			cur.Reset()
			lineStart = true
			continue
		}
		cur.WriteByte(c)
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		out = append(out, s)
	}
	return out
}

var (
	reCreateHeader = regexp.MustCompile(`(?is)^CREATE\s+TABLE\s+` + "`?" + `([A-Za-z0-9_]+)` + "`?" + `\s*\((.*)\)\s*(?:TYPE\s*=\s*\w+|ENGINE\s*=\s*\w+)?\s*$`)
	reTypeParen    = regexp.MustCompile(`(?i)\b(tinyint|smallint|mediumint|int|bigint|double|float|decimal|numeric|varchar|char|timestamp|enum|set)\s*\([^)]*\)`)
	reNoise        = regexp.MustCompile(`(?i)\b(auto_increment|unsigned|zerofill|binary)\b`)
)

func convertCreateTable(stmt string) (string, error) {
	m := reCreateHeader.FindStringSubmatch(stmt)
	if m == nil {
		return "", fmt.Errorf("unrecognized CREATE TABLE syntax")
	}
	tbl := m[1]
	body := m[2]

	parts := splitTopLevelCommas(body)
	var defs []string
	for _, p := range parts {
		line := strings.TrimSpace(p)
		if line == "" {
			continue
		}
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "PRIMARY KEY"):
			defs = append(defs, strings.ReplaceAll(line, "`", `"`))
		case strings.HasPrefix(upper, "UNIQUE"):
			// Drop optional index name before '('
			if idx := strings.Index(line, "("); idx >= 0 {
				defs = append(defs, "UNIQUE "+strings.ReplaceAll(line[idx:], "`", `"`))
			}
		case strings.HasPrefix(upper, "KEY "), strings.HasPrefix(upper, "INDEX "), strings.HasPrefix(upper, "FULLTEXT "):
			continue // skip MySQL inline non-unique KEY definitions
		default:
			defs = append(defs, convertColumnDef(line))
		}
	}
	return fmt.Sprintf("CREATE TABLE %s (\n  %s\n)", quote(tbl), strings.Join(defs, ",\n  ")), nil
}

func convertColumnDef(line string) string {
	line = strings.ReplaceAll(line, "`", `"`)
	// Extract column name and rest
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return line
	}
	colName := strings.Trim(fields[0], `"`)
	rest := strings.TrimSpace(line[len(fields[0]):])

	// Map MySQL type to SQLite affinity.
	rest = reTypeParen.ReplaceAllStringFunc(rest, func(tok string) string {
		low := strings.ToLower(tok)
		switch {
		case strings.HasPrefix(low, "tinyint"), strings.HasPrefix(low, "smallint"),
			strings.HasPrefix(low, "mediumint"), strings.HasPrefix(low, "int"),
			strings.HasPrefix(low, "bigint"):
			return "INTEGER"
		case strings.HasPrefix(low, "double"), strings.HasPrefix(low, "float"),
			strings.HasPrefix(low, "decimal"), strings.HasPrefix(low, "numeric"):
			return "REAL"
		default:
			return "TEXT"
		}
	})
	rest = reNoise.ReplaceAllString(rest, "")
	for _, kw := range []string{"longtext", "mediumtext", "tinytext", "datetime", "date", "time"} {
		re := regexp.MustCompile(`(?i)\b` + kw + `\b`)
		rest = re.ReplaceAllString(rest, "TEXT")
	}
	for _, kw := range []string{"longblob", "mediumblob", "tinyblob", "blob"} {
		re := regexp.MustCompile(`(?i)\b` + kw + `\b`)
		rest = re.ReplaceAllString(rest, "BLOB")
	}
	return quote(colName) + " " + strings.Join(strings.Fields(rest), " ")
}

func splitTopLevelCommas(s string) []string {
	var parts []string
	var cur strings.Builder
	depth := 0
	inQuote := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inQuote {
			cur.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				i++
				cur.WriteByte(s[i])
			} else if c == '\'' {
				inQuote = false
			}
			continue
		}
		switch c {
		case '\'':
			inQuote = true
			cur.WriteByte(c)
		case '(':
			depth++
			cur.WriteByte(c)
		case ')':
			depth--
			cur.WriteByte(c)
		case ',':
			if depth == 0 {
				parts = append(parts, cur.String())
				cur.Reset()
				continue
			}
			cur.WriteByte(c)
		default:
			cur.WriteByte(c)
		}
	}
	if strings.TrimSpace(cur.String()) != "" {
		parts = append(parts, cur.String())
	}
	return parts
}

var reInsertPrefix = regexp.MustCompile(`(?is)^INSERT\s+INTO\s+` + "`?" + `([A-Za-z0-9_]+)` + "`?" + `\s*(?:\(([^)]*)\))?\s*VALUES\s*(.*)$`)

func parseInsert(stmt string) (string, []string, [][]any, error) {
	m := reInsertPrefix.FindStringSubmatch(stmt)
	if m == nil {
		return "", nil, nil, fmt.Errorf("unrecognized INSERT syntax")
	}
	tbl := m[1]
	var cols []string
	if strings.TrimSpace(m[2]) != "" {
		for _, c := range strings.Split(m[2], ",") {
			cols = append(cols, quote(strings.Trim(strings.TrimSpace(c), "`\"")))
		}
	}
	tuples, err := parseTuples(m[3])
	return tbl, cols, tuples, err
}

func parseTuples(s string) ([][]any, error) {
	var tuples [][]any
	i := 0
	skipWS := func() {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\r' || s[i] == '\n') {
			i++
		}
	}
	for {
		skipWS()
		if i >= len(s) {
			break
		}
		if s[i] == ',' {
			i++
			continue
		}
		if s[i] != '(' {
			return nil, fmt.Errorf("expected '(' at offset %d", i)
		}
		i++ // skip '('
		var vals []any
		for {
			skipWS()
			if i >= len(s) {
				return nil, fmt.Errorf("unexpected EOF inside VALUES")
			}
			if s[i] == ')' {
				i++
				break
			}
			v, next, err := parseLiteral(s, i)
			if err != nil {
				return nil, err
			}
			vals = append(vals, v)
			i = next
			skipWS()
			if i < len(s) && s[i] == ',' {
				i++
				continue
			}
			if i < len(s) && s[i] == ')' {
				i++
				break
			}
			return nil, fmt.Errorf("expected ',' or ')' at offset %d", i)
		}
		tuples = append(tuples, vals)
	}
	return tuples, nil
}

func parseLiteral(s string, i int) (any, int, error) {
	if s[i] == '\'' {
		i++
		var b strings.Builder
		for i < len(s) {
			c := s[i]
			if c == '\\' && i+1 < len(s) {
				i++
				switch s[i] {
				case 'n':
					b.WriteByte('\n')
				case 'r':
					b.WriteByte('\r')
				case 't':
					b.WriteByte('\t')
				case '0':
					b.WriteByte(0)
				case '\'', '"', '\\':
					b.WriteByte(s[i])
				default:
					b.WriteByte(s[i])
				}
				i++
				continue
			}
			if c == '\'' {
				if i+1 < len(s) && s[i+1] == '\'' {
					b.WriteByte('\'')
					i += 2
					continue
				}
				return b.String(), i + 1, nil
			}
			b.WriteByte(c)
			i++
		}
		return nil, i, fmt.Errorf("unterminated string literal")
	}
	start := i
	for i < len(s) && s[i] != ',' && s[i] != ')' {
		i++
	}
	tok := strings.TrimSpace(s[start:i])
	if strings.EqualFold(tok, "NULL") {
		return nil, i, nil
	}
	return tok, i, nil
}

func quote(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}
