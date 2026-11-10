package boundarycopy

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestBoundarycopy(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}

func TestBoundarycopyBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), Analyzer, "./...")
}
