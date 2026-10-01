package flagident

import (
	"go/ast"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportDefiners reports the name argument of every definer call, and its
// shorthand argument when there is one, so analysistest can check Definer.
var reportDefiners = &analysis.Analyzer{
	Name: "reportdefiners",
	Doc:  "reports the name and shorthand arguments flagident.Definer finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				name, shorthand, ok := Definer(pass, call)
				if !ok {
					return true
				}
				pass.Reportf(name.Pos(), "name")
				if shorthand != nil {
					pass.Reportf(shorthand.Pos(), "shorthand")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestDefiner(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), reportDefiners, "a")
}
