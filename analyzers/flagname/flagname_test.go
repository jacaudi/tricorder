package flagname

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestFlagname(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "a")
}
