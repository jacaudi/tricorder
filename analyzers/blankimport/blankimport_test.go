package blankimport_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/blankimport"
)

func TestBlankimport(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), blankimport.Analyzer, "./...")
}
