package printfname_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/printfname"
)

func TestPrintfname(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), printfname.Analyzer, "./...")
}
