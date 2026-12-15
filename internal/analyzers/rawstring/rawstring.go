package rawstring

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports hand-escaped string literals and newline-concatenated
// constants that a raw string literal writes plainly.
var Analyzer = &analysis.Analyzer{
	Name: "rawstring",
	Doc: `reports a string literal that escapes only quotes or backslashes, and a constant joined from \n-terminated literals

(a) An interpreted string literal with at least one escape, whose only escapes
are \" and \\, and whose value a raw string can hold: no backtick and no
carriage return (a raw string drops it) → one diagnostic at the literal. A
literal with an escaped quote right before a % verb ("open \"%s\"") is left to
printfstyle, which advises %q; a struct tag is skipped, and so is a literal of a
generated file. An import path cannot reach this check: one that type-checks
has no escape. (b) A const declaration, top-level or local, whose value is a +
chain of two or more interpreted literals that each end in the \n escape, and
whose text a raw string can hold (the same limits, plus no NUL, no byte that is
not UTF-8 and no byte order mark) → one diagnostic at the chain's first
literal. A chain is not also reported under (a): its literals end in \n. A
var, a chain with a non-literal operand, a raw literal operand or a literal
without the final \n is not reported. _test.go files included. Suppress with
//nolint:tricorder // rawstring: <why>

(Uber: use raw string literals to avoid escaping; Google best practices:
constant strings)`,
	URL: rulesurl.TR("rawstring"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		tags := map[*ast.BasicLit]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Field:
				if n.Tag != nil {
					tags[n.Tag] = true
				}
			case *ast.GenDecl:
				if n.Tok == token.CONST {
					checkConsts(pass, n)
				}
			case *ast.BasicLit:
				if !tags[n] && escapesOnlyQuotes(n) {
					pass.Reportf(n.Pos(), "string literal escapes quotes or backslashes; use a raw string literal (Uber: use raw string literals to avoid escaping)")
				}
			}
			return true
		})
	}
	return nil, nil
}

// escapesOnlyQuotes reports whether lit is an interpreted string with at
// least one escape, every escape is \" or \\, and no escaped quote is followed
// by a % (printfstyle's case), and a raw string holds its value.
func escapesOnlyQuotes(lit *ast.BasicLit) bool {
	if lit.Kind != token.STRING || lit.Value[0] != '"' {
		return false
	}
	body := lit.Value[1 : len(lit.Value)-1]
	escapes := 0
	for i := 0; i < len(body); i++ {
		if body[i] != '\\' {
			continue
		}
		next := body[i+1] // a closing quote is never escaped, so a byte follows
		if next != '"' && next != '\\' {
			return false
		}
		if next == '"' && i+2 < len(body) && body[i+2] == '%' {
			return false
		}
		escapes++
		i++
	}
	value, err := strconv.Unquote(lit.Value)
	return err == nil && escapes > 0 && rawHolds(value)
}

// checkConsts reports each value of decl that is a chain of \n-terminated
// literals, at the chain's first literal.
func checkConsts(pass *analysis.Pass, decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, v := range vs.Values {
			if lits := literals(v); len(lits) >= 2 && newlineTerminated(lits) {
				pass.Reportf(lits[0].Pos(), `multi-line constant is built from \n-terminated literals; use a raw string literal (Google best practices: constant strings)`)
			}
		}
	}
}

// literals returns the interpreted string literals joined by + in e, in
// order, or nil when e holds any other operand.
func literals(e ast.Expr) []*ast.BasicLit {
	switch e := ast.Unparen(e).(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING && e.Value[0] == '"' {
			return []*ast.BasicLit{e}
		}
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return nil
		}
		if x, y := literals(e.X), literals(e.Y); x != nil && y != nil {
			return append(x, y...)
		}
	}
	return nil
}

// newlineTerminated reports whether every literal ends in the \n escape and
// a raw string holds the joined text.
func newlineTerminated(lits []*ast.BasicLit) bool {
	var text strings.Builder
	for _, lit := range lits {
		value, err := strconv.Unquote(lit.Value)
		if err != nil || !strings.HasSuffix(lit.Value, `\n"`) || !strings.HasSuffix(value, "\n") {
			return false
		}
		text.WriteString(value)
	}
	return rawHolds(text.String())
}

// rawHolds reports whether a raw string literal can spell value: it has no
// backtick, no carriage return (dropped), no NUL, no byte order mark, and is
// valid UTF-8, the characters Go source cannot carry in a raw string.
func rawHolds(value string) bool {
	return utf8.ValidString(value) && !strings.ContainsAny(value, "`\r\x00\uFEFF")
}
