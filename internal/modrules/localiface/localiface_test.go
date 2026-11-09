package localiface_test

import (
	"fmt"
	"go/token"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules/localiface"
)

// report runs localiface over the fixture module under testdata, with
// singleimpl disabled when disableSingleimpl is set. singleimpl is a stub that
// reports nothing: Report only accepts a --disable name that is a registered
// rule, and the rule packages never import one another.
func report(t *testing.T, fixture string, disableSingleimpl bool) (*modcheck.Module, []modcheck.Finding) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", fixture), nil)
	if err != nil {
		t.Fatalf("Load(%s): %v", fixture, err)
	}
	rules := []modcheck.Rule{
		localiface.New(),
		{Name: "singleimpl", Run: func(*modcheck.Module) []modcheck.Finding { return nil }},
	}
	var disabled []string
	if disableSingleimpl {
		disabled = []string{"singleimpl"}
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

// The two messages of design §5.2, in full. They differ by the clause an
// importable package adds.
const (
	messageHidden = `^exported interface %s is used only inside package %s; unexport it \(Google style: interfaces\)$`
	messageLib    = `^exported interface %s is used only inside package %s; unexport it unless other modules use it: unexporting breaks modules that name it \(Google style: interfaces\)$`
)

// TestReportsAnInterfaceUsedOnlyInsideItsPackage lists every finding the
// fixture module must produce, by position. Every other package of it is a
// case that must not report: api (the interface is in the exported API, one
// way per interface), unused (no reference at all), shared and shareduser
// (another package references it), producer and consumer (only another package
// does), xtest (the external test package does) and kinds (generic, constraint,
// type-term, empty, alias, unexported, function-local and test-file
// interfaces).
func TestReportsAnInterfaceUsedOnlyInsideItsPackage(t *testing.T) {
	tests := []struct {
		name    string
		pos     string // file:line:col of the interface's name
		message string // anchored regexp
	}{
		{"an_importable_package_names_the_breaking_change", "own/own.go:5:6", fmt.Sprintf(messageLib, "Walker", "own")},
		{"an_internal_package_gets_the_short_message", "internal/hidden/hidden.go:5:6", fmt.Sprintf(messageHidden, "Walker", "hidden")},
		{"used_by_its_own_in_package_test_only", "testonly/testonly.go:5:6", fmt.Sprintf(messageLib, "Walker", "testonly")},
		{"a_test_fake_is_the_one_implementation", "fakeimpl/fakeimpl.go:6:6", fmt.Sprintf(messageLib, "Walker", "fakeimpl")},
		{"a_parameter_of_an_unexported_function", "notapi/notapi.go:5:6", fmt.Sprintf(messageLib, "ViaFunc", "notapi")},
		{"the_type_of_an_unexported_variable", "notapi/notapi.go:8:6", fmt.Sprintf(messageLib, "ViaVar", "notapi")},
		{"the_type_of_an_unexported_field", "notapi/notapi.go:11:6", fmt.Sprintf(messageLib, "ViaField", "notapi")},
		{"a_parameter_of_an_unexported_method", "notapi/notapi.go:14:6", fmt.Sprintf(messageLib, "ViaMethod", "notapi")},
		{"the_constraint_of_an_unexported_generic_type", "notapi/notapi.go:17:6", fmt.Sprintf(messageLib, "ViaGenericType", "notapi")},
		{"the_constraint_of_an_unexported_generic_function", "notapi/notapi.go:20:6", fmt.Sprintf(messageLib, "ViaGenericFunc", "notapi")},
		{"used_in_the_body_of_an_exported_function", "notapi/notapi.go:23:6", fmt.Sprintf(messageLib, "ViaBody", "notapi")},
		{"embedded_in_an_unexported_interface", "notapi/notapi.go:45:6", fmt.Sprintf(messageLib, "ViaEmbed", "notapi")},
		{"its_own_method_is_not_the_api", "notapi/notapi.go:51:6", fmt.Sprintf(messageLib, "SelfRef", "notapi")},
	}
	m, findings := report(t, "module", false)
	got := map[string]modcheck.Finding{}
	for _, f := range findings {
		got[at(t, m, f.Pos)] = f
	}
	for _, tt := range tests {
		f, ok := got[tt.pos]
		if !ok {
			t.Errorf("missing finding at %s (%s)", tt.pos, tt.name)
			continue
		}
		delete(got, tt.pos)
		if f.Rule != "localiface" {
			t.Errorf("finding %s has rule %q, want localiface", tt.pos, f.Rule)
		}
		if !regexp.MustCompile(tt.message).MatchString(f.Message) {
			t.Errorf("finding %s message = %q, want it to match %s", tt.pos, f.Message, tt.message)
		}
		if len(f.Related) != 0 {
			t.Errorf("finding %s has %d related locations, want none", tt.pos, len(f.Related))
		}
	}
	for pos, f := range got {
		t.Errorf("unexpected finding %s: %s", pos, f.Message)
	}
}

// D242: localiface defers to singleimpl's condition only while singleimpl is
// enabled, so a repo that disables GS-43 still gets UP-74 on the interface.
func TestDefersToSingleimplWhileItIsEnabled(t *testing.T) {
	tests := []struct {
		name              string
		disableSingleimpl bool
		want              string // "" for no finding, else an anchored message regexp
	}{
		{"enabled", false, ""},
		{"disabled", true, fmt.Sprintf(messageLib, "Walker", "deferral")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, findings := report(t, "deferral", tt.disableSingleimpl)
			if tt.want == "" {
				for _, f := range findings {
					t.Errorf("unexpected finding %s: %s", at(t, m, f.Pos), f.Message)
				}
				return
			}
			if len(findings) != 1 {
				t.Fatalf("got %d findings, want 1", len(findings))
			}
			f := findings[0]
			if got, want := at(t, m, f.Pos), "deferral.go:5:6"; got != want {
				t.Errorf("finding at %s, want %s", got, want)
			}
			if !regexp.MustCompile(tt.want).MatchString(f.Message) {
				t.Errorf("message = %q, want it to match %s", f.Message, tt.want)
			}
		})
	}
}
