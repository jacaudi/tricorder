package reverseloop_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/reverseloop"
)

func TestReverseloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), reverseloop.Analyzer, "./...")
}

// TestReverseloopRangeInt covers for i := range len(s)/2, which needs Go 1.22.
func TestReverseloopRangeInt(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), reverseloop.Analyzer, "./...")
}

func TestReverseloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), reverseloop.Analyzer, "./...")
}
