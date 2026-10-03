package versionvars_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/versionvars"
)

func TestVersionvars(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), versionvars.Analyzer, "./...")
}

// TestExemptModulePath checks that an exempt element in the module path
// itself, not only below the module root, exempts a main package.
func TestExemptModulePath(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "b"), versionvars.Analyzer, "./...")
}
