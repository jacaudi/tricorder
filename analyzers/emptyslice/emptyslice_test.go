package emptyslice_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/emptyslice"
)

func TestEmptyslice(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), emptyslice.Analyzer, "./...")
}
