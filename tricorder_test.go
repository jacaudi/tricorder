package tricorder

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

var ruleID = regexp.MustCompile(`^[a-z]+$`)

func TestAllRuleIDsAreUniqueAndWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range All() {
		if !ruleID.MatchString(a.Name) {
			t.Errorf("rule ID %q does not match %s", a.Name, ruleID)
		}
		if seen[a.Name] {
			t.Errorf("rule ID %q is registered twice", a.Name)
		}
		seen[a.Name] = true
		if a.Doc == "" {
			t.Errorf("rule %q has an empty Doc", a.Name)
		}
	}
}

func TestSelectWithoutDisableReturnsAll(t *testing.T) {
	got, err := Select(nil)
	if err != nil {
		t.Fatalf("Select(nil) error = %v, want nil", err)
	}
	if len(got) != len(All()) {
		t.Errorf("Select(nil) returned %d analyzers, want %d", len(got), len(All()))
	}
}

func TestSelectRejectsUnknownRule(t *testing.T) {
	_, err := Select([]string{"nosuchrule"})
	if err == nil {
		t.Fatal("Select([nosuchrule]) error = nil, want an error")
	}
	if !strings.Contains(err.Error(), `unknown rule "nosuchrule"`) { //nolint:tricorder // errstrcmp: the message text is the contract under test
		t.Errorf("Select([nosuchrule]) error = %q, want it to name the unknown rule", err)
	}
}

func TestSelectDisablesNamedRule(t *testing.T) {
	got, err := Select([]string{"ctxname"})
	if err != nil {
		t.Fatalf("Select([ctxname]) error = %v, want nil", err)
	}
	if len(got) != len(All())-1 {
		t.Errorf("Select([ctxname]) returned %d analyzers, want %d", len(got), len(All())-1)
	}
	for _, a := range got {
		if a.Name == "ctxname" {
			t.Error("Select([ctxname]) still includes ctxname")
		}
	}
}

func TestSelectErrorListsValidRules(t *testing.T) {
	_, err := Select([]string{"nosuchrule"})
	listsRules := err != nil && strings.Contains(err.Error(), "valid rules: ") && strings.Contains(err.Error(), "ctxname") //nolint:tricorder // errstrcmp: the message text is the contract under test
	if !listsRules {
		t.Errorf("Select([nosuchrule]) error = %v, want it to list the valid rules, including ctxname", err)
	}
}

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
	for _, a := range All() {
		if want := "RULES.md#tr-" + a.Name; !strings.HasSuffix(a.URL, want) {
			t.Errorf("rule %s URL = %q, want it to end in %q", a.Name, a.URL, want)
		}
		names = append(names, a.Name)
	}
	if missing := missingAnchors(readFile(t, "RULES.md"), names); len(missing) > 0 {
		t.Errorf("RULES.md lacks the anchors for %q", missing)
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
