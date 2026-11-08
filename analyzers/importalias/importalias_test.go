package importalias_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/importalias"
)

func TestImportalias(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), importalias.Analyzer, "./...")
}
