package reverseloop

import (
	"go/ast"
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

// Analyzer reports loops that reverse a slice by swapping its ends.
var Analyzer = &analysis.Analyzer{
	Name: "reverseloop",
	Doc: `reports a loop that reverses a slice one swap at a time; use slices.Reverse

Loop that reverses a slice one swap at a time → slices.Reverse (no auto-fix)

(Go 1.21)`,
	URL: rulesurl.TR("reverseloop"),
	Run: run,
}

// reversal is a loop that walks inward from both ends of slice: lo and hi
// recognize the index of the element taken from each end.
type reversal struct {
	slice  ast.Expr
	body   *ast.BlockStmt
	lo, hi func(ast.Expr) bool
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if stmt, ok := n.(ast.Stmt); ok {
				check(pass, stmt)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, stmt ast.Stmt) {
	info := pass.TypesInfo
	var (
		r  reversal
		ok bool
	)
	switch loop := stmt.(type) {
	case *ast.ForStmt:
		r, ok = pairLoop(info, loop)
		if !ok {
			r, ok = halfFor(info, loop)
		}
	case *ast.RangeStmt:
		r, ok = halfRange(info, loop)
	}
	if !ok || !swapsEnds(info, r) {
		return
	}
	s := types.ExprString(r.slice)
	pass.Reportf(stmt.Pos(), "loop reverses %s one swap at a time; use slices.Reverse(%s) (Go 1.21)", s, s)
}

// pairLoop matches for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1, with the
// condition also written j > i. info.Defs has i and j only when the loop
// declares them with :=, so the IsVar checks also reject for i, j = 0, ...
// Two right-hand values mean two left-hand names, and a two-name post
// statement can only be a plain assignment.
func pairLoop(info *types.Info, loop *ast.ForStmt) (reversal, bool) {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Rhs) != 2 || !exprident.IsInt(info, init.Rhs[0], 0) {
		return reversal{}, false
	}
	i, _ := init.Lhs[0].(*ast.Ident)
	j, _ := init.Lhs[1].(*ast.Ident)
	iObj, jObj := info.Defs[i], info.Defs[j]
	s, ok := lenMinusOne(info, init.Rhs[1])
	if !ok {
		return reversal{}, false
	}
	if !before(info, loop.Cond, iObj, jObj) || !closeIn(info, loop.Post, iObj, jObj) {
		return reversal{}, false
	}
	return reversal{s, loop.Body, func(e ast.Expr) bool { return stmtident.IsVar(info, e, iObj) }, func(e ast.Expr) bool { return stmtident.IsVar(info, e, jObj) }}, true
}

// before reports whether cond is i < j or j > i.
func before(info *types.Info, cond ast.Expr, i, j types.Object) bool {
	b, ok := cond.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if b.Op == token.LSS {
		return stmtident.IsVar(info, b.X, i) && stmtident.IsVar(info, b.Y, j)
	}
	return b.Op == token.GTR && stmtident.IsVar(info, b.X, j) && stmtident.IsVar(info, b.Y, i)
}

// closeIn reports whether post is i, j = i+1, j-1.
func closeIn(info *types.Info, post ast.Stmt, i, j types.Object) bool {
	a, ok := post.(*ast.AssignStmt)
	return ok && len(a.Rhs) == 2 &&
		stmtident.IsVar(info, a.Lhs[0], i) && stmtident.IsVar(info, a.Lhs[1], j) &&
		step(info, a.Rhs[0], i, token.ADD) && step(info, a.Rhs[1], j, token.SUB)
}

// halfFor matches for i := 0; i < len(s)/2; i++.
func halfFor(info *types.Info, loop *ast.ForStmt) (reversal, bool) {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Lhs) != 1 || !exprident.IsInt(info, init.Rhs[0], 0) {
		return reversal{}, false
	}
	i, _ := init.Lhs[0].(*ast.Ident)
	iObj := info.Defs[i]
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || !stmtident.IsVar(info, cond.X, iObj) {
		return reversal{}, false
	}
	post, ok := loop.Post.(*ast.IncDecStmt)
	if !ok || post.Tok != token.INC || !stmtident.IsVar(info, post.X, iObj) {
		return reversal{}, false
	}
	return half(info, iObj, cond.Y, loop.Body)
}

