package panicident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/internal/objident"
)

// reportPanics reports, at every call to the builtin panic, whether
// Recovered finds a recover in a function around it. analysistest checks
// both.
var reportPanics = &analysis.Analyzer{
	Name: "reportpanics",
	Doc:  "reports each panic call and whether a function around it recovers",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || !objident.Builtin(pass.TypesInfo, call, "panic") {
					return true
				}
				if Recovered(pass.TypesInfo, stack) {
					pass.Reportf(call.Pos(), "panic: recovered")
				} else {
					pass.Reportf(call.Pos(), "panic: not recovered")
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestPanicident(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportPanics, "./...")
}
