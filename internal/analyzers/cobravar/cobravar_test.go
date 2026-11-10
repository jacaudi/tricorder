package cobravar

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCobravar(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "a")
}
