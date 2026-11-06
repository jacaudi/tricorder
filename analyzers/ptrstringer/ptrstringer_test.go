package ptrstringer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ptrstringer"
)

func TestPtrstringer(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ptrstringer.Analyzer, "./...")
}
