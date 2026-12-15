package ptrparam

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/optionident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports a pointer parameter read only through the pointer.
var Analyzer = &analysis.Analyzer{
	Name: "ptrparam",
	Doc: `reports a pointer-to-basic or pointer-to-interface-alias parameter that is only read as *p; take the value

Parameter of pointer-to-basic type (byte, rune and named types whose
underlying type is basic included) or of pointer to an alias of an interface
(*any), used at least once and only as a read *p (no comparison with nil, no
*p = …, *p += …, *p++ or range into *p, no &*p or pointer method on *p, no use
of p itself) → take the value; checks function declarations and function
literals bound to a local variable of unnamed function type whose every use is
as a call's function; skips methods whose name and signature match a method of
an exported interface in a directly imported package or of an interface
declared in this package, functions used as values, unbound function literals,
functions with a functional-option result (optionstyle's), pointers to type
parameters, and *map, *chan and non-alias *interface parameters (gocritic
ptrToRefParam); _test.go files included. Known false positive: a pointee read
repeatedly, in a loop or callback, to see changes made elsewhere; suppress
with //nolint:tricorder // ptrparam: <why>

(Go code review comments: pass values)`,
	URL: rulesurl.TR("ptrparam"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	// Value uses are collected from every file, generated ones included, as
	// chandir does: a function referenced only from generated code still has
	// a forced signature.
	asValue := objident.UsedAsValues(info, pass.Files)
	for _, f := range scope.Files(pass, true) {
		called := calledOnly(info, f)
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				// Not ifaceident.Fixed: its extra override clause guards renames, which
				// still compile through the promoted method; a retyped override does not
				// compile, so an overriding method is reported like any other (C4).
				fn, ok := info.Defs[n.Name].(*types.Func)
				if ok && n.Body != nil && !asValue[fn] && !ifaceident.Foreign(pass.Pkg, fn) && !ifaceident.Local(pass.Pkg, fn) {
					check(pass, fn.Signature(), n.Type, n.Body)
				}
			case *ast.AssignStmt:
				if len(n.Lhs) == len(n.Rhs) {
					for i, lhs := range n.Lhs {
						checkBound(pass, called, lhs, n.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				if len(n.Names) == len(n.Values) {
					for i, name := range n.Names {
						checkBound(pass, called, name, n.Values[i])
					}
				}
			}
			return true
		})
	}
	return nil, nil
}

// checkBound checks value, the value a declaration gives lhs, when it is a
// function literal and lhs a local variable of an unnamed function type
// whose every use is as the function of a call: only the literal itself
// then dictates its signature.
func checkBound(pass *analysis.Pass, called map[*types.Var]bool, lhs, value ast.Expr) {
	lit, ok := ast.Unparen(value).(*ast.FuncLit)
	if !ok {
		return
	}
	id, ok := lhs.(*ast.Ident)
	if !ok {
		return
	}
	v, ok := pass.TypesInfo.Defs[id].(*types.Var)
	if !ok || v.Parent() == pass.Pkg.Scope() || !called[v] {
		return
	}
	if sig, ok := v.Type().(*types.Signature); ok {
		check(pass, sig, lit.Type, lit.Body)
	}
}

// check reports each parameter of a function with signature sig, type ft and
// body that is a pointer to a basic type or to an alias of an interface and
// is read only as *p. A function with an option result is optionstyle's.
func check(pass *analysis.Pass, sig *types.Signature, ft *ast.FuncType, body *ast.BlockStmt) {
	for v := range sig.Results().Variables() {
		if optionident.IsOption(pass.Pkg, v.Type()) {
			return
		}
	}
	for _, field := range ft.Params.List {
		for _, id := range field.Names {
			v, ok := pass.TypesInfo.Defs[id].(*types.Var)
			if !ok {
				continue
			}
			elem, ok := pointee(v.Type())
			if !ok || !readOnly(pass.TypesInfo, body, v) {
				continue
			}
			t := types.TypeString(elem, types.RelativeTo(pass.Pkg))
			pass.Reportf(id.Pos(), "%s is a *%s read only as *%[1]s; take the %[2]s value instead, and callers then dereference at the call, so a nil argument panics there (Go code review comments: pass values)", id.Name, t)
		}
	}
}

// pointee returns the type t points to when t, through aliases, is a pointer
// to a basic type, a named type whose underlying type is basic included, or
// to an alias of an interface (any). A type parameter, whose underlying type
// is its constraint, is neither; pointers to map, chan and non-alias
// interface types are gocritic's ptrToRefParam.
func pointee(t types.Type) (types.Type, bool) {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil, false
	}
	elem := ptr.Elem()
	if _, ok := types.Unalias(elem).(*types.TypeParam); ok {
		return nil, false
	}
	if _, ok := elem.(*types.Alias); ok && types.IsInterface(elem) {
		return elem, true
	}
	_, basic := elem.Underlying().(*types.Basic)
	return elem, basic
}

// readOnly reports whether body uses v at least once, function literals
// included, and every use is a read *v: each use is the operand of a *v, no
// *v is written through (*v = …, *v += …, *v++, a range key or value) or
// addressed (&*v, or a pointer method called on *v), so v itself, which a nil
// comparison or passing the pointer on would use, never appears alone.
func readOnly(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	deref := func(e ast.Expr) bool {
		star, ok := ast.Unparen(e).(*ast.StarExpr)
		return ok && stmtident.IsVar(info, star.X, v)
	}
	uses, reads, written := 0, 0, false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if info.Uses[n] == v {
				uses++
			}
		case *ast.StarExpr:
			if deref(n) {
				reads++
			}
		}
		written = written || writes(info, n, deref)
		return true
	})
	return uses > 0 && uses == reads && !written
}

// writes reports whether n assigns to an expression that deref matches,
// increments it, ranges into it or takes its address.
func writes(info *types.Info, n ast.Node, deref func(ast.Expr) bool) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return slices.ContainsFunc(n.Lhs, deref)
	case *ast.IncDecStmt:
		return deref(n.X)
	case *ast.RangeStmt:
		return deref(n.Key) || deref(n.Value)
	}
	x := exprident.AddressOf(info, n)
	return x != nil && deref(x)
}

// calledOnly returns the variables of f whose every use is as the function
// of a call, through parentheses.
func calledOnly(info *types.Info, f *ast.File) map[*types.Var]bool {
	callees := map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
				callees[id] = true
			}
		}
		return true
	})
	called := map[*types.Var]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if v, ok := info.Uses[id].(*types.Var); ok {
			prev, seen := called[v]
			called[v] = callees[id] && (prev || !seen)
		}
		return true
	})
	return called
}
