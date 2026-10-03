package testpanic_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testpanic"
)

func TestTestpanic(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), testpanic.Analyzer, "./...")
}
