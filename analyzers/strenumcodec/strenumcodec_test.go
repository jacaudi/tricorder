package strenumcodec_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/strenumcodec"
)

func TestStrenumcodec(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), strenumcodec.Analyzer, "./...")
}
