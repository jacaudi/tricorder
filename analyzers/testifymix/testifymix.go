package testifymix

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports stdlib assertions in test files that import testify's
// assert or require package.
var Analyzer = &analysis.Analyzer{
	Name: "testifymix",
	Doc:  "reports a stdlib assertion (t.Error, t.Fatal, t.Fail and their variants) in a test file that imports testify's assert or require (go-standards §8.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-testifymix",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		if !importsTestify(pass, f) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if recv, name := testident.Method(pass.TypesInfo, call); recv != "" && isAssertion(name) {
				pass.Reportf(call.Pos(), "stdlib assertion t.%s in a file that uses testify; use assert or require throughout the file (go-standards §8.2)", name)
			}
			return true
		})
	}
	return nil, nil
}

// importsTestify reports whether f imports testify's assert or require
// package, under any name.
func importsTestify(pass *analysis.Pass, f *ast.File) bool {
	for _, spec := range f.Imports {
		name := pass.TypesInfo.PkgNameOf(spec)
		if name == nil {
			continue
		}
		switch name.Imported().Path() {
		case testident.AssertPath, testident.RequirePath:
			return true
		}
	}
	return false
}

// isAssertion reports whether name is a testing method that fails the test.
func isAssertion(name string) bool {
	switch name {
	case "Error", "Errorf", "Fatal", "Fatalf", "Fail", "FailNow":
		return true
	default:
		return false
	}
}
