package errstring

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/printident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a constant error string that ends with "?", a wrap that
// starts with filler, and a %w that is not at the end of its format.
var Analyzer = &analysis.Analyzer{
	Name: "errstring",
	Doc: `reports an error string ending in "?", a wrap starting with "failed to", and %w not at the end of the format

Constant errors.New / fmt.Errorf string ending in ?; a wrap (%w, or %v of an
error) whose text starts with failed to, failed, error, err:, unable to or
could not; %w not at the end of the format, except a package-level sentinel
wrapped as a category (a format whose verbs do not match its operands is
checked for ? only)

(Go code review comments: error strings; Uber: error wrapping; Google best
practices: placement of %w)`,
	URL: rulesurl.TR("errstring"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				check(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// check reports the clauses errors.New(c) or fmt.Errorf(c, ...) breaks, for
// a constant c. The filler and placement clauses need the format's verbs
// matched to the call's operands, so they skip a format printident.Verbs
// rejects and a call that spreads a slice into its operands.
func check(pass *analysis.Pass, call *ast.CallExpr) {
	info := pass.TypesInfo
	errorf := objident.PkgFunc(info, call, "fmt") == "Errorf"
	if !errorf && objident.PkgFunc(info, call, "errors") != "New" {
		return
	}
	c, ok := constident.String(info, call.Args[0])
	if !ok {
		return
	}
	if strings.HasSuffix(c, "?") {
		pass.Reportf(call.Pos(), `error string ends with "?"; error strings end without punctuation, since they are wrapped into longer messages (Go code review comments: error strings)`)
	}
	if !errorf || call.Ellipsis.IsValid() {
		return
	}
	wraps, misplaced, ok := wrapping(info, c, call.Args[1:])
	if !ok {
		return
	}
	if word, ok := filler(c); ok && wraps {
		pass.Reportf(call.Pos(), `error wrap starts with %q; say what was being done ("load config: %%w"), since every layer would otherwise repeat "failed to" (Uber: error wrapping)`, word)
	}
	if misplaced {
		pass.Reportf(call.Pos(), `%%w is not at the end of the format; put the cause last ("<context>: %%w") so the chain reads outer to inner (Google best practices: placement of %%w)`)
	}
}

// wrapping matches the format c to operands and reports whether c wraps an
// error, with %w or with %v of an error, and whether a %w of anything but a
// package-level variable comes before the end of c, trailing spaces aside.
// ok is false when printident.Verbs rejects c.
func wrapping(info *types.Info, c string, operands []ast.Expr) (wraps, misplaced, ok bool) {
	verbs, ok := printident.Verbs(c, len(operands))
	if !ok {
		return false, false, false
	}
	end := len(strings.TrimRight(c, " "))
	for _, v := range verbs {
		op := operands[v.Arg]
		switch {
		case v.R == 'w':
			wraps = true
			misplaced = misplaced || v.End != end && !packageVar(info, op)
		case v.R == 'v' && typeident.ImplementsError(info.TypeOf(op)):
			wraps = true
		}
	}
	return wraps, misplaced, true
}

// filler returns the filler c starts with after leading spaces, in any
// case, as c writes it.
func filler(c string) (string, bool) {
	text := strings.TrimLeft(c, " ")
	for _, word := range []string{"failed to ", "failed ", "error ", "error:", "err:", "unable to ", "could not "} {
		if len(text) >= len(word) && strings.EqualFold(text[:len(word)], word) {
			return strings.TrimSpace(text[:len(word)]), true
		}
	}
	return "", false
}

// packageVar reports whether e names a package-level variable of any
// package, such as ErrInvalid or io.EOF: a sentinel wrapped as a category.
func packageVar(info *types.Info, e ast.Expr) bool {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return false
	}
	v, ok := info.Uses[id].(*types.Var)
	return ok && v.Pkg() != nil && v.Parent() == v.Pkg().Scope()
}
