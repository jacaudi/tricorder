package docphrase

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/docident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a bool function whose doc avoids "reports whether", an inline deprecation notice and an ownerless note.
var Analyzer = &analysis.Analyzer{
	Name: "docphrase",
	Doc: `reports a bool function's doc that avoids "reports whether", an inline deprecation notice and an ownerless note

Three checks, over every non-generated file, test files included.

UP-29: a documented function, method or interface method (one name per
field) with exactly one result of the predeclared bool type (an alias of bool
is bool; a defined bool type is not). When its doc contains "returns true if",
"returns true when", "returns whether" or "whether or not", ignoring case and
with whitespace collapsed across lines → one diagnostic at the name, quoting the
leftmost such phrase in its case as written. Otherwise, when the name is
exported and the doc lacks "reports whether" → one diagnostic at the name.

UP-30: in a package, function, type, const or var doc comment (an import
declaration's is not a doc comment; struct field and interface method docs are
not read), a single comment line, not joined with its neighbours, that contains
"@deprecated" in any case, or "Deprecated: " right after a sentence end (". ")
→ one diagnostic at that line. Other comments, and directive lines such as
//nolint:x, which go/doc drops from a doc, are not read.

UP-31: in any comment, a line that starts, less leading white space, with
TODO, FIXME, BUG, XXX or HACK, then a colon directly, then a non-empty body →
one diagnostic at that line, naming the marker. TODO(owner): x, a bare FIXME,
lower-case markers and other words (DEPRECATED:, NOTE:) are not reported. A
block comment is read line by line, one leading * (a star-decorated line) is
stripped.

Known false positives: an exported bool function whose doc says what it does
in other words ("Sent reports a successful delivery"); a test's TODO: placeholder.

(Go doc comments: functions, deprecations, notes)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-docphrase",
	Run: run,
}

var (
	// returnsTrue matches the phrases D210 replaces with "reports whether",
	// as a substring so that "returns true iff" matches too.
	returnsTrue    = regexp.MustCompile(`(?i)returns true if|returns true when|returns whether|whether or not`)
	reportsWhether = regexp.MustCompile(`(?i)reports whether`)
	// inlineDeprecation is a notice that follows a sentence end on its line.
	inlineDeprecation = regexp.MustCompile(`\. Deprecated: `)
	// directive matches a //-comment's text (less the //) that go/doc drops
	// from a doc: go/ast's isDirective, which is not exported, without
	// its //line form, which a doc comment does not carry.
	directive = regexp.MustCompile(`^(?:(?:extern|export) |[a-z0-9]+:[a-z0-9])`)
)

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		checkBools(pass, f)
		checkDeprecations(pass, f)
		checkNotes(pass, f)
	}
	return nil, nil
}

// checkBools reports the documented single-bool-result functions and
// interface methods of f whose doc does not say "reports whether" (UP-29).
func checkBools(pass *analysis.Pass, f *ast.File) {
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			checkBool(pass, n.Name, n.Doc)
		case *ast.InterfaceType:
			for _, m := range n.Methods.List {
				if len(m.Names) == 1 { // an embedded interface or a type set term has no name
					checkBool(pass, m.Names[0], m.Doc)
				}
			}
		}
		return true
	})
}

// checkBool reports the function or method name, documented by doc, when it
// has a single bool result and the doc is not worded as UP-29 asks.
func checkBool(pass *analysis.Pass, name *ast.Ident, doc *ast.CommentGroup) {
	if doc.Text() == "" || !returnsBool(pass.TypesInfo, name) {
		return
	}
	// lines joined and white space collapsed, so a phrase may wrap
	text := strings.Join(strings.Fields(doc.Text()), " ")
	switch phrase := returnsTrue.FindString(text); {
	case phrase != "":
		pass.Reportf(name.Pos(), `doc says %q; describe a bool result with "reports whether" (Go doc comments: functions)`, phrase)
	case name.IsExported() && !reportsWhether.MatchString(text):
		pass.Reportf(name.Pos(), `doc of %s does not say "reports whether"; describe a bool result with it (Go doc comments: functions)`, name.Name)
	}
}

// returnsBool reports whether the function or method name declares has
// exactly one result and it is the predeclared bool, which an alias of bool is.
func returnsBool(info *types.Info, name *ast.Ident) bool {
	fn, ok := info.Defs[name].(*types.Func)
	if !ok {
		return false
	}
	results := fn.Signature().Results()
	return results.Len() == 1 && types.Identical(results.At(0).Type(), types.Typ[types.Bool])
}

// checkDeprecations reports the doc comment lines of f that carry a
// deprecation notice other than a paragraph of its own (UP-30).
func checkDeprecations(pass *analysis.Pass, f *ast.File) {
	seen := map[*ast.CommentGroup]bool{}
	check := func(g *ast.CommentGroup) {
		if g == nil || seen[g] {
			return
		}
		seen[g] = true
		for _, c := range g.List {
			if text, ok := strings.CutPrefix(c.Text, "//"); ok && directive.MatchString(text) {
				continue
			}
			eachLine(pass.Fset, c, func(pos token.Pos, line string) {
				if strings.Contains(strings.ToLower(line), "@deprecated") || inlineDeprecation.MatchString(line) {
					pass.Reportf(pos, `deprecation notice is not a paragraph starting "Deprecated: "; start a new paragraph with it (Go doc comments: deprecations)`)
				}
			})
		}
	}
	check(f.Doc)
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			check(d.Doc)
		case *ast.GenDecl:
			if d.Tok == token.IMPORT { // go/doc reads no import doc
				continue
			}
			check(d.Doc)
			for _, spec := range d.Specs {
				check(docident.Of(d, spec))
			}
		}
	}
}

// checkNotes reports every comment line of f that starts a note with no
// owner: TODO: x rather than TODO(owner): x (UP-31).
func checkNotes(pass *analysis.Pass, f *ast.File) {
	for _, g := range f.Comments {
		for _, c := range g.List {
			eachLine(pass.Fset, c, func(pos token.Pos, line string) {
				marker, body, ok := strings.Cut(strings.TrimSpace(line), ":")
				if !ok || body == "" {
					return
				}
				switch marker { // the markers the probe measured; "any upper-case word" would hit DEPRECATED: and NOTE:
				case "TODO", "FIXME", "BUG", "XXX", "HACK":
					pass.Reportf(pos, "note %[1]s: has no owner; write %[1]s(owner): (Go doc comments: notes)", marker)
				}
			})
		}
	}
}

// eachLine calls fn with the text of each line of c, less its comment
// markers, and a position on that line: c's start for the first line, the
// start of the line for the others. A block comment's lines also lose one
// leading *, as in a star-decorated comment.
func eachLine(fset *token.FileSet, c *ast.Comment, fn func(pos token.Pos, line string)) {
	if text, ok := strings.CutPrefix(c.Text, "//"); ok {
		fn(c.Slash, text)
		return
	}
	text := strings.TrimSuffix(strings.TrimPrefix(c.Text, "/*"), "*/")
	file := fset.File(c.Slash)
	first := fset.PositionFor(c.Slash, false).Line
	for i, line := range strings.Split(text, "\n") {
		pos := c.Slash
		if i > 0 {
			pos = file.LineStart(first + i)
		}
		fn(pos, strings.TrimPrefix(strings.TrimSpace(line), "*"))
	}
}
