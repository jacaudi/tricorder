package clearloop

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestClearloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), Analyzer, "./...")
}

// TestClearloopRangeInt covers for i := range len(s), which needs Go 1.22.
func TestClearloopRangeInt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), Analyzer, "./...")
}

func TestClearloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), Analyzer, "./...")
}
