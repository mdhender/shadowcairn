package sim

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoSilentlyDiscardedErrors fails on an error result assigned to _ or
// dropped by a bare call unless a comment on the same line or the line above
// says why. A discarded database error lets a failed write report success.
func TestNoSilentlyDiscardedErrors(t *testing.T) {
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if _, err := conf.Check("app/game/sim", fset, files, info); err != nil {
		t.Fatal(err)
	}

	errType := types.Universe.Lookup("error").Type()
	isErr := func(tv types.Type) bool { return types.Identical(tv, errType) }
	results := func(e ast.Expr) []types.Type {
		tv, ok := info.Types[e]
		if !ok {
			return nil
		}
		if tup, ok := tv.Type.(*types.Tuple); ok {
			out := make([]types.Type, tup.Len())
			for i := range out {
				out[i] = tup.At(i).Type()
			}
			return out
		}
		return []types.Type{tv.Type}
	}

	for _, f := range files {
		commented := map[int]bool{}
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				commented[fset.Position(c.Pos()).Line] = true
			}
		}
		explained := func(pos token.Pos) bool {
			line := fset.Position(pos).Line
			return commented[line] || commented[line-1]
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch s := n.(type) {
			case *ast.AssignStmt:
				var types []types.Type
				if len(s.Rhs) == 1 && len(s.Lhs) > 1 {
					types = results(s.Rhs[0])
				} else {
					for _, r := range s.Rhs {
						types = append(types, results(r)...)
					}
				}
				for i, l := range s.Lhs {
					if id, ok := l.(*ast.Ident); ok && id.Name == "_" && i < len(types) && isErr(types[i]) && !explained(s.Pos()) {
						t.Errorf("%s: error discarded without a reason", fset.Position(s.Pos()))
					}
				}
			case *ast.ExprStmt:
				call, ok := s.X.(*ast.CallExpr)
				if !ok {
					return true
				}
				rs := results(call)
				if len(rs) > 0 && isErr(rs[len(rs)-1]) && !explained(s.Pos()) {
					t.Errorf("%s: error ignored without a reason", fset.Position(s.Pos()))
				}
			}
			return true
		})
	}
}
