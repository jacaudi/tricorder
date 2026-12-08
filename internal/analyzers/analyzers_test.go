package analyzers

import (
	"regexp"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/jacaudi/tricorder/internal/analyzers/lockdefer"
	"github.com/jacaudi/tricorder/internal/analyzers/txrollback"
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

// BenchmarkAll times every tricorder analyzer over the e2e fixture module. checker.Analyze also
// runs the fact-carrying analyzers and their prerequisites over every dependency (the standard
// library, cobra and testify), about 91% of the time: x/tools printf (about 47%), which five
// tricorder analyzers require, and inspect (about 13%) also run for govet, which the baseline
// enables, so tricorder adds only typednilerr's pass over the dependencies (about 28%). The total
// hides one analyzer: running namecase twice moves sec/op about 1.3%, which benchstat reports as
// no change (~, p=0.105), while allocs/op catches it (+0.28%, p=0.000); a slowdown that allocates
// nothing more shows in neither (issue #106). Loading and type-checking are outside the timer. A
// PR that adds a rule or changes the fixture module changes the work itself (go-standards §8.7).
func BenchmarkAll(b *testing.B) {
	cfg := &packages.Config{Mode: packages.LoadAllSyntax, Tests: true, Dir: "../../e2e/testdata/current"}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		b.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		b.Fatal("the e2e fixture module has load errors")
	}
	for b.Loop() {
		if _, err := checker.Analyze(All(), pkgs, nil); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkPathRules times lockdefer and txrollback alone over their own analysistest fixtures,
// where every function holds a Lock or a Begin, so the time is their path checks: BenchmarkAll's
// e2e module has few of them and its dependency fact passes would hide a change there. It exists
// to show the cost of moving those checks onto go/cfg control-flow graphs (issue #85). Loading
// and type-checking are outside the timer.
func BenchmarkPathRules(b *testing.B) {
	var pkgs []*packages.Package
	for _, dir := range []string{"lockdefer/testdata/a", "txrollback/testdata/a"} {
		cfg := &packages.Config{Mode: packages.LoadAllSyntax, Tests: true, Dir: dir}
		loaded, err := packages.Load(cfg, "./...")
		if err != nil {
			b.Fatal(err)
		}
		if packages.PrintErrors(loaded) > 0 {
			b.Fatalf("%s has load errors", dir)
		}
		pkgs = append(pkgs, loaded...)
	}
	for b.Loop() {
		if _, err := checker.Analyze([]*analysis.Analyzer{lockdefer.Analyzer, txrollback.Analyzer}, pkgs, nil); err != nil {
			b.Fatal(err)
		}
	}
}
