package typednilerr_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/typednilerr"
)

func TestTypednilerr(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), typednilerr.Analyzer, "./...")
}
