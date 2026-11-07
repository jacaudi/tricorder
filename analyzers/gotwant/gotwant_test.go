package gotwant_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/gotwant"
)

func TestGotwant(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), gotwant.Analyzer, "./...")
}
