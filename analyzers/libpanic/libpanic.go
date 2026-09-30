package libpanic

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports panics in non-main, non-test code.
var Analyzer = &analysis.Analyzer{
	Name: "libpanic",
	Doc:  "reports a panic in library code outside Must* and recovering functions (go-standards §4.5)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-libpanic",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && isBuiltin(pass, call, "panic") && !exempt(pass, stack) {
				pass.Reportf(call.Pos(), "panic in library code; return an error, or move it into a Must* function (go-standards §4.5)")
			}
			return true
		})
	}
	return nil, nil
}

// exempt reports whether a panic under stack is allowed: in a Must* or init
// function, or in any enclosing function that calls recover.
func exempt(pass *analysis.Pass, stack []ast.Node) bool {
	for _, n := range stack {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			if isMust(fn.Name.Name) || (fn.Recv == nil && fn.Name.Name == "init") || callsBuiltin(pass, fn.Body, "recover") {
				return true
			}
		case *ast.FuncLit:
			if callsBuiltin(pass, fn.Body, "recover") {
				return true
			}
		}
	}
	return false
}

// isMust reports whether name is Must or must, or starts with either followed
// by an upper-case letter or a digit.
func isMust(name string) bool {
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

// callsBuiltin reports whether node contains a call to the named builtin.
func callsBuiltin(pass *analysis.Pass, node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && isBuiltin(pass, call, name) {
			found = true
		}
		return !found
	})
	return found
}

// isBuiltin reports whether call calls the named builtin function.
func isBuiltin(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	return ok && pass.TypesInfo.Uses[id] == types.Universe.Lookup(name)
}
