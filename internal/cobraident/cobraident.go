package cobraident

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// Path is cobra's import path.
const Path = "github.com/spf13/cobra"

// IsCommand reports whether t is cobra.Command or *cobra.Command.
func IsCommand(t types.Type) bool {
	return typeident.IsOrPtr(t, Path, "Command")
}

// IsHandlerField reports whether name is a cobra.Command field that holds a
// handler function.
func IsHandlerField(name string) bool { //nolint:tricorder // strenum: name is a field name read from source, matched against cobra.Command's handler fields
	switch name {
	case
		"Run", "RunE",
		"PreRun", "PreRunE",
		"PostRun", "PostRunE",
		"PersistentPreRun", "PersistentPreRunE",
		"PersistentPostRun", "PersistentPostRunE":
		return true
	default:
		return false
	}
}

// Handlers returns the bodies of the handler functions set on cobra commands
// in files, each once, in the order they are found. A handler is a function
// literal, or a function or method declared in files, assigned to a handler
// field in a cobra.Command literal or by x.<Field> = v. Handlers declared in
// other packages are skipped, and so is any other value: a variable, a call
// result, or an explicitly instantiated generic function (RunE: h[T]).
//
// A handler nested inside another handler's body is not returned on its own:
// walking the outer body, function literals included, already covers it, so
// a caller that walks every returned body sees each statement once.
func Handlers(pass *analysis.Pass, files []*ast.File) []*ast.BlockStmt {
	decls := FuncDecls(pass, files)
	seen := map[*ast.BlockStmt]bool{}
	var bodies []*ast.BlockStmt
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			for _, v := range handlerValues(pass, n) {
				body := handlerBody(pass, decls, v)
				if body != nil && !seen[body] {
					seen[body] = true
					bodies = append(bodies, body)
				}
			}
			return true
		})
	}
	return outermost(bodies)
}

// outermost returns bodies without the ones nested inside another of them.
func outermost(bodies []*ast.BlockStmt) []*ast.BlockStmt {
	var outer []*ast.BlockStmt
	for _, body := range bodies {
		nested := slices.ContainsFunc(bodies, func(other *ast.BlockStmt) bool {
			return other != body && other.Pos() <= body.Pos() && body.End() <= other.End()
		})
		if !nested {
			outer = append(outer, body)
		}
	}
	return outer
}

// FuncDecls maps each function and method declared with a body in files to
// its declaration. A generic function is keyed by its origin.
func FuncDecls(pass *analysis.Pass, files []*ast.File) map[*types.Func]*ast.FuncDecl {
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func); ok {
				decls[fn] = fd
			}
		}
	}
	return decls
}

// handlerValues returns the values n assigns to cobra.Command handler
// fields: the handler keys of a command literal, or the right-hand sides of
// x.<Field> = v assignments to a command.
func handlerValues(pass *analysis.Pass, n ast.Node) []ast.Expr {
	var values []ast.Expr
	switch n := n.(type) {
	case *ast.CompositeLit:
		if !IsCommand(pass.TypesInfo.TypeOf(n)) {
			return nil
		}
		for _, elt := range n.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if key, ok := kv.Key.(*ast.Ident); ok && IsHandlerField(key.Name) {
				values = append(values, kv.Value)
			}
		}
	case *ast.AssignStmt:
		if len(n.Lhs) != len(n.Rhs) {
			return nil
		}
		for i, lhs := range n.Lhs {
			sel, ok := lhs.(*ast.SelectorExpr)
			if ok && IsHandlerField(sel.Sel.Name) && IsCommand(pass.TypesInfo.TypeOf(sel.X)) {
				values = append(values, n.Rhs[i])
			}
		}
	}
	return values
}

// handlerBody returns the body of the function v denotes, or nil when v is
// not a function literal or a function declared in decls.
func handlerBody(pass *analysis.Pass, decls map[*types.Func]*ast.FuncDecl, v ast.Expr) *ast.BlockStmt {
	var id *ast.Ident
	switch v := ast.Unparen(v).(type) {
	case *ast.FuncLit:
		return v.Body
	case *ast.Ident:
		id = v
	case *ast.SelectorExpr:
		id = v.Sel
	default:
		return nil
	}
	fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	if fd, ok := decls[fn.Origin()]; ok {
		return fd.Body
	}
	return nil
}
