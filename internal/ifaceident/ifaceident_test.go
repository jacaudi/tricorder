package ifaceident

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportForeign reports, at every function declaration in the testdata,
// whether Foreign holds for it.
var reportForeign = &analysis.Analyzer{
	Name: "reportforeign",
	Doc:  "reports what ifaceident.Foreign finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				verdict := "not foreign"
				if Foreign(pass.Pkg, obj) {
					verdict = "foreign"
				}
				pass.Reportf(fn.Name.Pos(), "%s", verdict)
			}
		}
		return nil, nil
	},
}

func TestForeign(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportForeign, "./...")
}
