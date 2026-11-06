package timeunit_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/timeunit"
)

func TestTimeunit(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), timeunit.Analyzer, "./...")
}

// TestTimeunitWithoutModule runs in GOPATH mode, where the pass's module has
// no path: a declaration in another package is skipped.
func TestTimeunitWithoutModule(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), timeunit.Analyzer, "use")
}
