package objident

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// Predeclared reports whether e is an identifier that denotes the
// predeclared identifier name, such as iota. An identifier that a
// declaration shadows is not one. Predeclared does not look through
// parentheses.
func Predeclared(info *types.Info, e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	if !ok {
		return false
	}
	obj := types.Universe.Lookup(name)
	return obj != nil && info.Uses[id] == obj
}

// Builtin reports whether call invokes the predeclared identifier name,
// looking through parentheses around the callee. name is normally a builtin
// function such as panic; a predeclared type name such as string matches a
// conversion.
func Builtin(info *types.Info, call *ast.CallExpr, name string) bool {
	return Predeclared(info, ast.Unparen(call.Fun), name)
}

// PkgFunc returns the name of the function call invokes when that is a
// package-level function of the package whose import path is path. It
// returns "" for anything else: a method, a builtin, a conversion, a
// function held in a variable, or a function of another package.
func PkgFunc(info *types.Info, call *ast.CallExpr, path string) string {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != path || fn.Signature().Recv() != nil {
		return ""
	}
	return fn.Name()
}

// PredeclaredAt reports whether name, looked up at pos in sc, the innermost
// scope holding pos (pkg.Scope().Innermost(pos)), denotes the predeclared
// identifier name, so a suggestion that writes name there (new(x), clear(m))
// means the builtin. A declaration in scope at pos shadows it. A nil sc, for a
// pos no scope holds, finds nothing.
func PredeclaredAt(sc *types.Scope, pos token.Pos, name string) bool {
	_, obj := sc.LookupParent(name, pos)
	return obj != nil && obj == types.Universe.Lookup(name)
}

// PackageAt reports whether a suggestion that writes path.F at pos in pkg
// (cmp.Or, slices.Sorted) means the standard library package path, whose name
// is its path: the name is either unbound there, so the file can import the
// package, or it already names that import. A local variable, a package-level
// declaration or an import of another package with that name takes it.
func PackageAt(pkg *types.Package, pos token.Pos, path string) bool {
	sc := pkg.Scope().Innermost(pos)
	if sc == nil {
		return false
	}
	_, obj := sc.LookupParent(path, pos)
	if obj == nil {
		return true
	}
	name, ok := obj.(*types.PkgName)
	return ok && name.Imported().Path() == path
}
