package fatalloop

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestFatalloop(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "a")
}
