package printfstyle_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/printfstyle"
)

func TestPrintfstyle(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), printfstyle.Analyzer, "./...")
}
