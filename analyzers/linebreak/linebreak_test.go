package linebreak_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/linebreak"
)

func TestLinebreak(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), linebreak.Analyzer, "./...")
}
