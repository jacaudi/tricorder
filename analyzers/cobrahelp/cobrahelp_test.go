package cobrahelp_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobrahelp"
)

func TestCobrahelp(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobrahelp.Analyzer, "a")
}
