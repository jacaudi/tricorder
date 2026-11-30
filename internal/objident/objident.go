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

// Const returns the constant that e names, an identifier or a qualified
// identifier (pkg.Name), looking through parentheses, or nil when e names
// anything else. The predeclared true, false and iota are constants too.
func Const(info *types.Info, e ast.Expr) *types.Const {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return nil
	}
	k, _ := info.Uses[id].(*types.Const)
	return k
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

// Spawner returns the function call invokes when that function runs its
// function argument, the last, in a new goroutine: (*sync.WaitGroup).Go,
// errgroup's (*Group).Go or TryGo, time.AfterFunc, or context.AfterFunc
// (its f, argument 1). It reports false for any other call, so a toolchain
// without WaitGroup.Go matches nothing.
func Spawner(info *types.Info, call *ast.CallExpr) (*types.Func, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return nil, false
	}
	switch fn.FullName() {
	case
		"(*sync.WaitGroup).Go",
		"(*golang.org/x/sync/errgroup.Group).Go",
		"(*golang.org/x/sync/errgroup.Group).TryGo",
		"time.AfterFunc",
		"context.AfterFunc":
		return fn, true
	}
	return nil, false
}

// FuncDecls maps each function and method declared with a body in files to
// its declaration. A generic function is keyed by its origin.
func FuncDecls(info *types.Info, files []*ast.File) map[*types.Func]*ast.FuncDecl {
	decls := map[*types.Func]*ast.FuncDecl{}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			if fn, ok := info.Defs[fd.Name].(*types.Func); ok {
				decls[fn] = fd
			}
		}
	}
	return decls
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

// UsedAsValues returns the declared functions and methods referenced
// anywhere other than as the callee of a call: their signatures may be
// forced by a func type, so their parameters are not theirs to change.
// Uses are keyed by Origin so a use of an instantiated generic function or
// method matches its declaration.
func UsedAsValues(info *types.Info, files []*ast.File) map[types.Object]bool {
	callees := map[*ast.Ident]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id := calleeName(call.Fun); id != nil {
					callees[id] = true
				}
			}
			return true
		})
	}
	used := map[types.Object]bool{}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok || callees[id] {
				return true
			}
			if fn, ok := info.Uses[id].(*types.Func); ok {
				used[fn.Origin()] = true
			}
			return true
		})
	}
	return used
}

// GoOnly returns the declared functions and methods whose every reference in
// files names the function a go statement starts, keyed by Origin. A function
// files never reference is not one: a caller elsewhere may wait for it.
func GoOnly(info *types.Info, files []*ast.File) map[types.Object]bool {
	started := map[*ast.Ident]bool{}
	only := map[types.Object]bool{}
	for _, f := range files {
		// Preorder: a go statement is visited before the name it starts.
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.GoStmt:
				if id := calleeName(n.Call.Fun); id != nil {
					started[id] = true
				}
			case *ast.Ident:
				if fn, ok := info.Uses[n].(*types.Func); ok {
					all, seen := only[fn.Origin()]
					only[fn.Origin()] = started[n] && (all || !seen)
				}
			}
			return true
		})
	}
	return only
}

// calleeName returns the identifier naming the called function in f(),
// pkg.F(), x.M(), f[T]() and x.M[T](), looking through parentheses.
func calleeName(fun ast.Expr) *ast.Ident {
	fun = ast.Unparen(fun)
	switch idx := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(idx.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(idx.X)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		return sel.Sel
	}
	id, _ := fun.(*ast.Ident)
	return id
}

// Collides reports whether renaming obj to name would collide: name is
// declared in obj's scope or an enclosing one (the universe and the file's
// imports included), or in a scope nested in obj's scope, where the new name
// would hide or be hidden by it. For a local only the nested scopes that end
// after obj's position count, so a name in an earlier unrelated scope does
// not. For a package-level object every nested scope counts, the file scopes,
// and with them each file's imports, among them. obj must have a parent scope,
// which a method and a struct field lack and Collides does not support; a
// blank function lacks one too, has nothing to collide with, and reports false.
func Collides(pkg *types.Package, obj types.Object, name string) bool {
	sc := obj.Parent()
	if sc == nil {
		return false
	}
	if _, found := sc.LookupParent(name, token.NoPos); found != nil {
		return true
	}
	pos := obj.Pos()
	if sc == pkg.Scope() {
		pos = token.NoPos
	}
	return declaredBelow(sc, name, pos)
}

// declaredBelow reports whether name is declared in a scope nested in sc that
// ends after pos.
func declaredBelow(sc *types.Scope, name string, pos token.Pos) bool {
	for child := range sc.Children() {
		if child.End() > pos && (child.Lookup(name) != nil || declaredBelow(child, name, pos)) {
			return true
		}
	}
	return false
}
