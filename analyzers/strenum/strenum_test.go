package strenum_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/strenum"
)

func TestStrenum(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), strenum.Analyzer, "./...")
}
