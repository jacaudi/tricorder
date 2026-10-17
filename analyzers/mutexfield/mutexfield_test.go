package mutexfield_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/mutexfield"
)

func TestMutexfield(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), mutexfield.Analyzer, "./...")
}
