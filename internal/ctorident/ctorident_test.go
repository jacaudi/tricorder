package ctorident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportLibrary reports, at every function declaration Library accepts,
// "<name> is a library constructor". analysistest checks the list; a
// declaration with no want comment must not be one.
var reportLibrary = &analysis.Analyzer{
	Name: "reportlibrary",
	Doc:  "reports what ctorident.Library finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && Library(pass.Pkg, fn) {
					pass.Reportf(fn.Name.Pos(), "%s is a library constructor", fn.Name.Name)
				}
			}
		}
		return nil, nil
	},
}

func TestLibrary(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportLibrary, "./...")
}
