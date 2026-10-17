package errstrcmp_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/errstrcmp"
)

func TestErrstrcmp(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), errstrcmp.Analyzer, "./...")
}
