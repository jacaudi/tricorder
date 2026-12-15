package reqboiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// minInline is the number of functions that build and send a request
// inline from which a package is reported: one-off clients have one or two.
const minInline = 3

// Analyzer reports a package whose functions each build and send an HTTP
// request instead of calling one helper.
var Analyzer = &analysis.Analyzer{
	Name: "reqboiler",
	Doc: `reports a package where 3 or more functions each build and send an HTTP request inline

A function builds a request when it calls http.NewRequest or
http.NewRequestWithContext, or a function or method of its own package
named newRequest, and sends one when it calls a method named Do, do or
send given a *http.Request. A package with 3 or more functions that do
both in their own body (nested function literals included) is reported
once, at the first: send every request through one unexported helper
that builds it, sends it, decodes the response and wraps any error once
with the operation. An unexported function that does both and is called
from elsewhere in the package is the helper and is not counted (an
exported one is API, even when another function calls it), so a package
whose helper the others call is silent, and so are one-off clients with
fewer than 3 (such as two streaming methods that need the raw body). _test.go
files are not counted. Report only.

(go-standards §15.1)`,
	URL: rulesurl.TR("reqboiler"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	var inline []*ast.FuncDecl
	files := scope.Files(pass, false)
	for _, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Body != nil && buildsAndSends(pass.TypesInfo, fd.Body) {
				inline = append(inline, fd)
			}
		}
	}
	helpers := called(pass.TypesInfo, files, inline)
	inline = slices.DeleteFunc(inline, func(fd *ast.FuncDecl) bool { return helpers[fd] })
	if len(inline) < minInline {
		return nil, nil
	}
	var names []string
	for _, fd := range inline[:minInline] {
		names = append(names, name(pass.TypesInfo, fd))
	}
	list := strings.Join(names, ", ")
	if more := len(inline) - minInline; more > 0 {
		list += fmt.Sprintf(" and %d more", more)
	}
	pass.Reportf(inline[0].Name.Pos(), "%d functions build and send a request inline (%s); send every request through one unexported helper that builds it, sends it, decodes the response and wraps any error once with the operation (go-standards §15.1)", len(inline), list)
	return nil, nil
}

// called returns the unexported functions of fds that a call outside their
// own declaration, anywhere in files, invokes: the package's helpers.
func called(info *types.Info, files []*ast.File, fds []*ast.FuncDecl) map[*ast.FuncDecl]bool {
	decl := map[types.Object]*ast.FuncDecl{}
	for _, fd := range fds {
		if !fd.Name.IsExported() { // an exported function is API, even when called inside
			decl[info.Defs[fd.Name]] = fd
		}
	}
	helpers := map[*ast.FuncDecl]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn, _ := typeutil.Callee(info, call).(*types.Func)
			if fn == nil {
				return true
			}
			if fd := decl[fn.Origin()]; fd != nil && (call.Pos() < fd.Pos() || call.End() > fd.End()) {
				helpers[fd] = true
			}
			return true
		})
	}
	return helpers
}

// name returns fd's name as a message gives it: f, T.M or (*T).M.
func name(info *types.Info, fd *ast.FuncDecl) string {
	fn, _ := info.Defs[fd.Name].(*types.Func)
	if fn == nil || fn.Signature().Recv() == nil {
		return fd.Name.Name
	}
	t := fn.Signature().Recv().Type()
	named, _ := typeident.ReceiverBase(t)
	switch _, ptr := t.(*types.Pointer); {
	case named == nil:
		return fd.Name.Name
	case ptr:
		return "(*" + named.Obj().Name() + ")." + fd.Name.Name
	}
	return named.Obj().Name() + "." + fd.Name.Name
}

// buildsAndSends reports whether body both builds and sends a request.
func buildsAndSends(info *types.Info, body *ast.BlockStmt) bool {
	var builds, sends bool
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			builds = builds || build(info, call)
			sends = sends || send(info, call)
		}
		return !builds || !sends
	})
	return builds && sends
}

// build reports whether call is http.NewRequest, http.NewRequestWithContext
// or a newRequest of the package being checked.
func build(info *types.Info, call *ast.CallExpr) bool {
	if strings.HasPrefix(objident.PkgFunc(info, call, "net/http"), "NewRequest") {
		return true
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	return ok && fn.Name() == "newRequest" // unexported: the package's own
}

// send reports whether call is a method named Do, do or send given a
// *http.Request.
func send(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !slices.Contains([]string{"Do", "do", "send"}, sel.Sel.Name) {
		return false
	}
	return slices.ContainsFunc(call.Args, func(a ast.Expr) bool { return typeident.IsOrPtr(info.TypeOf(a), "net/http", "Request") })
}
