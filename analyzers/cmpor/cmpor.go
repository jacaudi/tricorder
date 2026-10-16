package cmpor

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

const gate = "go1.22"

// maxFold is the longest initializer, in characters, a folded message quotes;
// a longer one prints as an ellipsis.
const maxFold = 40

// Analyzer reports if x == <zero> { x = d }, singly or in a chain on the same
// x, which x = cmp.Or(x, d, ...) replaces.
var Analyzer = &analysis.Analyzer{
	Name: "cmpor",
	Doc:  "reports a zero-value default written as an if statement; use cmp.Or (Go 1.22)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cmpor",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		escaped := escapes(pass.TypesInfo, f)
		written := writes(pass.TypesInfo, f)
		stmtident.Lists(f, func(list []ast.Stmt) {
			checkList(pass, list, escaped, written)
		})
	}
	return nil, nil
}

// guard is one if x == <zero> { x = d }.
type guard struct {
	x, d ast.Expr
}

// checkList reports each run of guards on the same x in list once, at its
// first if.
func checkList(pass *analysis.Pass, list []ast.Stmt, escaped, written map[types.Object]bool) {
	for i := 0; i < len(list); {
		g, ok := match(pass, list[i], escaped, written)
		if !ok {
			i++
			continue
		}
		ds := []ast.Expr{g.d}
		j := i + 1
		for ; j < len(list); j++ {
			next, ok := match(pass, list[j], escaped, written)
			if !ok || !exprident.Same(pass.TypesInfo, g.x, next.x) {
				break
			}
			ds = append(ds, next.d)
		}
		report(pass, list, i, g.x, ds)
		i = j
	}
}

// match recognizes stmt as if x == <zero> { x = d } (design §6.1 conditions 1
// to 6) where x = cmp.Or(x, d) is equivalent and compiles at stmt.
func match(pass *analysis.Pass, stmt ast.Stmt, escaped, written map[types.Object]bool) (guard, bool) {
	info := pass.TypesInfo
	ifs, ok := stmt.(*ast.IfStmt)
	if !ok || ifs.Init != nil || ifs.Else != nil || len(ifs.Body.List) != 1 {
		return guard{}, false
	}
	cond, ok := ast.Unparen(ifs.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.EQL || !isZero(info, cond.Y, info.TypeOf(cond.X)) {
		return guard{}, false
	}
	as, ok := ifs.Body.List[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || !exprident.Same(info, cond.X, as.Lhs[0]) {
		return guard{}, false
	}
	x, d := ast.Unparen(cond.X), ast.Unparen(as.Rhs[0])
	if !local(info, x, escaped) || !fallback(info, x, d, escaped, written) || !objident.PackageAt(pass.Pkg, ifs.Pos(), "cmp") {
		return guard{}, false
	}
	return guard{x: x, d: d}, true
}

// isZero reports whether e is the zero value of t written as a literal: nil,
// or false or a basic literal whose value is zero ("", 0, 0.0, 0x0), of type
// t. A named constant is never a zero, since it can be re-pointed later
// (D144), and an interface compared with 0 or false is not compared with its
// zero value, nil.
func isZero(info *types.Info, e ast.Expr, t types.Type) bool {
	e = ast.Unparen(e)
	if objident.Predeclared(info, e, "nil") {
		return true
	}
	if !types.Identical(info.TypeOf(e), t) {
		return false
	}
	if objident.Predeclared(info, e, "false") {
		return true
	}
	v := info.Types[e].Value
	if _, ok := e.(*ast.BasicLit); !ok || v == nil {
		return false
	}
	if v.Kind() == constant.String {
		return constant.StringVal(v) == ""
	}
	return constant.Sign(v) == 0
}

// local reports whether x is a comparable, non-error variable of the
// enclosing function, or a field of one reached without a pointer, that no
// other code can be reading while cmp.Or writes it (D138): its root is a
// local variable or parameter, not captured by a function literal and with
// its address never taken. A type parameter is skipped.
func local(info *types.Info, x ast.Expr, escaped map[types.Object]bool) bool {
	t := info.TypeOf(x)
	if _, param := types.Unalias(t).(*types.TypeParam); param || !types.Comparable(t) || typeident.IsError(t) {
		return false
	}
	if !exprident.Direct(info, x) {
		return false
	}
	v, ok := rootVar(info, x)
	return ok && v.Parent() != v.Pkg().Scope() && !escaped[v]
}

// rootVar returns the variable at the root of e through field selections and
// indexes (x, x.f, x[i].f).
func rootVar(info *types.Info, e ast.Expr) (*types.Var, bool) {
	for {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			e = x.X
			continue
		case *ast.IndexExpr:
			e = x.X
			continue
		}
		break
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil, false
	}
	v, ok := info.Uses[id].(*types.Var)
	return v, ok
}

// fallback reports whether cmp.Or can evaluate d even when x is set: d is a
// constant, or a reference other than x that dereferences no pointer, so it
// has no effect and cannot panic, and whose root is not a local that other
// code can reach and that is written after its declaration (D138: cmp.Or
// reads d where the if did not, and a read races only with a write); and d
// has x's type. A float or complex x needs a constant d: when x and a
// variable d are both zero, the if leaves x as d, which may be -0.0, where
// cmp.Or returns +0.0 (probed).
func fallback(info *types.Info, x, d ast.Expr, escaped, written map[types.Object]bool) bool {
	t := info.TypeOf(x)
	if !types.Identical(info.TypeOf(d), t) {
		return false
	}
	if info.Types[d].Value != nil {
		return true
	}
	if b, ok := t.Underlying().(*types.Basic); ok && b.Info()&(types.IsFloat|types.IsComplex) != 0 {
		return false
	}
	if !exprident.Direct(info, d) || exprident.Same(info, x, d) {
		return false
	}
	v, ok := rootVar(info, d)
	return !ok || !escaped[v] || !written[v]
}

// escapes returns the variables of f that code other than their own function
// body can reach: those a function literal captures, and those whose address,
// or the address of a part of which, is taken, explicitly or implicitly
// (exprident.AddressOf).
func escapes(info *types.Info, f *ast.File) map[types.Object]bool {
	escaped := map[types.Object]bool{}
	mark := func(e ast.Expr) bool {
		if id, ok := e.(*ast.Ident); ok {
			escaped[info.Uses[id]] = true
		}
		return false
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if x := exprident.AddressOf(info, n); x != nil {
			exprident.PartOf(info, x, mark)
		}
		lit, ok := n.(*ast.FuncLit)
		if !ok {
			return true
		}
		ast.Inspect(lit.Body, func(m ast.Node) bool {
			if id, ok := m.(*ast.Ident); ok {
				if v, ok := info.Uses[id].(*types.Var); ok && (v.Pos() < lit.Pos() || v.Pos() >= lit.End()) {
					escaped[v] = true
				}
			}
			return true
		})
		return true
	})
	return escaped
}

