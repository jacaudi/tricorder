package sprintfbytes

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.19"

// appendFor returns the fmt.Append* counterpart of a fmt.Sprint* function.
func appendFor(sprint string) string {
	switch sprint {
	case "fmt.Sprintf":
		return "fmt.Appendf"
	case "fmt.Sprint":
		return "fmt.Append"
	case "fmt.Sprintln":
		return "fmt.Appendln"
	}
	return ""
}

// Analyzer suggests fmt.Append* in place of converting fmt.Sprint* output to bytes.
var Analyzer = &analysis.Analyzer{
	Name: "sprintfbytes",
	Doc: `suggests fmt.Appendf over []byte(fmt.Sprintf(...)) and append(b, fmt.Sprintf(...)...)

[]byte(fmt.Sprintf(…)) / append(b, fmt.Sprintf(…)...) → fmt.Append* (no
auto-fix, D7)

(Go 1.19; D7)`,
	URL: rulesurl.TR("sprintfbytes"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		skip := map[ast.Node]bool{}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if isWriteCall(call) {
				skip[ast.Unparen(call.Args[0])] = true // D34: QF1012 and preferFprint cover w.Write([]byte(fmt.Sprintf(...)))
			}
			if objident.Builtin(pass.TypesInfo, call, "append") {
				checkAppend(pass, call, skip)
				return true
			}
			if !skip[call] {
				checkConversion(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// isWriteCall reports whether call is x.Write(arg) with exactly one argument.
func isWriteCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Write" && len(call.Args) == 1
}

// checkAppend handles form 1: append(b, []byte(fmt.Sprintf(...))...) and
// append(b, fmt.Sprintf(...)...). No fix (D7): upstream removed the
// fmt.Appendf rewrite (golang/go#77581).
func checkAppend(pass *analysis.Pass, call *ast.CallExpr, skip map[ast.Node]bool) {
	if len(call.Args) != 2 || !call.Ellipsis.IsValid() {
		return
	}
	arg := ast.Unparen(call.Args[1])
	skip[arg] = true
	inner := arg
	if conv, ok := byteConversion(pass, arg); ok {
		inner = conv
	}
	if name, ok := sprintCall(pass, inner); ok {
		pass.Report(analysis.Diagnostic{
			Pos:     call.Pos(),
			End:     call.End(),
			Message: "appending " + name + " output builds a throwaway string; use " + appendFor(name) + "(" + text(pass.Fset, call.Args[0]) + ", ...) (Go 1.19)",
		})
	}
}

// checkConversion handles form 2: any other []byte(fmt.Sprintf(...)). No fix:
// []byte("") is non-nil while fmt.Appendf(nil, "") is nil (golang/go#77557),
// so the message names the difference (D141).
func checkConversion(pass *analysis.Pass, call *ast.CallExpr) {
	inner, ok := byteConversion(pass, call)
	if !ok {
		return
	}
	if name, ok := sprintCall(pass, inner); ok {
		pass.Reportf(call.Pos(), "[]byte(%s(...)) builds a throwaway string; use %s(nil, ...), which returns nil, not an empty slice, when the output is empty (Go 1.19)", name, appendFor(name))
	}
}

// byteConversion returns x when e is the conversion []byte(x).
func byteConversion(pass *analysis.Pass, e ast.Expr) (ast.Expr, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, false
	}
	tv, ok := pass.TypesInfo.Types[call.Fun]
	if !ok || !tv.IsType() || !types.Identical(tv.Type, types.NewSlice(types.Typ[types.Byte])) {
		return nil, false
	}
	return ast.Unparen(call.Args[0]), true
}

// sprintCall returns the qualified name when e calls fmt.Sprint*. A spread
// call (fmt.Sprintf(format, args...)) matches too: fmt.Append* takes the same
// ...any, so the rewrite compiles unchanged (D141).
func sprintCall(pass *analysis.Pass, e ast.Expr) (string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return "", false
	}
	// Only the qualified form fmt.Sprintf(...) is matched, not a dot import
	// or a parenthesised callee (design D106).
	if _, ok := call.Fun.(*ast.SelectorExpr); !ok {
		return "", false
	}
	name := "fmt." + objident.PkgFunc(pass.TypesInfo, call, "fmt")
	if appendFor(name) == "" {
		return "", false
	}
	return name, true
}

func text(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, n); err != nil {
		return "expr"
	}
	return buf.String()
}
