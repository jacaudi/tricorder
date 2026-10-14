package appendclone_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/appendclone"
)

func TestAppendclone(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), appendclone.Analyzer, "./...")
}

func TestAppendcloneBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), appendclone.Analyzer, "./...")
}
