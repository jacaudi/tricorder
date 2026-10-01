package flagname_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/flagname"
)

func TestFlagname(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), flagname.Analyzer, "a")
}
