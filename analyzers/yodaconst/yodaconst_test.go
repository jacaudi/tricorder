package yodaconst_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/yodaconst"
)

func TestYodaconst(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), yodaconst.Analyzer, "./...")
}
