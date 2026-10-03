package fatalloop_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/fatalloop"
)

func TestFatalloop(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fatalloop.Analyzer, "a")
}
