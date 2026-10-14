package stmtident

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportLoops reports, at every for and range statement, whether
// VisitIndexLoop recognizes it, with the index, slice and value it finds.
var reportLoops = &analysis.Analyzer{
	Name: "reportloops",
	Doc:  "reports what stmtident finds for each loop",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.ForStmt:
					pass.Reportf(n.Pos(), "%s", describe(pass.TypesInfo, n))
				case *ast.RangeStmt:
					pass.Reportf(n.Pos(), "%s", describe(pass.TypesInfo, n))
				}
				return true
			})
		}
		return nil, nil
	},
}

func describe(info *types.Info, stmt ast.Stmt) string {
	loop, ok := VisitIndexLoop(info, stmt)
	if !ok {
		return "not index loop"
	}
	desc := "index loop " + loop.Index.Name + " over " + types.ExprString(loop.Slice)
	if loop.Value != nil {
		desc += " value " + loop.Value.Name
	}
	return desc
}

func TestIndexLoops(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportLoops, "./...")
}

func TestIsVarNilObject(t *testing.T) {
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	if IsVar(info, ast.NewIdent("x"), nil) {
		t.Error("IsVar(info, x, nil) = true for an unresolved identifier, want false")
	}
}

// reportLists reports, at the first statement of every non-empty list Lists
// finds, the length of the list.
var reportLists = &analysis.Analyzer{
	Name: "reportlists",
	Doc:  "reports each statement list stmtident.Lists finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			Lists(f, func(list []ast.Stmt) {
				if len(list) > 0 {
					pass.Reportf(list[0].Pos(), "list of %d", len(list))
				}
			})
		}
		return nil, nil
	},
}

func TestLists(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "lists"), reportLists, "./...")
}

func TestMentions(t *testing.T) {
	const src = `package p

var i, j int
var s []int
var ss [][]int
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		expr string
		want bool
	}{
		{"i", true},
		{"(i)", true},
		{"len(s)", false},
		{"ss[i]", true},
		{"ss[j]", false},
		{"i+len(ss[j])", true}, // later identifiers that miss must not clear the hit
		{"func() int { return i }()", true},
		{"0", false},
	}
	for _, tt := range tests {
		e, err := parser.ParseExpr(tt.expr)
		if err != nil {
			t.Fatalf("ParseExpr(%q): %v", tt.expr, err)
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
		if err := types.CheckExpr(fset, pkg, token.NoPos, e, info); err != nil {
			t.Fatalf("CheckExpr(%q): %v", tt.expr, err)
		}
		if got := Mentions(info, e, pkg.Scope().Lookup("i")); got != tt.want {
			t.Errorf("Mentions(%q, i) = %v, want %v", tt.expr, got, tt.want)
		}
	}
}
