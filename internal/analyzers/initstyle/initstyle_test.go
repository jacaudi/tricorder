package initstyle

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestInitstyle(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}
