package testpanic

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/panicident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports panics in test files.
var Analyzer = &analysis.Analyzer{
	Name: "testpanic",
	Doc: `reports a panic in a test file outside functions that recover it

panic in a test file outside recovering functions → t.Fatal / t.FailNow

(Uber Go style: don't panic)`,
	URL: rulesurl.TR("testpanic"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && objident.Builtin(pass.TypesInfo, call, "panic") && !panicident.Recovered(pass.TypesInfo, stack) {
				pass.Reportf(call.Pos(), "panic in a test; use t.Fatal or t.FailNow (Uber Go style: don't panic)")
			}
			return true
		})
	}
	return nil, nil
}
