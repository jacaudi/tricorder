package optionident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportOptions reports, at every declared type and variable name, whether
// IsOption finds its type an option type of the package.
var reportOptions = &analysis.Analyzer{
	Name: "reportoptions",
	Doc:  "reports what optionident.IsOption finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				var names []*ast.Ident
				switch spec := n.(type) {
				case *ast.TypeSpec:
					names = []*ast.Ident{spec.Name}
				case *ast.ValueSpec:
					names = spec.Names
				}
				for _, id := range names {
					verdict := "not option"
					if IsOption(pass.Pkg, pass.TypesInfo.Defs[id].Type()) {
						verdict = "option"
					}
					pass.Reportf(id.Pos(), "%s", verdict)
				}
				return true
			})
		}
		return nil, nil
	},
}

func TestIsOption(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportOptions, "./...")
}
