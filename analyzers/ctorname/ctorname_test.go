package ctorname_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ctorname"
)

func TestCtorname(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ctorname.Analyzer, "./...")
}
