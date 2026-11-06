package boundarycopy_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/boundarycopy"
)

func TestBoundarycopy(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), boundarycopy.Analyzer, "./...")
}

func TestBoundarycopyBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), boundarycopy.Analyzer, "./...")
}
