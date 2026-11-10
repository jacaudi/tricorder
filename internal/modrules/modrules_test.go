package modrules

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

func TestAllIsInNameOrderWithoutDuplicates(t *testing.T) {
	var names []string
	for _, r := range All() {
		names = append(names, r.Name)
	}
	if !slices.IsSorted(names) {
		t.Errorf("All() names = %q, want name order", names)
	}
	if got := slices.Compact(slices.Clone(names)); len(got) != len(names) {
		t.Errorf("All() names = %q, want no duplicates", names)
	}
}

func TestAllRulesNameThemselvesAndAreRunnable(t *testing.T) {
	for _, r := range All() {
		if r.Name == "" || r.Name == "ignore" {
			t.Errorf("rule name %q: want a non-empty name other than ignore (D238)", r.Name)
		}
		if r.Run == nil {
			t.Errorf("rule %s has no Run", r.Name)
		}
		if r.Title() == "" {
			t.Errorf("rule %s has no Doc title", r.Name)
		}
	}
}

// requireDeferral loads the fixture module at dir and runs the registry over
// it twice: with every rule enabled, where exactly the rule enabledWant must
// report, and with disable switched off, where exactly disabledWant must. A
// rule that defers to another by its name (a literal, because rule packages
// never import one another) breaks the second run if either is renamed.
func requireDeferral(t *testing.T, dir, disable, enabledWant, disabledWant string) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), dir, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	tests := []struct {
		name     string
		disabled []string
		want     string
	}{
		{"enabled", nil, enabledWant},
		{"disabled", []string{disable}, disabledWant},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings, err := modcheck.Report(m, All(), tt.disabled)
			if err != nil {
				t.Fatalf("Report: %v", err)
			}
			var got []string
			for _, f := range findings {
				got = append(got, f.Rule)
			}
			if !slices.Equal(got, []string{tt.want}) {
				t.Errorf("rules reporting = %q, want [%s]", got, tt.want)
			}
		})
	}
}

// localiface defers to singleimpl (D242): the one interface of the localiface
// deferral fixture is reported by singleimpl while it is enabled and by
// localiface once it is disabled.
func TestLocalifaceDefersToTheRegisteredSingleimpl(t *testing.T) {
	requireDeferral(t, filepath.Join("localiface", "testdata", "deferral"), "singleimpl", "singleimpl", "localiface")
}

// ifaceowner defers to singleimpl (D242): the one interface of the ifaceowner
// deferral fixture is reported by singleimpl while it is enabled and by
// ifaceowner once it is disabled.
func TestIfaceownerDefersToTheRegisteredSingleimpl(t *testing.T) {
	requireDeferral(t, filepath.Join("ifaceowner", "testdata", "deferral"), "singleimpl", "singleimpl", "ifaceowner")
}

// ifaceowner defers to localiface (D176): the exported interface only an
// unexported function returns is reported once, by localiface while it is
// enabled, and by ifaceowner once it is disabled.
func TestIfaceownerDefersToTheRegisteredLocaliface(t *testing.T) {
	requireDeferral(t, filepath.Join("ifaceowner", "testdata", "unexp"), "localiface", "localiface", "ifaceowner")
}
