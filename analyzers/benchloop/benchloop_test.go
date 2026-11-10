package benchloop

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestBenchloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go124"), Analyzer, "./...")
}

func TestBenchloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go123"), Analyzer, "./...")
}
