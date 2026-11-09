package modcheck_test

import (
	"fmt"
	"go/token"
	"go/types"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// funcRule is a rule that reports every function whose name starts with
// prefix, at its name, in every file (generated ones too).
func funcRule(name, prefix string, ran *int) modcheck.Rule {
	return modcheck.Rule{
		Name: name,
		Doc:  "reports functions named " + prefix + "*.\n\nA test rule.",
		Run: func(m *modcheck.Module) []modcheck.Finding {
			if ran != nil {
				*ran++
			}
			var out []modcheck.Finding
			for _, obj := range m.Defs() {
				if fn, ok := obj.(*types.Func); ok && strings.HasPrefix(fn.Name(), prefix) {
					out = append(out, modcheck.Finding{Pos: m.Fset.Position(fn.Pos()), Message: "flag " + fn.Name()})
				}
			}
			return out
		},
	}
}

// fixedRule is a rule that reports exactly the findings it is given.
func fixedRule(name string, findings ...modcheck.Finding) modcheck.Rule {
	return modcheck.Rule{Name: name, Doc: name + " reports fixed findings.", Run: func(*modcheck.Module) []modcheck.Finding { return findings }}
}

// rel returns the finding's position as path:line:col, the path relative to
// the module's working directory.
func rel(t *testing.T, m *modcheck.Module, pos token.Position) string {
	t.Helper()
	path, err := filepath.Rel(m.WorkDir, pos.Filename)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%s:%d:%d", filepath.ToSlash(path), pos.Line, pos.Column)
}

// want is one expected finding: its position and an anchored message regexp.
type want struct {
	at   string
	rule string
	msg  string
}

func checkFindings(t *testing.T, m *modcheck.Module, got []modcheck.Finding, wants []want) {
	t.Helper()
	for i, w := range wants {
		if i >= len(got) {
			t.Errorf("missing finding %s %s %s", w.at, w.rule, w.msg)
			continue
		}
		g := got[i]
		if at := rel(t, m, g.Pos); at != w.at || g.Rule != w.rule || !regexp.MustCompile(w.msg).MatchString(g.Message) {
			t.Errorf("finding %d = %s %s %q, want %s %s %s", i, at, g.Rule, g.Message, w.at, w.rule, w.msg)
		}
	}
	for _, g := range got[min(len(wants), len(got)):] {
		t.Errorf("unexpected finding %s %s %q", rel(t, m, g.Pos), g.Rule, g.Message)
	}
}

const (
	msgNoReason = `^directive has no reason; write //tricorder:ignore <rule> // <why> \(personal Go standards §8\.5\)$`
	msgNoRule   = `^directive names no rule; write //tricorder:ignore <rule> // <why> \(personal Go standards §8\.5\)$`
)

func msgUnknown(name string) string {
	return `^directive names unknown rule "` + name + `"; use one of: flags, off \(personal Go standards §8\.5\)$`
}

func TestReportAppliesDirectives(t *testing.T) {
	// d.go: 4 plain, 6 trailing (suppressed), 7 right after a trailing
	// directive, 10 under a directive (suppressed), 12 several rules
	// (suppressed), 14 no reason, 16 empty reason, 18 no rule, 20 an unknown
	// rule among valid ones, 22 the name ignore, 25 an unused directive above
	// it, 29 a blank line below a directive, 32 a directive for another rule,
	// 34 and 36 the off rule, 38 a bare directive, 40 a reason-less unknown
	// rule, 42 another tool's ignore directive, 44 another tricorder directive. gen.go is generated: its directive is not read and its finding is
	// dropped. e.go:4 carries a directive that must not reach d.go:4.
	all := []want{
		{"d/d.go:4:6", "flags", `^flag FlagPlain$`},
		{"d/d.go:7:6", "flags", `^flag FlagNext$`},
		{"d/d.go:14:6", "flags", `^flag FlagNoReason$`},
		{"d/d.go:14:24", "ignore", msgNoReason},
		{"d/d.go:16:6", "flags", `^flag FlagEmptyReason$`},
		{"d/d.go:16:27", "ignore", msgNoReason},
		{"d/d.go:18:6", "flags", `^flag FlagNoRule$`},
		{"d/d.go:18:22", "ignore", msgNoRule},
		{"d/d.go:20:6", "flags", `^flag FlagUnknown$`},
		{"d/d.go:20:23", "ignore", msgUnknown("nosuch")},
		{"d/d.go:22:6", "flags", `^flag FlagIgnoreName$`},
		{"d/d.go:22:26", "ignore", msgUnknown("ignore")},
		{"d/d.go:29:6", "flags", `^flag FlagGap$`},
		{"d/d.go:32:6", "flags", `^flag FlagOtherRule$`},
		{"d/d.go:34:6", "off", `^flag OffPlain$`},
		{"d/d.go:38:6", "flags", `^flag FlagBare$`},
		{"d/d.go:38:20", "ignore", msgNoReason},
		{"d/d.go:38:20", "ignore", msgNoRule},
		{"d/d.go:40:6", "flags", `^flag FlagBoth$`},
		{"d/d.go:40:20", "ignore", msgNoReason},
		{"d/d.go:40:20", "ignore", msgUnknown("nosuch")},
		{"d/d.go:42:6", "flags", `^flag FlagForeignTool$`},
		{"d/d.go:44:6", "flags", `^flag FlagOtherName$`},
	}
	withoutOff := slicesDelete(all, "d/d.go:34:6")

	tests := []struct {
		name     string
		disabled []string
		want     []want
		offRuns  int
	}{
		{name: "every_rule_enabled", want: all, offRuns: 1},
		// A disabled rule is still a known name, so its directives raise no
		// finding, and it does not run.
		{name: "off_disabled", disabled: []string{"off"}, want: withoutOff, offRuns: 0},
	}
	m := load(t, "directives")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var offRan int
			rules := []modcheck.Rule{funcRule("flags", "Flag", nil), funcRule("off", "Off", &offRan)}
			got, err := modcheck.Report(m, rules, tt.disabled)
			if err != nil {
				t.Fatalf("Report: %v", err)
			}
			checkFindings(t, m, got, tt.want)
			if offRan != tt.offRuns {
				t.Errorf("rule off ran %d times, want %d", offRan, tt.offRuns)
			}
		})
	}
}

