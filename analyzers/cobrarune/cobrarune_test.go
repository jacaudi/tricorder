package cobrarune_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/cobrarune"
)

func TestCobrarune(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), cobrarune.Analyzer, "a")
}
