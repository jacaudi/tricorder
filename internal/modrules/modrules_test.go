package modrules_test

import (
	"slices"
	"testing"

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
