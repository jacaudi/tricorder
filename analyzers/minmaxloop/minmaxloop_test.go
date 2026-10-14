package minmaxloop_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/minmaxloop"
)

func TestMinmaxloop(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), minmaxloop.Analyzer, "./...")
}

func TestMinmaxloopBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), minmaxloop.Analyzer, "./...")
}
