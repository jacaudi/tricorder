package varident

import (
	"go/ast"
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
