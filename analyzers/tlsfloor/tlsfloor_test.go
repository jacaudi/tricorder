package tlsfloor_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/tlsfloor"
)

func TestTlsfloor(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), tlsfloor.Analyzer, "./...")
}
