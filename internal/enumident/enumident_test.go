package enumident

import (
	"go/ast"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportEnums reports every type EnumType finds, so analysistest can check
// the D30 detection directly. It passes every GenDecl, so the fixture's var
// and type declarations prove EnumType ignores them.
var reportEnums = &analysis.Analyzer{
	Name: "reportenums",
	Doc:  "reports every sequential iota enum type enumident.EnumType finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok {
					continue
				}
				if tn := EnumType(pass, gd); tn != nil {
					pass.Reportf(tn.Pos(), "enum %s", tn.Name())
				}
			}
		}
		return nil, nil
	},
}

func TestEnumType(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportEnums, "./...")
}
