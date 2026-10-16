package oncefunc_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/oncefunc"
)

func TestOncefunc(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), oncefunc.Analyzer, "./...")
}

func TestOncefuncBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), oncefunc.Analyzer, "./...")
}
