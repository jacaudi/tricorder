package oncefunc

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestOncefunc(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), Analyzer, "./...")
}

func TestOncefuncBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), Analyzer, "./...")
}
