package testdouble_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testdouble"
)

func TestTestdouble(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), testdouble.Analyzer, "./...")
}