// slicesDelete returns wants without the entries at position at.
func slicesDelete(wants []want, at string) []want {
	var out []want
	for _, w := range wants {
		if w.at != at {
			out = append(out, w)
		}
	}
	return out
}

func TestReportRejectsAnUnknownDisabledRule(t *testing.T) {
	tests := []struct {
		name     string
		disabled []string
		want     string
	}{
		{name: "a_typo", disabled: []string{"flag"}, want: `^unknown rule "flag" in --disable; valid rules: flags, off$`},
		{name: "the_second_name", disabled: []string{"off", "nosuch"}, want: `^unknown rule "nosuch" in --disable; valid rules: flags, off$`},
		{name: "ignore_is_never_disableable", disabled: []string{"ignore"}, want: `^unknown rule "ignore" in --disable; valid rules: flags, off$`},
	}
	m := load(t, "directives")
	rules := []modcheck.Rule{funcRule("off", "Off", nil), funcRule("flags", "Flag", nil)}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := modcheck.CheckDisabled(rules, tt.disabled); err == nil || !regexp.MustCompile(tt.want).MatchString(err.Error()) {
				t.Errorf("CheckDisabled = %v, want an error matching %s", err, tt.want)
			}
			got, err := modcheck.Report(m, rules, tt.disabled)
			if err == nil || got != nil {
				t.Errorf("Report = %v, %v, want nil and the CheckDisabled error", got, err)
			}
		})
	}
	if err := modcheck.CheckDisabled(rules, []string{"off", "flags"}); err != nil {
		t.Errorf("CheckDisabled(valid names) = %v, want nil", err)
	}
}

func TestEnabled(t *testing.T) {
	m := load(t, "directives")
	if !m.Enabled("off") {
		t.Error("before Report every rule is enabled")
	}
	rules := []modcheck.Rule{funcRule("flags", "Flag", nil), funcRule("off", "Off", nil)}
	if _, err := modcheck.Report(m, rules, []string{"off"}); err != nil {
		t.Fatal(err)
	}
	if m.Enabled("off") || !m.Enabled("flags") {
		t.Errorf("after disabling off: Enabled(off) = %v, Enabled(flags) = %v", m.Enabled("off"), m.Enabled("flags"))
	}
	if _, err := modcheck.Report(m, rules, nil); err != nil {
		t.Fatal(err)
	}
	if !m.Enabled("off") {
		t.Error("Report replaces the disabled set; off should be enabled again")
	}
}

