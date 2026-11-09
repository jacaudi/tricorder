package modcheck

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Enabled reports whether the named rule runs: it is not in the disabled set
// the last Report was given. D242: a rule that defers to another asks.
func (m *Module) Enabled(rule string) bool { return !m.disabled[rule] }

// CheckDisabled returns an error for the first name in disabled that is not
// one of rules (D239). ignore is not a rule name: its checks can never be
// disabled (D238). The error lists the valid names, sorted.
func CheckDisabled(rules []Rule, disabled []string) error {
	names := ruleNames(rules)
	for _, name := range disabled {
		if !slices.Contains(names, name) {
			return fmt.Errorf("unknown rule %q in --disable; valid rules: %s", name, strings.Join(names, ", "))
		}
	}
	return nil
}

// ruleNames returns the names of rules, sorted.
func ruleNames(rules []Rule) []string {
	names := make([]string, len(rules))
	for i, r := range rules {
		names[i] = r.Name
	}
	slices.Sort(names)
	return names
}

// Report runs the rules that are not in disabled over m, drops findings in
// generated files, applies the //tricorder:ignore directives (D238), adds
// the ignore rule's findings, and returns them sorted by path (as printed,
// relative to the working directory), line, column, rule and message, with
// findings identical across variants kept once. It records the rules and the
// disabled set on m, for Enabled and for Write's SARIF rule list. It sets each
// finding's Rule to the rule that returned it.
func Report(m *Module, rules []Rule, disabled []string) ([]Finding, error) {
	if err := CheckDisabled(rules, disabled); err != nil {
		return nil, err
	}
	m.rules = rules
	m.disabled = map[string]bool{}
	for _, name := range disabled {
		m.disabled[name] = true
	}

	var findings []Finding
	for _, r := range rules {
		if !m.Enabled(r.Name) {
			continue
		}
		for _, f := range r.Run(m) {
			f.Rule = r.Name
			findings = append(findings, f)
		}
	}
	// Findings are never placed in a generated file (§4.1).
	findings = slices.DeleteFunc(findings, func(f Finding) bool { return m.inGenerated(f.Pos) })

	dirs, problems, err := m.directives(ruleNames(rules))
	if err != nil {
		return nil, err
	}
	findings = slices.DeleteFunc(findings, func(f Finding) bool {
		return slices.ContainsFunc(dirs, func(d directive) bool { return d.suppresses(f) })
	})
	findings = append(findings, problems...)

	// Stable, so identical findings that differ only in Related keep the order
	// the rules reported them in, and the one Report keeps is the first.
	slices.SortStableFunc(findings, func(a, b Finding) int {
		return cmp.Or(
			cmp.Compare(m.relTo(m.WorkDir, a.Pos.Filename), m.relTo(m.WorkDir, b.Pos.Filename)),
			cmp.Compare(a.Pos.Line, b.Pos.Line),
			cmp.Compare(a.Pos.Column, b.Pos.Column),
			cmp.Compare(a.Rule, b.Rule),
			cmp.Compare(a.Message, b.Message),
		)
	})
	return slices.CompactFunc(findings, func(a, b Finding) bool {
		return a.Pos.Filename == b.Pos.Filename && a.Pos.Line == b.Pos.Line && a.Pos.Column == b.Pos.Column &&
			a.Rule == b.Rule && a.Message == b.Message
	}), nil
}

// relTo returns filename relative to base, slash-separated.
func (*Module) relTo(base, filename string) string {
	r, err := filepath.Rel(base, filename)
	if err != nil {
		r = filename
	}
	return filepath.ToSlash(r)
}
