package errstring_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/errstring"
)

func TestErrstring(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), errstring.Analyzer, "./...")
}
