package timeunit

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTimeunit(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}

// TestTimeunitWithoutModule runs in GOPATH mode, where the pass's module has
// no path: a declaration in another package is skipped.
func TestTimeunitWithoutModule(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "use")
}
