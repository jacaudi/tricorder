package ctxtype_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ctxtype"
)

func TestCtxtype(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ctxtype.Analyzer, "./...")
}
