package ctxname_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ctxname"
)

func TestCtxname(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ctxname.Analyzer, "./...")
}
