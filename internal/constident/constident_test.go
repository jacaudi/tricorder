package constident

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportConstants reports what String and IsTrue find for the argument of
// every probe(x) call, so analysistest can check both.
var reportConstants = &analysis.Analyzer{
	Name: "reportconstants",
	Doc:  "reports the constant constident finds for each probed expression",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 1 {
					return true
				}
				if fun, ok := call.Fun.(*ast.Ident); !ok || fun.Name != "probe" {
					return true
				}
				arg := call.Args[0]
				switch s, isString := String(pass.TypesInfo, arg); {
				case isString:
					pass.Reportf(arg.Pos(), "string %q", s)
				case IsTrue(pass.TypesInfo, arg):
					pass.Reportf(arg.Pos(), "true")
				default:
					pass.Reportf(arg.Pos(), "neither")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestStringAndIsTrue(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportConstants, "./...")
}

func TestNilExpression(t *testing.T) {
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if s, ok := String(info, nil); ok || s != "" {
		t.Errorf("String(info, nil) = %q, %t; want \"\", false", s, ok)
	}
	if IsTrue(info, nil) {
		t.Error("IsTrue(info, nil) = true, want false")
	}
}
