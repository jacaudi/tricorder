package golife_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/golife"
)

func TestGolife(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), golife.Analyzer, "./...")
}
