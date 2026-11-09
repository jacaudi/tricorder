package modcheck

import (
	"go/token"
	"strings"
)

// Rule is one module-wide check.
type Rule struct {
	// Name is the rule ID: the name --disable and //tricorder:ignore take.
	Name string
	// Doc is a one-sentence title, a blank line, then the detail: clauses,
	// exemptions and known false positives, as an analyzer's Doc.
	Doc string
	// Run reports the rule's findings over m. Report sets each Finding's Rule.
	Run func(m *Module) []Finding
}

// Title returns the rule's Doc title; see Title.
func (r Rule) Title() string { return Title(r.Doc) }

// Title returns the title of a Doc: the part before the first blank line, which
// is one sentence (the go/analysis convention); the rest is detail. It is the
// one definition, shared by the SARIF output and the RULES.md tests.
func Title(doc string) string {
	t, _, _ := strings.Cut(doc, "\n\n")
	return strings.TrimSpace(t)
}

// Finding is one problem a rule reports.
type Finding struct {
	Pos     token.Position // as the go command prints it: //line directives applied
	Rule    string
	Message string
	Related []Related
}

// Related is a location relevant to understanding a Finding (D252): an
// analysis.RelatedInformation without the range.
type Related struct {
	Pos     token.Position
	Message string
}
