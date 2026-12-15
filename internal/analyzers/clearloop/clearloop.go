package clearloop

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// Analyzer reports loops that empty a map or zero a slice or array one element at a time.
var Analyzer = &analysis.Analyzer{
	Name: "clearloop",
	Doc: `reports a loop that empties a map or zeroes a slice or array; use clear

Loop that deletes every key of a map or zeroes every element of a slice →
clear; of an array (or a pointer to one) → clear(a[:]) (no auto-fix)

A zero-length array ([0]T, or a pointer to one) is not reported: its loop runs
zero times, but clear(p[:]) on a nil *[0]T panics (D135).

(Go 1.21)`,
	URL: rulesurl.TR("clearloop"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch loop := n.(type) {
			case *ast.RangeStmt:
				checkMap(pass, loop)
				checkSlice(pass, loop)
			case *ast.ForStmt:
				checkSlice(pass, loop)
			}
			return true
		})
	}
	return nil, nil
}

// checkMap reports for k := range m { delete(m, k) }. info.Defs has k only
// when the loop declares it with :=, so the IsVar check also rejects
// for k = range m. A value variable needs no check: delete(m, k) cannot use
// it, and an unused loop variable does not compile.
func checkMap(pass *analysis.Pass, loop *ast.RangeStmt) {
	info := pass.TypesInfo
	m, ok := info.TypeOf(loop.X).Underlying().(*types.Map)
	if !ok || mayHoldNaN(m.Key()) {
		return
	}
	key, _ := loop.Key.(*ast.Ident)
	call := soleCall(loop.Body)
	if call == nil || !objident.Builtin(info, call, "delete") {
		return
	}
	if !exprident.Same(info, call.Args[0], loop.X) || !stmtident.IsVar(info, call.Args[1], info.Defs[key]) || !objident.PredeclaredAt(pass.Pkg.Scope().Innermost(loop.Pos()), loop.Pos(), "clear") {
		return
	}
	x := types.ExprString(ast.Unparen(loop.X))
	pass.Reportf(loop.Pos(), "loop deletes every key of %s one at a time; use clear(%s) (Go 1.21)", x, x)
}

// checkSlice reports for i := range s { s[i] = <zero> }, and the range-over-len
// and three-clause spellings of the same loop.
func checkSlice(pass *analysis.Pass, stmt ast.Stmt) {
	info := pass.TypesInfo
	// A value variable needs no check: s[i] = <zero> cannot use it, and an
	// unused loop variable does not compile.
	loop, ok := stmtident.VisitIndexLoop(info, stmt)
	if !ok || len(loop.Body.List) != 1 || loop.Array && zeroLength(info.TypeOf(loop.Slice)) {
		return
	}
	assign, ok := loop.Body.List[0].(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 {
		return
	}
	index, ok := ast.Unparen(assign.Lhs[0]).(*ast.IndexExpr)
	if !ok || !exprident.Same(info, index.X, loop.Slice) || !stmtident.IsVar(info, index.Index, info.Defs[loop.Index]) {
		return
	}
	if !isZero(info, assign.Rhs[0], info.TypeOf(index)) || !objident.PredeclaredAt(pass.Pkg.Scope().Innermost(stmt.Pos()), stmt.Pos(), "clear") {
		return
	}
	s := types.ExprString(loop.Slice)
	arg := s
	if loop.Array { // clear takes a map or a slice, so an array goes through its slice
		if _, deref := loop.Slice.(*ast.StarExpr); deref {
			arg = "(" + s + ")"
		}
		arg += "[:]"
	}
	pass.Reportf(stmt.Pos(), "loop zeroes every element of %s one at a time; use clear(%s) (Go 1.21)", s, arg)
}

// soleCall returns the call when body is exactly one expression statement
// holding a call.
func soleCall(body *ast.BlockStmt) *ast.CallExpr {
	if len(body.List) != 1 {
		return nil
	}
	stmt, ok := body.List[0].(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, _ := stmt.X.(*ast.CallExpr)
	return call
}

// mayHoldNaN reports whether a map key of type t can be NaN (design D144):
// delete never finds a NaN key, so a delete loop leaves it behind and clear
// removes it. An interface key can hold a float dynamically.
func mayHoldNaN(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Basic:
		return t.Info()&(types.IsFloat|types.IsComplex) != 0
	case *types.Struct:
		for field := range t.Fields() {
			if mayHoldNaN(field.Type()) {
				return true
			}
		}
	case *types.Array:
		return mayHoldNaN(t.Elem())
	case *types.Interface:
		return true
	}
	return false
}

// isZero reports whether e is written as the zero value of elem: a zero basic
// literal of elem's own type, false, nil for an elem that can be nil, or an
// empty composite literal of a struct or array elem. A named constant is not
// a zero (design D144): its value can be re-pointed later.
func isZero(info *types.Info, e ast.Expr, elem types.Type) bool {
	e = ast.Unparen(e)
	tv := info.Types[e]
	switch e := e.(type) {
	case *ast.BasicLit:
		return zeroConst(tv.Value) && types.Identical(tv.Type, elem)
	case *ast.Ident:
		switch info.Uses[e] {
		case types.Universe.Lookup("false"):
			return types.Identical(tv.Type, elem)
		case types.Universe.Lookup("nil"):
			return true // nil compiles only for an elem that can be nil
		}
	case *ast.CompositeLit: // any literal assignable to elem has elem's underlying type
		if len(e.Elts) > 0 {
			return false
		}
		switch elem.Underlying().(type) {
		case *types.Struct, *types.Array:
			return true
		}
	}
	return false
}

// zeroConst reports whether the value of a basic literal, a string or a
// number, is zero.
func zeroConst(v constant.Value) bool {
	if v.Kind() == constant.String {
		return constant.StringVal(v) == ""
	}
	return constant.Sign(v) == 0
}

// zeroLength reports whether t is [0]T or a pointer to one: its loop runs zero
// times, while clear(p[:]) on a nil *[0]T panics (D135).
func zeroLength(t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	a, ok := t.Underlying().(*types.Array)
	return ok && a.Len() == 0
}
