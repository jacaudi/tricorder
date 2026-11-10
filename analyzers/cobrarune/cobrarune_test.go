package cobrarune

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCobrarune(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "a")
}
