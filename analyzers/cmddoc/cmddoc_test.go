package cmddoc_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cmddoc"
)

func TestCmddoc(t *testing.T) {
	// a has a correct module-root command, b a wrong one, and étoile one whose
	// directory starts with a multi-byte letter.
	for _, mod := range []string{"a", "b", "étoile"} {
		analysistest.Run(t, filepath.Join(analysistest.TestData(), mod), cmddoc.Analyzer, "./...")
	}
}
