package persistflag_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/persistflag"
)

func TestPersistflag(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), persistflag.Analyzer, "a")
}
