package libpanic_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/libpanic"
)

func TestLibpanic(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), libpanic.Analyzer, "./...")
}
