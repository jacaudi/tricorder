package subtestname

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestSubtestname(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), Analyzer, "./...")
}

// TestSubtestnameFix checks the one fix, spaces to underscores in a string
// literal, and the names it leaves alone.
// RunWithSuggestedFixes compares only files with an edit, so the count keeps
// a run that offers no fix at all from passing.
func TestSubtestnameFix(t *testing.T) {
	fixed := 0
	for _, r := range analysistest.RunWithSuggestedFixes(t, filepath.Join(analysistest.TestData(), "fix"), Analyzer, "./...") {
		for _, d := range r.Diagnostics {
			if len(d.SuggestedFixes) > 0 {
				fixed++
			}
		}
	}
	if fixed != 6 {
		t.Errorf("diagnostics with a fix = %d, want 6", fixed)
	}
}
