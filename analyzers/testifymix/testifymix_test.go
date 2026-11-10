package testifymix

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTestifymix(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "a")
}