func TestReportSortsAndDeduplicates(t *testing.T) {
	m := load(t, "output")
	f := func(file string, line, col int, msg string) modcheck.Finding {
		return modcheck.Finding{Pos: token.Position{Filename: filepath.Join(m.Root, file), Line: line, Column: col}, Message: msg}
	}
	zeta := fixedRule("zeta",
		f("v.go", 12, 1, "m"),
		f("u.go", 7, 1, "m"),
		f("u.go", 4, 1, "m"),
		f("gen.go", 5, 1, "in a generated file"),
	)
	alpha := fixedRule("alpha",
		f("u.go", 7, 1, "m"),
		f("u.go", 4, 1, "n"),
		f("u.go", 4, 1, "m"),
		f("u.go", 4, 1, "m"), // an exact duplicate, as a second variant would report it
		f("u.go", 4, 2, "m"),
		// Neighbours that differ in one coordinate only: none is a duplicate.
		f("u.go", 9, 1, "m"),
		f("u.go", 9, 2, "m"),
		f("u.go", 10, 2, "m"),
		f("v.go", 10, 2, "m"),
	)
	got, err := modcheck.Report(m, []modcheck.Rule{zeta, alpha}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkFindings(t, m, got, []want{
		{"u.go:4:1", "alpha", `^m$`},
		{"u.go:4:1", "alpha", `^n$`},
		{"u.go:4:1", "zeta", `^m$`},
		{"u.go:4:2", "alpha", `^m$`},
		{"u.go:7:1", "alpha", `^m$`},
		{"u.go:7:1", "zeta", `^m$`},
		{"u.go:9:1", "alpha", `^m$`},
		{"u.go:9:2", "alpha", `^m$`},
		{"u.go:10:2", "alpha", `^m$`},
		{"v.go:10:2", "alpha", `^m$`},
		{"v.go:12:1", "zeta", `^m$`},
	})
}

func TestRuleTitle(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{name: "title_only", doc: "reports a thing.", want: "reports a thing."},
		{name: "title_then_detail", doc: "reports a thing.\n\nDetail: clauses and exemptions.\n\nMore.", want: "reports a thing."},
		{name: "surrounding_space", doc: "\n reports a thing. \n\ndetail", want: "reports a thing."},
		{name: "the_first_paragraph_whole", doc: "reports a\nthing.\n\ndetail", want: "reports a\nthing."},
		{name: "empty", doc: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (modcheck.Rule{Doc: tt.doc}).Title(); got != tt.want {
				t.Errorf("Rule.Title() = %q, want %q", got, tt.want)
			}
			if got := modcheck.Title(tt.doc); got != tt.want {
				t.Errorf("Title(%q) = %q, want %q", tt.doc, got, tt.want)
			}
		})
	}
}

func TestReportDropsFindingsInGeneratedFilesWhateverLineDirectivesSay(t *testing.T) {
	// y.go is goyacc-style (//line yaccpar:1, no column), expr.go maps one
	// declaration to expr.y:3 and one to c.go:7:6 (what cgo emits for a C
	// import: a generated file that points back at its source). The adjusted
	// position names a file that is not itself generated, but the finding sits
	// in generated code all the same (§4.1). real.go is the control.
	m := load(t, "genlines")
	got, err := modcheck.Report(m, []modcheck.Rule{funcRule("flags", "Flag", nil)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkFindings(t, m, got, []want{{"y/real.go:3:6", "flags", `^flag FlagReal$`}})
}

func TestReportKeepsTheFirstOfIdenticalFindingsDeterministically(t *testing.T) {
	m := load(t, "output")
	at := func(line int) token.Position {
		return token.Position{Filename: filepath.Join(m.Root, "u.go"), Line: line, Column: 1}
	}
	var findings []modcheck.Finding
	for i := range 60 {
		// Identical in position, rule and message, different in Related, among
		// findings that sort before and after them.
		findings = append(findings,
			modcheck.Finding{Pos: at(5), Message: "same", Related: []modcheck.Related{{Pos: at(1), Message: fmt.Sprintf("r%d", i)}}},
			modcheck.Finding{Pos: at(1 + i%2*9), Message: fmt.Sprintf("other %02d", i)},
		)
	}
	got, err := modcheck.Report(m, []modcheck.Rule{fixedRule("demo", findings...)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range got {
		if f.Message == "same" {
			if len(f.Related) != 1 || f.Related[0].Message != "r0" {
				t.Errorf("kept %+v, want the first of the identical findings (r0)", f.Related)
			}
		}
	}
}
