package cobravar_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobravar"
)

func TestCobravar(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobravar.Analyzer, "a")
}
