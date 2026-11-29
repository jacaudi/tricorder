package txrollback

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTxrollback(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}
