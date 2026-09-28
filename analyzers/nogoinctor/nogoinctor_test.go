package nogoinctor_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/nogoinctor"
)

func TestNogoinctor(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), nogoinctor.Analyzer, "./...")
}
