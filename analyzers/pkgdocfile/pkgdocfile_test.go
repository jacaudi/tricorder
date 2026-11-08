package pkgdocfile_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/pkgdocfile"
)

func TestPkgdocfile(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), pkgdocfile.Analyzer, "./...")
}
