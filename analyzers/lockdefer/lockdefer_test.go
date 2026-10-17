package lockdefer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/lockdefer"
)

func TestLockdefer(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), lockdefer.Analyzer, "./...")
}
