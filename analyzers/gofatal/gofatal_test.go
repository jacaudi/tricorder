package gofatal_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/gofatal"
)

func TestGofatal(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), gofatal.Analyzer, "./...")
}
