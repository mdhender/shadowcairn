package sim

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// TestSQLMatchesMigratedSchema prepares every SQL string literal in the package
// against the migrated database. Many callers ignore query errors, so a wrong
// table or column name would otherwise fail silently at runtime.
func TestSQLMatchesMigratedSchema(t *testing.T) {
	db, _ := copyAppDBToTemp(t)
	ctx := context.Background()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	sqlRe := regexp.MustCompile(`(?is)^\s*(SELECT|UPDATE|INSERT|DELETE|WITH)\b`)
	fset := token.NewFileSet()
	checked := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(af, func(nd ast.Node) bool {
			lit, ok := nd.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			// Literals with % are fmt templates; their table names are filled in at runtime.
			if err != nil || !sqlRe.MatchString(s) || strings.Contains(s, "%") {
				return true
			}
			checked++
			stmt, err := db.PrepareContext(ctx, s)
			if err != nil {
				t.Errorf("%s: %v", fset.Position(lit.Pos()), err)
				return true
			}
			stmt.Close()
			return true
		})
	}
	if checked < 100 {
		t.Fatalf("checked only %d SQL statements; the literal scan is broken", checked)
	}
}
