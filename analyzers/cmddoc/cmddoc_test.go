package cmddoc_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cmddoc"
)

func TestCmddoc(t *testing.T) {
	// a has a correct module-root command and b a wrong one; the others are
	// named by their module path, not their directory (étoile is non-ASCII).
	for _, mod := range []string{"a", "b", "étoile", "renamedwrong", "vmod"} {
		analysistest.Run(t, filepath.Join(analysistest.TestData(), mod), cmddoc.Analyzer, "./...")
	}
}
