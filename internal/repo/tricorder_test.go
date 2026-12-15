package repo

import (
	"slices"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/analyzers"
	"github.com/jacaudi/tricorder/internal/rulesurl"
)

func TestMissingAnchors(t *testing.T) {
	rules := `| <a id="tr-ctxname"></a>TR-ctxname | … |`
	tests := []struct {
		name  string
		names []string
		want  []string
	}{
		{name: "present", names: []string{"ctxname"}, want: nil},
		{name: "absent", names: []string{"chandir"}, want: []string{"chandir"}},
		{name: "prefix_only", names: []string{"ctx"}, want: []string{"ctx"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := missingAnchors(rules, tt.names); !slices.Equal(got, tt.want) {
				t.Errorf("missingAnchors(%q) = %q, want %q", tt.names, got, tt.want)
			}
		})
	}
}

func TestAnalyzerURLsHaveRulesAnchors(t *testing.T) {
	var names []string
	for _, a := range analyzers.All() {
		if want := rulesurl.TR(a.Name); a.URL != want {
			t.Errorf("rule %s URL = %q, want %q", a.Name, a.URL, want)
		}
		names = append(names, a.Name)
	}
	if missing := missingAnchors(readFile(t, rulesPath), names); len(missing) > 0 {
		t.Errorf("%s lacks the anchors for %q", rulesPath, missing)
	}
}

// missingAnchors returns the rule names whose RULES.md anchor
// <a id="tr-<name>"></a> does not appear in rules.
func missingAnchors(rules string, names []string) []string {
	var missing []string
	for _, name := range names {
		if !strings.Contains(rules, `<a id="tr-`+name+`"></a>`) {
			missing = append(missing, name)
		}
	}
	return missing
}
