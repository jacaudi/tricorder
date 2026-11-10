package refrecv

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestRefrecv(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}
