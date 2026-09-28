package benchloop_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/benchloop"
)

func TestBenchloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go124"), benchloop.Analyzer, "./...")
}

func TestBenchloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go123"), benchloop.Analyzer, "./...")
}
