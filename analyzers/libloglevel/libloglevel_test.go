package libloglevel

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestLibloglevel(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}

// TestLibloglevelCheckoutUnderCmd runs on a module checked out under a cmd
// directory, with cmd in its module path: only a cmd directory inside the
// module counts.
func TestLibloglevelCheckoutUnderCmd(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "cmd", "lib"), Analyzer, "./...")
}
