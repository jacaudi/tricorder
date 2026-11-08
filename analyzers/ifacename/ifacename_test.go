package ifacename_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/ifacename"
)

func TestIfacename(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), ifacename.Analyzer, "./...")
}
