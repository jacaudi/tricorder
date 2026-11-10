package modrules_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules"
)

func TestAllIsInNameOrderWithoutDuplicates(t *testing.T) {
	var names []string
	for _, r := range modrules.All() {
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
	for _, r := range modrules.All() {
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

// localiface defers to singleimpl by its name (D242), a literal because rule
// packages never import one another. Run against the registry, the one
// interface of the localiface deferral fixture is reported by singleimpl while
// it is enabled and by localiface once it is disabled, so a renamed rule
// breaks this test.
func TestLocalifaceDefersToTheRegisteredSingleimpl(t *testing.T) {
	m, err := modcheck.Load(t.Context(), filepath.Join("localiface", "testdata", "deferral"), nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	tests := []struct {
		name     string
		disabled []string
		want     string
	}{
		{"enabled", nil, "singleimpl"},
		{"disabled", []string{"singleimpl"}, "localiface"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings, err := modcheck.Report(m, modrules.All(), tt.disabled)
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

// ifaceowner defers to singleimpl by its name (D242), a literal for the same
// reason. Run against the registry, the one interface of the ifaceowner
// deferral fixture is reported by singleimpl while it is enabled and by
// ifaceowner once it is disabled.
func TestIfaceownerDefersToTheRegisteredSingleimpl(t *testing.T) {
	m, err := modcheck.Load(t.Context(), filepath.Join("ifaceowner", "testdata", "deferral"), nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	tests := []struct {
		name     string
		disabled []string
		want     string
	}{
		{"enabled", nil, "singleimpl"},
		{"disabled", []string{"singleimpl"}, "ifaceowner"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings, err := modcheck.Report(m, modrules.All(), tt.disabled)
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
