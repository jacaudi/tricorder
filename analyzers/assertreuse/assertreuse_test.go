package assertreuse_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/assertreuse"
)

func TestAssertreuse(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), assertreuse.Analyzer, "a")
}
