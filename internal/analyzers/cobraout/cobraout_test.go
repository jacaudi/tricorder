package cobraout

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCobraout(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "writes", "silence")
}
