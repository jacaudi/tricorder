package testident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportMethods reports, at every call Method recognises, the receiver kind
// and the method name it returns, and at every function parameter IsPtr
// accepts for T or B, "is T" or "is B". analysistest checks both; a call or
// parameter with no want comment must produce nothing.
var reportMethods = &analysis.Analyzer{
	Name: "reportmethods",
	Doc:  "reports what testident.Method and testident.IsPtr find",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.CallExpr:
					if recv, name := Method(pass.TypesInfo, n); recv != "" {
						pass.Reportf(n.Pos(), "%s %s", recv, name)
					}
				case *ast.FuncType:
					for _, field := range n.Params.List {
						for _, recv := range []Receiver{T, B} {
							if IsPtr(pass.TypesInfo.TypeOf(field.Type), recv) {
								pass.Reportf(field.Pos(), "is %s", recv)
							}
						}
					}
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestMethodAndIsPtr(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportMethods, "./...")
}

// reportCanStop reports, at every call canstop(e) in the testdata, whether
// CanStop accepts e's type.
var reportCanStop = &analysis.Analyzer{
	Name: "reportcanstop",
	Doc:  "reports what testident.CanStop finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "canstop" {
					verdict := "cannot stop"
					if CanStop(pass.TypesInfo.TypeOf(call.Args[0])) {
						verdict = "can stop"
					}
					pass.Reportf(call.Pos(), "%s", verdict)
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestCanStop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "stop"), reportCanStop, "./...")
}
