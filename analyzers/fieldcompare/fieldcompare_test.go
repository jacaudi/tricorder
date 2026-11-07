package fieldcompare_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/fieldcompare"
)

func TestFieldcompare(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), fieldcompare.Analyzer, "./...")
}
