package blankvar_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/blankvar"
)

func TestBlankvar(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), blankvar.Analyzer, "./...")
}
