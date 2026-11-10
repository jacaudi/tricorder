package reverseloop

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestReverseloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), Analyzer, "./...")
}

// TestReverseloopRangeInt covers for i := range len(s)/2, which needs Go 1.22.
func TestReverseloopRangeInt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), Analyzer, "./...")
}

func TestReverseloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), Analyzer, "./...")
}
