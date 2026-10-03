package optionstyle_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/optionstyle"
)

func TestOptionstyle(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), optionstyle.Analyzer, "./...")
}
