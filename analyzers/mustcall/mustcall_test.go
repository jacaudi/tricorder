package mustcall_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/mustcall"
)

func TestMustcall(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), mustcall.Analyzer, "./...")
}
