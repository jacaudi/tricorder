package enumstringer_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/enumstringer"
)

func TestEnumstringer(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), enumstringer.Analyzer, "./...")
}
