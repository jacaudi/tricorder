package ifaceowner

import (
	"fmt"
	"go/token"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// report runs ifaceowner over the fixture module under testdata, with the rules
// named in disabled switched off. singleimpl and localiface are stubs that
// report nothing: Report only accepts a --disable name that is a registered
// rule, and the rule packages never import one another.
func report(t *testing.T, fixture string, disabled ...string) (*modcheck.Module, []modcheck.Finding) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", fixture), nil)
	if err != nil {
		t.Fatalf("Load(%s): %v", fixture, err)
	}
	rules := []modcheck.Rule{
		New(),
		{Name: "localiface", Run: func(*modcheck.Module) []modcheck.Finding { return nil }},
		{Name: "singleimpl", Run: func(*modcheck.Module) []modcheck.Finding { return nil }},
	}
	findings, err := modcheck.Report(m, rules, disabled)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	return m, findings
}

// at renders a position as file:line:col, the file relative to the module's
// working directory.
func at(t *testing.T, m *modcheck.Module, pos token.Position) string {
	t.Helper()
	rel, err := filepath.Rel(m.WorkDir, pos.Filename)
	if err != nil {
		t.Fatalf("relative path of %s: %v", pos.Filename, err)
	}
	return fmt.Sprintf("%s:%d:%d", filepath.ToSlash(rel), pos.Line, pos.Column)
}

// message is the finding's message as an anchored regexp.
func message(iface string) string {
	return fmt.Sprintf(`^interface %s is declared beside its implementations and only returned; `+
		`define it in the consuming package and return the concrete type \(go-standards §12\)$`, iface)
}

type want struct {
	name  string
	pos   string // file:line:col of the interface's name
	iface string
}

// TestReportsAProducerSideInterface lists every finding the fixture module
// must produce, with singleimpl enabled, so each interface has two
// implementations (a production type and a fake counts as one: test-like types
// are not counted). Every other package of it is a case that must not report:
// uses (every way to use an interface that is not a result: a parameter, a
// field, a package and a local variable, a slice and a map element, a
// function-typed parameter, an embedded interface), split (all implementations
// in another package), mixed (one in another package), zero (none),
// fakeonly (only test fakes), genonly (only generated mocks), unexported and
// selfref (an interface whose method takes itself: its implementations take it
// as a parameter).
func TestReportsAProducerSideInterface(t *testing.T) {
	tests := []want{
		{"a_blank_assertion_is_not_a_use", "assert/assert.go:5:6", "Port"},
		{"another_package_taking_it_does_not_make_it_consumer_side", "consumed/consumed.go:5:6", "Store"},
		{"results_in_a_slice_a_named_result_and_a_method", "nested/nested.go:5:6", "Item"},
		{"a_return_value", "ret/ret.go:5:6", "Store"},
		{"a_test_in_the_package_taking_it_is_not_a_use", "testuse/testuse.go:5:6", "Store"},
		{"no_reference_at_all", "unused/unused.go:5:6", "Walker"},
		{"a_production_type_and_a_fake_is_one_implementation", "withfake/withfake.go:5:6", "Store"},
	}
	m, findings := report(t, "module")
	for i := range max(len(tests), len(findings)) {
		if i >= len(findings) {
			t.Errorf("missing finding %d: %s", i, tests[i].pos)
			continue
		}
		f := findings[i]
		if i >= len(tests) {
			t.Errorf("unexpected finding %s: %s", at(t, m, f.Pos), f.Message)
			continue
		}
		w := tests[i]
		if got := at(t, m, f.Pos); got != w.pos {
			t.Errorf("finding %d at %s, want %s (%s)", i, got, w.pos, w.name)
		}
		if f.Rule != "ifaceowner" {
			t.Errorf("finding %s has rule %q, want ifaceowner", w.pos, f.Rule)
		}
		if !regexp.MustCompile(message(w.iface)).MatchString(f.Message) {
			t.Errorf("finding %s message = %q, want it to match %s", w.pos, f.Message, message(w.iface))
		}
		if len(f.Related) != 0 {
			t.Errorf("finding %s has %d related locations, want none", w.pos, len(f.Related))
		}
	}
}

// D242: singleimpl's condition takes an interface with one implementation
// beside it, while singleimpl runs; ifaceowner takes it when singleimpl is
// disabled.
func TestDefersToSingleimpl(t *testing.T) {
	tests := []struct {
		name     string
		disabled []string
		want     int
	}{
		{"singleimpl_enabled", nil, 0},
		{"singleimpl_disabled", []string{"singleimpl"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, findings := report(t, "deferral", tt.disabled...)
			if len(findings) != tt.want {
				t.Errorf("got %d findings, want %d", len(findings), tt.want)
			}
			for _, f := range findings {
				if got := at(t, m, f.Pos); got != "deferral.go:5:6" {
					t.Errorf("finding at %s, want deferral.go:5:6", got)
				}
			}
		})
	}
}

// D176: localiface's condition (an interface used inside its package only,
// outside the exported API) takes an interface that only an unexported
// function returns, while localiface runs; ifaceowner takes it when localiface
// is disabled, so one interface is never reported twice.
func TestDefersToLocaliface(t *testing.T) {
	tests := []struct {
		name     string
		disabled []string
		want     int
	}{
		{"localiface_enabled", nil, 0},
		{"localiface_disabled", []string{"localiface"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, findings := report(t, "unexp", tt.disabled...)
			if len(findings) != tt.want {
				t.Errorf("got %d findings, want %d", len(findings), tt.want)
			}
			for _, f := range findings {
				if got := at(t, m, f.Pos); got != "unexp.go:6:6" {
					t.Errorf("finding at %s, want unexp.go:6:6", got)
				}
			}
		})
	}
}
