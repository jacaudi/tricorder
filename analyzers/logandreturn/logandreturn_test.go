package logandreturn_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/logandreturn"
)

func TestLogandreturn(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), logandreturn.Analyzer, "./...")
}