// writes returns the variables of f that are written after their declaration:
// assigned (including a := redeclaration), incremented, assigned by a range
// with =, or whose address, or a part's, is taken, and named results, which
// every return writes.
func writes(info *types.Info, f *ast.File) map[types.Object]bool {
	written := map[types.Object]bool{}
	root := func(e ast.Expr) {
		if v, ok := rootVar(info, e); ok {
			written[v] = true
		}
	}
	mark := func(e ast.Expr) bool {
		if id, ok := e.(*ast.Ident); ok {
			written[info.Uses[id]] = true
		}
		return false
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if x := exprident.AddressOf(info, n); x != nil {
			exprident.PartOf(info, x, mark)
		}
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, l := range n.Lhs {
				root(l)
			}
		case *ast.IncDecStmt:
			root(n.X)
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				for _, e := range []ast.Expr{n.Key, n.Value} {
					if e != nil {
						root(e)
					}
				}
			}
		case *ast.FuncType:
			if n.Results != nil {
				for _, field := range n.Results.List {
					for _, name := range field.Names {
						written[info.Defs[name]] = true // every return writes it
					}
				}
			}
		}
		return true
	})
	return written
}

// report reports the guards list[i:] on x, with fallbacks ds in order. When
// the statement before the first guard is x := a, the message folds it.
func report(pass *analysis.Pass, list []ast.Stmt, i int, x ast.Expr, ds []ast.Expr) {
	xs := types.ExprString(x)
	args := make([]string, len(ds))
	for k, d := range ds {
		args[k] = types.ExprString(d)
	}
	what := fmt.Sprintf("%s is set to %s when zero", xs, args[0])
	if len(ds) > 1 {
		what = fmt.Sprintf("%s is set from %d fallbacks in turn when zero", xs, len(ds))
	}
	use := fmt.Sprintf("%s = cmp.Or(%s, %s)", xs, xs, strings.Join(args, ", "))
	if a := declared(pass.TypesInfo, list, i, x, ds); a != nil {
		src := types.ExprString(a)
		if utf8.RuneCountInString(src) > maxFold {
			src = "…"
		}
		use = fmt.Sprintf("%s := cmp.Or(%s, %s)", xs, src, strings.Join(args, ", "))
	}
	pass.Reportf(list[i].Pos(), "%s; use %s (Go 1.22)", what, use)
}

// declared returns a when the statement before list[i] is x := a, declaring
// x (info.Defs has x only for a declaration, never for x = a), so cmp.Or(a,
// ds...) can replace both. a must have a type of its own (exprident.OwnType):
// an untyped initializer would take another type in cmp.Or, which infers its
// type from its arguments (cmp.Or(0, 2.0) is a float64). And a must run no
// call or receive (exprident.CallFree) unless every fallback is a constant:
// the spec leaves a variable read unordered against a call, so cmp.Or(f(), d)
// may read d before f writes it.
func declared(info *types.Info, list []ast.Stmt, i int, x ast.Expr, ds []ast.Expr) ast.Expr {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok || i == 0 {
		return nil
	}
	as, ok := list[i-1].(*ast.AssignStmt)
	if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil
	}
	def, ok := as.Lhs[0].(*ast.Ident)
	a := as.Rhs[0]
	if !ok || info.Defs[def] != info.Uses[id] || !exprident.OwnType(info, a) {
		return nil
	}
	if !exprident.CallFree(info, a) && slices.ContainsFunc(ds, func(d ast.Expr) bool { return info.Types[d].Value == nil }) {
		return nil
	}
	return a
}