// halfRange matches for i := range len(s)/2. A range over an integer has no
// value variable. info.Defs has i only when the loop declares it with :=, and
// a nil object never matches the swap's indexes.
func halfRange(info *types.Info, loop *ast.RangeStmt) (reversal, bool) {
	i, _ := loop.Key.(*ast.Ident)
	return half(info, info.Defs[i], loop.X, loop.Body)
}

// half builds the reversal of a loop over i from 0 to bound, when bound is
// len(s)/2: the high end of each swap is len(s)-1-i or len(s)-i-1.
func half(info *types.Info, iObj types.Object, bound ast.Expr, body *ast.BlockStmt) (reversal, bool) {
	div, ok := ast.Unparen(bound).(*ast.BinaryExpr)
	if !ok || div.Op != token.QUO || !exprident.IsInt(info, div.Y, 2) {
		return reversal{}, false
	}
	s, ok := lenOf(info, div.X)
	if !ok || stmtident.Mentions(info, s, iObj) { // len(ss[i]) in a three-clause condition names the loop's own i
		return reversal{}, false
	}
	return reversal{s, body, func(e ast.Expr) bool { return stmtident.IsVar(info, e, iObj) }, func(e ast.Expr) bool { return mirrorOf(info, e, s, iObj) }}, true
}

// swapsEnds reports whether the loop body is exactly s[a], s[b] = s[b], s[a],
// with one of a and b the low index and the other the high one. Index
// expressions on the left rule out :=.
func swapsEnds(info *types.Info, r reversal) bool {
	if len(r.body.List) != 1 {
		return false
	}
	assign, ok := r.body.List[0].(*ast.AssignStmt)
	if !ok || len(assign.Lhs) != 2 {
		return false
	}
	var idx [4]ast.Expr // a, b, then the right side's first and second index
	for k, e := range append(assign.Lhs[:2:2], assign.Rhs...) {
		index, ok := ast.Unparen(e).(*ast.IndexExpr)
		if !ok || !exprident.Same(info, index.X, r.slice) {
			return false
		}
		idx[k] = index.Index
	}
	a, b := idx[0], idx[1]
	return exprident.Same(info, a, idx[3]) && exprident.Same(info, b, idx[2]) &&
		(r.lo(a) && r.hi(b) || r.hi(a) && r.lo(b))
}

// lenMinusOne returns s when e is len(s)-1.
func lenMinusOne(info *types.Info, e ast.Expr) (ast.Expr, bool) {
	sub, ok := ast.Unparen(e).(*ast.BinaryExpr)
	if !ok || sub.Op != token.SUB || !exprident.IsInt(info, sub.Y, 1) {
		return nil, false
	}
	return lenOf(info, sub.X)
}

// mirrorOf reports whether e is len(s)-1-i or len(s)-i-1.
func mirrorOf(info *types.Info, e, s ast.Expr, i types.Object) bool {
	outer, ok := ast.Unparen(e).(*ast.BinaryExpr)
	if !ok || outer.Op != token.SUB {
		return false
	}
	if stmtident.IsVar(info, outer.Y, i) { // (len(s)-1)-i
		inner, ok := lenMinusOne(info, outer.X)
		return ok && exprident.Same(info, inner, s)
	}
	inner, ok := ast.Unparen(outer.X).(*ast.BinaryExpr) // (len(s)-i)-1
	if !ok || inner.Op != token.SUB || !stmtident.IsVar(info, inner.Y, i) || !exprident.IsInt(info, outer.Y, 1) {
		return false
	}
	arg, ok := lenOf(info, inner.X)
	return ok && exprident.Same(info, arg, s)
}

// lenOf returns s, without parentheses, when e is the builtin len(s) of a
// slice s.
func lenOf(info *types.Info, e ast.Expr) (ast.Expr, bool) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || !objident.Builtin(info, call, "len") {
		return nil, false
	}
	s := ast.Unparen(call.Args[0])
	_, isSlice := info.TypeOf(s).Underlying().(*types.Slice)
	return s, isSlice
}

// step matches v+1 (op ADD) or v-1 (op SUB).
func step(info *types.Info, e ast.Expr, v types.Object, op token.Token) bool {
	b, ok := ast.Unparen(e).(*ast.BinaryExpr)
	return ok && b.Op == op && stmtident.IsVar(info, b.X, v) && exprident.IsInt(info, b.Y, 1)
}
