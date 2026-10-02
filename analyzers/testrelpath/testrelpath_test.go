package testrelpath_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testrelpath"
)

func TestTestrelpath(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), testrelpath.Analyzer, "./...")
}
