package constbytes_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/constbytes"
)

func TestConstbytes(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), constbytes.Analyzer, "./...")
}
