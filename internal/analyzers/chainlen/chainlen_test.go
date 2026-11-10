package chainlen

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestChainlen(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}
