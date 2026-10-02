package testifymix_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/testifymix"
)

func TestTestifymix(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testifymix.Analyzer, "a")
}
