package canonmethod_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/canonmethod"
)

func TestCanonmethod(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), canonmethod.Analyzer, "./...")
}
