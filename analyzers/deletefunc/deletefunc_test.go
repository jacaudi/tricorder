package deletefunc

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestDeletefunc(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go121"), Analyzer, "./...")
}

// TestDeletefuncPerIteration covers conditions with function literals, which
// are judged only from Go 1.22, when each iteration has its own k and v.
func TestDeletefuncPerIteration(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go122"), Analyzer, "./...")
}

func TestDeletefuncBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go120"), Analyzer, "./...")
}
