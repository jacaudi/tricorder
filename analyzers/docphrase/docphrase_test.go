package docphrase_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/docphrase"
)

func TestDocphrase(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), docphrase.Analyzer, "./...")
}
