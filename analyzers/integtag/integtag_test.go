package integtag_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/jacaudi/tricorder/analyzers/integtag"
)

func TestIntegtag(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), integtag.Analyzer, "./...")
}

// TestIntegtagWithTag loads the fixtures as the baseline config does, with
// the integration tag set, so files that require the tag are in the pass.
func TestIntegtagWithTag(t *testing.T) {
	t.Setenv("GOFLAGS", "-tags=integration")
	results := analysistest.Run(t, filepath.Join(analysistest.TestData(), "tagged"), integtag.Analyzer, "./...")
	// Every fixture file needs the tag to load. Without it the pass is empty
	// and the run passes with nothing checked, so count the one finding.
	findings := 0
	for _, result := range results {
		findings += len(result.Diagnostics)
	}
	if findings != 1 {
		t.Errorf("got %d findings, want 1 (both_integration_test.go): the tagged fixtures were not loaded", findings)
	}
}
