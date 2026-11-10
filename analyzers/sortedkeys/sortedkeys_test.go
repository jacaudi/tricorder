package sortedkeys

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestSortedkeys(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go123"), Analyzer, "./...")
}

func TestSortedkeysBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), Analyzer, "./...")
}
