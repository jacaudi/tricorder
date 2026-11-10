package enumgroup_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/enumgroup"
)

func TestEnumgroup(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), enumgroup.Analyzer, "./...")
}
