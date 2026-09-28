package chandir_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/chandir"
)

func TestChandir(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), chandir.Analyzer, "./...")
}
