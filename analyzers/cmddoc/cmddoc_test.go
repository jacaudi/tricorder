package cmddoc

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCmddoc(t *testing.T) {
	// a has a correct module-root command and b a wrong one; the others are
	// named by their module path, not their directory (étoile is non-ASCII).
	for _, mod := range []string{"a", "b", "étoile", "renamedwrong", "vmod"} {
		analysistest.Run(t, filepath.Join(analysistest.TestData(), mod), Analyzer, "./...")
	}
}
