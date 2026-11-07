package subtestname_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/subtestname"
)

func TestSubtestname(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), subtestname.Analyzer, "./...")
}
