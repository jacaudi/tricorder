package versionvars

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestVersionvars(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}

// TestExemptModulePath checks that an exempt element in the module path
// itself, not only below the module root, exempts a main package.
func TestExemptModulePath(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "b"), Analyzer, "./...")
}
