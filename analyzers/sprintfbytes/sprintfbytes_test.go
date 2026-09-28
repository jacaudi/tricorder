package sprintfbytes_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sprintfbytes"
)

func TestSprintfbytes(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, filepath.Join(analysistest.TestData(), "go119"), sprintfbytes.Analyzer, "./...")
}

func TestSprintfbytesBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go118"), sprintfbytes.Analyzer, "./...")
}
