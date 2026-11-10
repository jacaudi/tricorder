package assertreuse

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAssertreuse(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "a")
}
