package sigchan_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sigchan"
)

func TestSigchan(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), sigchan.Analyzer, "./...")
}
