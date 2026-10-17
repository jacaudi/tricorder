package panicident

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jacaudi/tricorder/internal/objident"
)

// IsMust reports whether name is Must or must, or starts with either followed
// by an upper-case letter or a digit: the name of a function allowed to panic.
func IsMust(name string) bool {
	rest, ok := strings.CutPrefix(name, "Must")
	if !ok {
		rest, ok = strings.CutPrefix(name, "must")
	}
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return unicode.IsUpper(r) || unicode.IsDigit(r)
}

// Recovered reports whether a function around a node calls the builtin
// recover. stack holds the node's ancestors, outermost first, as
// ast.PreorderStack passes them. Every function literal around the node and
// the function declaration around those are checked, and a recover anywhere
// in one of their bodies counts, nested function literals included.
func Recovered(info *types.Info, stack []ast.Node) bool {
	for _, n := range stack {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			if recovers(info, n) {
				return true
			}
		}
	}
	return false
}

// recovers reports whether fn, a function declaration or literal, contains a
// call to the builtin recover.
func recovers(info *types.Info, fn ast.Node) bool {
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && objident.Builtin(info, call, "recover") {
			found = true
		}
		return !found
	})
	return found
}
