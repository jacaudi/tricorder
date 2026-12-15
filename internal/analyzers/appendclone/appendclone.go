package appendclone

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.21"

// Analyzer reports append calls that copy a slice.
var Analyzer = &analysis.Analyzer{
	Name: "appendclone",
	Doc: `reports a slice copy written with append; use slices.Clone or bytes.Clone

append(s[:0:0], s...) / append([]T(nil), s...) → slices.Clone / bytes.Clone
(no auto-fix)

(Go 1.21)`,
	URL: rulesurl.TR("appendclone"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				check(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// check reports append(X, s...) when X is s[:0:0] or a conversion of nil. A
// spread append takes exactly two arguments, or it would not type-check.
func check(pass *analysis.Pass, call *ast.CallExpr) {
	info := pass.TypesInfo
	if !objident.Builtin(info, call, "append") || !call.Ellipsis.IsValid() {
		return
	}
	base, s := ast.Unparen(call.Args[0]), ast.Unparen(call.Args[1])
	if c, ok := s.(*ast.CallExpr); ok && objident.Builtin(info, c, "make") {
		return // append([]byte(nil), make([]byte, n)...) allocates; it copies nothing
	}
	// append's result has the type of its first argument, a slice; a string
	// s (append([]byte(nil), str...)) is never identical to it.
	if !types.Identical(info.TypeOf(s), info.TypeOf(call)) {
		return // not a copy of s, or the result type would change
	}
	clone := "slices.Clone"
	if types.Identical(info.TypeOf(s), types.NewSlice(types.Typ[types.Byte])) {
		clone = "bytes.Clone"
	}
	src := types.ExprString(s)
	if isClip(info, base, s) {
		pass.Reportf(call.Pos(), "append(%s[:0:0], %s...) copies %s; use %s(%s) (Go 1.21)", exprident.Indexable(s), src, src, clone, src)
		return
	}
	if typ, ok := nilConversion(info, base); ok {
		pass.Reportf(call.Pos(), "append(%s(nil), %s...) copies %s; use %s(%s), which returns an empty non-nil slice where this returns nil for an empty non-nil %s (Go 1.21)", types.ExprString(typ), src, src, clone, src, src)
	}
}

// isClip reports whether base is s2[:0:0] with s2 the same effect-free
// expression as s. Both the high and the max bound must be the constant 0:
// s[:n:0] with a variable n compiles but panics unless n is 0.
func isClip(info *types.Info, base, s ast.Expr) bool {
	se, ok := base.(*ast.SliceExpr)
	if !ok || se.Low != nil {
		return false
	}
	if !exprident.IsInt(info, se.High, 0) || !exprident.IsInt(info, se.Max, 0) {
		return false // s[:0] has no max; s[:1:1] keeps an element
	}
	return exprident.Same(info, se.X, s)
}

// nilConversion returns the type T as written when e converts nil to it, as
// []T(nil) does. It keeps the parentheses of ([]func())(nil) and (*T)(nil),
// whose message text would not type-check without them. A conversion takes
// exactly one argument, or it would not type-check.
func nilConversion(info *types.Info, e ast.Expr) (ast.Expr, bool) {
	c, ok := e.(*ast.CallExpr)
	if !ok || !info.Types[c.Fun].IsType() || !info.Types[c.Args[0]].IsNil() {
		return nil, false
	}
	return c.Fun, true
}
