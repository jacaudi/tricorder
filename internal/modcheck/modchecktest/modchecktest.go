package modchecktest

import (
	"fmt"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// Report loads the fixture module testdata/<fixture> and runs rules over it,
// with disabled switched off.
func Report(t *testing.T, fixture string, rules []modcheck.Rule, disabled ...string) (*modcheck.Module, []modcheck.Finding) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", fixture), nil)
	if err != nil {
		t.Fatalf("Load(%s): %v", fixture, err)
	}
	findings, err := modcheck.Report(m, rules, disabled)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	return m, findings
}

// At renders a position as file:line:col, the file relative to the module's
// working directory.
func At(t *testing.T, m *modcheck.Module, pos token.Position) string {
	t.Helper()
	rel, err := filepath.Rel(m.WorkDir, pos.Filename)
	if err != nil {
		t.Fatalf("relative path of %s: %v", pos.Filename, err)
	}
	return fmt.Sprintf("%s:%d:%d", filepath.ToSlash(rel), pos.Line, pos.Column)
}
