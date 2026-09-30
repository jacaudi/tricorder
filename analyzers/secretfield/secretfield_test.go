package secretfield_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/secretfield"
)

func TestSecretfield(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), secretfield.Analyzer, "./...")
}
