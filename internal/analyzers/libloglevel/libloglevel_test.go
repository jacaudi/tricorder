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

// TestLibloglevelApplication runs with the application setting: a package
// under an internal element of its module path is application code.
func TestLibloglevelApplication(t *testing.T) {
	setApplication(t, "true")
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "app"), Analyzer, "./...")
}

func setApplication(t *testing.T, value string) {
	t.Helper()
	if err := Analyzer.Flags.Set("application", value); err != nil {
		t.Fatalf("set application: %v", err)
	}
	t.Cleanup(func() {
		if err := Analyzer.Flags.Set("application", "false"); err != nil {
			t.Error(err)
		}
	})
}
