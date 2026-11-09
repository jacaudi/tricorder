package modcheck

import (
	"bytes"
	"fmt"
	"go/ast"
	"slices"
	"strings"
)

// ruleIgnore is the rule ID of the directive checks. It is built in: not a
// registry rule, and never disable-able (D238).
const ruleIgnore = "ignore"

const (
	standards   = "(personal Go standards §8.5)"
	msgNoReason = "directive has no reason; write //tricorder:ignore <rule> // <why> " + standards
	msgNoRule   = "directive names no rule; write //tricorder:ignore <rule> // <why> " + standards
)

// directive is a valid //tricorder:ignore: it suppresses the named rules'
// findings on one line of one file.
type directive struct {
	file  string
	line  int
	rules []string
}

func (d directive) suppresses(f Finding) bool {
	return f.Pos.Filename == d.file && f.Pos.Line == d.line && slices.Contains(d.rules, f.Rule)
}

// directives reads every //tricorder:ignore of the module's non-generated
// files (D238). A directive with a problem (no reason, no rule, an unknown
// rule) suppresses nothing, even its valid names, and yields an ignore
// finding for each problem. known are the registry's rule names.
func (m *Module) directives(known []string) ([]directive, []Finding, error) {
	var dirs []directive
	var problems []Finding
	seen := map[string]bool{}
	for _, pkg := range m.Pkgs {
		for _, f := range pkg.Syntax {
			name := m.Fset.File(f.FileStart).Name()
			if seen[name] || m.generated[name] {
				continue
			}
			seen[name] = true
			d, p, err := m.fileDirectives(f, known)
			if err != nil {
				return nil, nil, err
			}
			dirs = append(dirs, d...)
			problems = append(problems, p...)
		}
	}
	return dirs, problems, nil
}

func (m *Module) fileDirectives(f *ast.File, known []string) ([]directive, []Finding, error) {
	var dirs []directive
	var problems []Finding
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			d, ok := ast.ParseDirective(c.Slash, c.Text)
			if !ok || d.Tool != "tricorder" || d.Name != "ignore" {
				continue
			}
			pos := m.Fset.Position(c.Slash)
			rules, bad := checkIgnore(d.Args, known)
			for _, msg := range bad {
				problems = append(problems, Finding{Pos: pos, Rule: ruleIgnore, Message: msg})
			}
			if len(bad) > 0 {
				continue
			}
			alone, err := m.aloneOnLine(c)
			if err != nil {
				return nil, nil, err
			}
			line := pos.Line // trailing code: the directive's own line
			if alone {
				line++ // the line below
			}
			dirs = append(dirs, directive{file: pos.Filename, line: line, rules: rules})
		}
	}
	return dirs, problems, nil
}

// checkIgnore splits a directive's arguments, rule names then // then a
// reason, and returns the names with what is wrong, as messages.
func checkIgnore(args string, known []string) (rules, problems []string) {
	left, reason, _ := strings.Cut(args, "//")
	for name := range strings.SplitSeq(left, ",") {
		if name = strings.TrimSpace(name); name != "" {
			rules = append(rules, name)
		}
	}
	if len(rules) == 0 {
		problems = append(problems, msgNoRule)
	}
	if strings.TrimSpace(reason) == "" {
		problems = append(problems, msgNoReason)
	}
	for _, name := range rules {
		if !slices.Contains(known, name) {
			problems = append(problems, fmt.Sprintf("directive names unknown rule %q; use one of: %s %s", name, strings.Join(known, ", "), standards))
		}
	}
	return rules, problems
}

// aloneOnLine reports whether only white space precedes the comment on its
// line, read from the file on disk at the unadjusted position.
func (m *Module) aloneOnLine(c *ast.Comment) (bool, error) {
	pos := m.Fset.PositionFor(c.Slash, false)
	src, err := m.source(pos.Filename)
	if err != nil {
		return false, err
	}
	start := pos.Offset - (pos.Column - 1)
	if start < 0 || pos.Offset > len(src) {
		return false, fmt.Errorf("%s changed since it was loaded", pos.Filename)
	}
	return len(bytes.TrimSpace(src[start:pos.Offset])) == 0, nil
}
