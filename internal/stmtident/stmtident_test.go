package stmtident

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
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
	if loop.Array {
		desc += " array"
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
			t.Errorf("ParseExpr(%q): %v", tt.expr, err)
			continue
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
		if err := types.CheckExpr(fset, pkg, token.NoPos, e, info); err != nil {
			t.Errorf("CheckExpr(%q): %v", tt.expr, err)
			continue
		}
		if got := Mentions(info, e, pkg.Scope().Lookup("i")); got != tt.want {
			t.Errorf("Mentions(%q, i) = %v, want %v", tt.expr, got, tt.want)
		}
	}
}

// TestMentionsStatements checks Mentions on statement nodes, which is how a
// rule asks whether a variable is used in the rest of a block.
func TestMentionsStatements(t *testing.T) {
	const src = `package p

var i, j int

func f() {
	_ = j
	if j > 0 {
		_ = func() int { return i }
	}
	_ = j
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	fn, ok := file.Decls[1].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("Decls[1] is %T, want *ast.FuncDecl", file.Decls[1])
	}
	list := fn.Body.List
	i, j := pkg.Scope().Lookup("i"), pkg.Scope().Lookup("j")
	tests := []struct {
		name string
		stmt ast.Stmt
		obj  types.Object
		want bool
	}{
		{"if_reads_j", list[1], j, true},
		{"if_reads_i_in_literal", list[1], i, true},
		{"first_assignment_skips_i", list[0], i, false},
		{"last_assignment_reads_j", list[2], j, true},
		{"last_assignment_skips_i", list[2], i, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mentions(info, tt.stmt, tt.obj); got != tt.want {
				t.Errorf("Mentions(%s) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestHasGoto(t *testing.T) {
	tests := []struct {
		body string
		want bool
	}{
		{"again: x++; if x < 3 { goto again }", true},
		{"func() { goto end; end: }()", true}, // a goto in a nested literal counts
		{"outer: for { break outer }", false},
		{"outer: for { continue outer }", false},
		{"for { break }", false},
	}
	for _, tt := range tests {
		src := "package p\nfunc f(x int) {\n" + tt.body + "\n}\n"
		file, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
		if err != nil {
			t.Errorf("ParseFile(%q): %v", tt.body, err)
			continue
		}
		fn, ok := file.Decls[0].(*ast.FuncDecl)
		if !ok {
			t.Errorf("Decls[0] is %T, want *ast.FuncDecl", file.Decls[0])
			continue
		}
		if got := HasGoto(fn.Body); got != tt.want {
			t.Errorf("HasGoto(%q) = %v, want %v", tt.body, got, tt.want)
		}
	}
}

func TestBody(t *testing.T) {
	a, b := &ast.ExprStmt{X: ast.NewIdent("a")}, &ast.ExprStmt{X: ast.NewIdent("b")}
	list := []ast.Stmt{a, b}
	tests := []struct {
		name string
		n    ast.Node
		want []ast.Stmt
		ok   bool
	}{
		{"block", &ast.BlockStmt{List: list}, list, true},
		{"case clause", &ast.CaseClause{Body: list}, list, true},
		{"select clause", &ast.CommClause{Body: list}, list, true},
		{"empty block", &ast.BlockStmt{}, nil, true},
		{"if statement", &ast.IfStmt{Body: &ast.BlockStmt{List: list}}, nil, false},
		{"expression statement", a, nil, false},
	}
	for _, tt := range tests {
		got, ok := Body(tt.n)
		if ok != tt.ok || !slices.Equal(got, tt.want) {
			t.Errorf("Body(%s) = %v, %v; want %v, %v", tt.name, got, ok, tt.want, tt.ok)
		}
	}
}
