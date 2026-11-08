package examplefile_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/examplefile"
)

func TestExamplefile(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), examplefile.Analyzer, "./...")
}
