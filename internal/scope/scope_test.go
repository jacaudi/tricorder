package scope

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportTestFiles reports, at its package clause, every file TestFiles
// returns. analysistest checks the list.
var reportTestFiles = &analysis.Analyzer{
	Name: "reporttestfiles",
	Doc:  "reports the files scope.TestFiles returns",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range TestFiles(pass) {
			pass.Reportf(f.Package, "test file")
		}
		return nil, nil
	},
}

func TestTestFiles(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportTestFiles, "./...")
}
