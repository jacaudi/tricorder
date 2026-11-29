package newval

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// TestNewval counts the fixes: RunWithSuggestedFixes compares only files with an
// edit, so a run that offers no fix at all would pass.
func TestNewval(t *testing.T) {
	fixed := 0
	for _, r := range analysistest.RunWithSuggestedFixes(t, filepath.Join(analysistest.TestData(), "go126"), Analyzer, "./...") {
		for _, d := range r.Diagnostics {
			if len(d.SuggestedFixes) > 0 {
				fixed++
			}
		}
	}
	if fixed != 11 {
		t.Errorf("diagnostics with a fix = %d, want 11", fixed)
	}
}

func TestNewvalBelowGate(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "go125"), Analyzer, "./...")
}
