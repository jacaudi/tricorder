package sliceindex_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sliceindex"
)

func TestSliceindex(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), sliceindex.Analyzer, "./...")
}

// TestSliceindexRangeInt covers for i := range len(s), which needs Go 1.22.
func TestSliceindexRangeInt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), sliceindex.Analyzer, "./...")
}

func TestSliceindexBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), sliceindex.Analyzer, "./...")
}
