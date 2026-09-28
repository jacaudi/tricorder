package sprintfbytes

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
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
	Doc:  "suggests fmt.Appendf over []byte(fmt.Sprintf(...)) (Go 1.19; D7)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-sprintfbytes",
	Run:  run,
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
			if isBuiltin(pass, call, "append") {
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
// append(b, fmt.Sprintf(...)...).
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
	sprint, name, ok := sprintCall(pass, inner)
	if !ok {
		return
	}
	dst := call.Args[0]
	d := analysis.Diagnostic{
		Pos:     call.Pos(),
		End:     call.End(),
		Message: "appending " + name + " output builds a throwaway string; use " + appendFor(name) + "(" + text(pass.Fset, dst) + ", ...) (Go 1.19)",
	}
	if types.Identical(pass.TypesInfo.TypeOf(dst), types.NewSlice(types.Typ[types.Byte])) {
		args := make([]string, 0, len(sprint.Args)+1)
		args = append(args, text(pass.Fset, dst))
		for _, a := range sprint.Args {
			args = append(args, text(pass.Fset, a))
		}
		d.SuggestedFixes = []analysis.SuggestedFix{{
			Message:   "replace with " + appendFor(name),
			TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(appendFor(name) + "(" + join(args) + ")")}},
		}}
	}
	pass.Report(d)
}

// checkConversion handles form 2: any other []byte(fmt.Sprintf(...)). No fix:
// []byte("") is non-nil while fmt.Appendf(nil, "") is nil (golang/go#77557).
func checkConversion(pass *analysis.Pass, call *ast.CallExpr) {
	inner, ok := byteConversion(pass, call)
	if !ok {
		return
	}
	if _, name, ok := sprintCall(pass, inner); ok {
		pass.Reportf(call.Pos(), "[]byte(%s(...)) builds a throwaway string; use %s(nil, ...) (Go 1.19)", name, appendFor(name))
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

// sprintCall returns the call and its qualified name when e calls fmt.Sprint*.
func sprintCall(pass *analysis.Pass, e ast.Expr) (*ast.CallExpr, string, bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil, "", false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, "", false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" {
		return nil, "", false
	}
	name := "fmt." + fn.Name()
	if appendFor(name) == "" {
		return nil, "", false
	}
	return call, name, true
}

func isBuiltin(pass *analysis.Pass, call *ast.CallExpr, name string) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	b, ok := pass.TypesInfo.Uses[id].(*types.Builtin)
	return ok && b.Name() == name
}

func text(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, n); err != nil {
		return "expr"
	}
	return buf.String()
}

func join(parts []string) string {
	var buf bytes.Buffer
	for i, p := range parts {
		if i > 0 {
			buf.WriteString(", ")
		}
		buf.WriteString(p)
	}
	return buf.String()
}
