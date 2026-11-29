package varident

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

// reportSoleValues reports, at the argument of every probe(x) call, the
// expression SoleValue finds for x in the enclosing function declaration's
// body, and at the argument of every probeIn(x) call, what it finds in the
// body of the function literal around the call. analysistest checks both.
var reportSoleValues = &analysis.Analyzer{
	Name: "reportsolevalues",
	Doc:  "reports the value varident.SoleValue finds for each probed variable",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				reportProbes(pass, fd.Body, "probe")
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if lit, ok := n.(*ast.FuncLit); ok {
						reportProbes(pass, lit.Body, "probeIn")
					}
					return true
				})
			}
		}
		return nil, nil
	},
}

// reportProbes reports what SoleValue finds in body for the argument of each
// call under body to the function called name.
func reportProbes(pass *analysis.Pass, body *ast.BlockStmt, name string) {
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		if fun, ok := call.Fun.(*ast.Ident); !ok || fun.Name != name {
			return true
		}
		id, ok := call.Args[0].(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := pass.TypesInfo.Uses[id].(*types.Var)
		if !ok {
			return true
		}
		if value := SoleValue(pass.TypesInfo, body, v); value != nil {
			pass.Reportf(id.Pos(), "value %s", types.ExprString(value))
		} else {
			pass.Reportf(id.Pos(), "no sole value")
		}
		return true
	})
}

func TestSoleValue(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportSoleValues, "./...")
}

// reportEscapes reports, at the variable of every probe(v) call (v, or a
// field or element of v), whether Escapes finds it escaped in its file.
var reportEscapes = &analysis.Analyzer{
	Name: "reportescapes",
	Doc:  "reports whether varident.Escapes finds each probed variable escaped",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			escaped := Escapes(pass.TypesInfo, f)
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					return true
				}
				if fun, ok := call.Fun.(*ast.Ident); !ok || fun.Name != "probe" {
					return true
				}
				root := call.Args[0]
				for {
					switch e := root.(type) {
					case *ast.SelectorExpr:
						root = e.X
						continue
					case *ast.IndexExpr:
						root = e.X
						continue
					}
					break
				}
				id, ok := root.(*ast.Ident)
				if !ok {
					return true
				}
				if escaped[pass.TypesInfo.Uses[id]] {
					pass.Reportf(call.Pos(), "escaped")
				} else {
					pass.Reportf(call.Pos(), "not escaped")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestEscapes(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "escapes"), reportEscapes, "./...")
}

func TestAssignedOnce(t *testing.T) {
	tests := []struct {
		name string
		fn   string // a function h whose variable x is checked
		want bool
	}{
		{name: "var_then_assign", fn: "func h() { var x int; x = f(); _ = x }", want: true},
		{name: "multi_value", fn: "func h() { var x int; var err error; x, err = g(); _, _ = x, err }", want: true},
		{name: "grouped_var", fn: "func h() { var (x int; err error); x, err = g(); _, _ = x, err }", want: true},
		{name: "define", fn: "func h() { x := f(); _ = x }", want: true},
		{name: "never_assigned", fn: "func h() { var x int; _ = x }", want: false},
		{name: "declared_with_value", fn: "func h() { var x = 1; x = f(); _ = x }", want: false},
		{name: "assigned_twice", fn: "func h() { var x int; x = f(); x = f(); _ = x }", want: false},
		{name: "in_closure_too", fn: "func h() { var x int; x = f(); func() { x = 2 }(); _ = x }", want: false},
		{name: "range", fn: "func h() { var x int; x = f(); for x = range 3 {}; _ = x }", want: false},
		{name: "inc", fn: "func h() { var x int; x = f(); x++ }", want: false},
		{name: "address", fn: "func h() { var x int; x = f(); p := &x; _ = p }", want: false},
		{name: "parameter", fn: "func h(x int) { x = f(); _ = x }", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "p.go", "package p\n\nfunc f() int { return 0 }\n\nfunc g() (int, error) { return 0, nil }\n\n"+tt.fn+"\n", 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
			if _, err := new(types.Config).Check("p", fset, []*ast.File{file}, info); err != nil {
				t.Fatal(err)
			}
			var x *types.Var
			for id, obj := range info.Defs {
				if v, ok := obj.(*types.Var); ok && id.Name == "x" {
					x = v
				}
			}
			if x == nil {
				t.Fatal("no variable x")
			}
			h, ok := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			if !ok {
				t.Fatal("the last declaration is not func h")
			}
			if got := AssignedOnce(info, h.Body, x); got != tt.want {
				t.Errorf("AssignedOnce(x) = %t, want %t", got, tt.want)
			}
		})
	}
}
