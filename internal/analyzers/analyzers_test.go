package analyzers

import (
	"regexp"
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
