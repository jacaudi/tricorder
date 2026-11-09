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

func TestIsTestFilename(t *testing.T) {
	tests := []struct {
		name string
		file string
		want bool
	}{
		{"test-file", "x_test.go", true},
		{"full-path", "/a/b/pkg/x_test.go", true},
		{"bare-suffix", "_test.go", true},
		{"production-file", "x.go", false},
		{"trailing-extension", "_test.go.orig", false},
		{"no-underscore", "test.go", false},
		{"upper-case-suffix", "x_TEST.go", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsTestFilename(tt.file); got != tt.want {
				t.Errorf("IsTestFilename(%q) = %v, want %v", tt.file, got, tt.want)
			}
		})
	}
}
