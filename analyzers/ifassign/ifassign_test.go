package ifassign_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ifassign"
)

func TestIfassign(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ifassign.Analyzer, "./...")
}
