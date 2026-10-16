package sortedkeys_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/sortedkeys"
)

func TestSortedkeys(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go123"), sortedkeys.Analyzer, "./...")
}

func TestSortedkeysBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), sortedkeys.Analyzer, "./...")
}
