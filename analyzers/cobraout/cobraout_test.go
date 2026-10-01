package cobraout_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobraout"
)

func TestCobraout(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobraout.Analyzer, "writes", "silence")
}
