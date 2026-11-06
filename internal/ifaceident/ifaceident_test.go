package ifaceident

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportMatches reports, at every function declaration in the testdata,
// whether Foreign and Local hold for it.
var reportMatches = &analysis.Analyzer{
	Name: "reportmatches",
	Doc:  "reports what ifaceident.Foreign and ifaceident.Local find",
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
				foreign, local := "not foreign", "not local"
				if Foreign(pass.Pkg, obj) {
					foreign = "foreign"
				}
				if Local(pass.Pkg, obj) {
					local = "local"
				}
				pass.Reportf(fn.Name.Pos(), "%s, %s", foreign, local)
			}
		}
		return nil, nil
	},
}

func TestMatches(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportMatches, "./...")
}
