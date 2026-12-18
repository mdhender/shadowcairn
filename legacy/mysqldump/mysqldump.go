// Package mysqldump reads the statements and INSERT rows of a phpMyAdmin
// MySQL dump, such as the legacy setup and website databases.
package mysqldump

import (
	"fmt"
	"regexp"
	"strings"
)

// Statements splits a MySQL dump into semicolon-terminated statements,
// respecting single-quoted strings with backslash escapes and # / -- comments.
func Statements(text string) []string {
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

var reInsertPrefix = regexp.MustCompile(`(?is)^INSERT\s+INTO\s+` + "`?" + `([A-Za-z0-9_]+)` + "`?" + `\s*(?:\(([^)]*)\))?\s*VALUES\s*(.*)$`)

// ParseInsert reads an INSERT statement's table, its column names (none when
// the statement lists no columns) and its rows. Strings are unescaped, NULL is
// nil, and other values are left as their literal text.
func ParseInsert(stmt string) (string, []string, [][]any, error) {
	m := reInsertPrefix.FindStringSubmatch(stmt)
	if m == nil {
		return "", nil, nil, fmt.Errorf("unrecognized INSERT syntax")
	}
	tbl := m[1]
	var cols []string
	if strings.TrimSpace(m[2]) != "" {
		for _, c := range strings.Split(m[2], ",") {
			cols = append(cols, strings.Trim(strings.TrimSpace(c), "`\""))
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
