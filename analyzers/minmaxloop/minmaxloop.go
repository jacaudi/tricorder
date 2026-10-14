package minmaxloop

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// Analyzer reports a scan of a slice, seeded with its first element, that
// keeps the largest or smallest element.
var Analyzer = &analysis.Analyzer{
	Name: "minmaxloop",
	Doc:  "reports a loop that scans a slice for its largest or smallest element; use slices.Max or slices.Min (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-minmaxloop",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		stmtident.Lists(f, func(list []ast.Stmt) {
			for j := range len(list) - 1 {
				check(pass, list[j], list[j+1])
			}
		})
	}
	return nil, nil
}

// check reports seed when it is m := s[0] (or m = s[0]) and next scans s,
// keeping the largest or smallest element in m.
func check(pass *analysis.Pass, seed, next ast.Stmt) {
	info := pass.TypesInfo
	m, s, ok := seedOf(info, seed)
	loop, isRange := next.(*ast.RangeStmt)
	if !ok || !isRange || mentions(info, s, info.ObjectOf(m)) || !scans(info, loop, s) {
		return // m = rows[m][0] changes the slice the loop then ranges over
	}
	v, _ := loop.Value.(*ast.Ident)
	larger, ok := keeps(info, loop.Body, info.ObjectOf(m), info.Defs[v])
	if !ok {
		return
	}
	word, fn := "minimum", "Min"
	if larger {
		word, fn = "maximum", "Max"
	}
	text := types.ExprString(s)
	pass.Reportf(seed.Pos(), "loop scans %s for its %s; use slices.%s(%s), which panics on an empty slice as %s[0] does (Go 1.21)", text, word, fn, text, exprident.Indexable(s))
}

// mentions reports whether e refers to obj.
func mentions(info *types.Info, e ast.Expr, obj types.Object) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && stmtident.IsVar(info, id, obj) {
			found = true
		}
		return !found
	})
	return found
}

// seedOf matches m := s[0] and m = s[0] for an effect-free slice s whose
// element type is an integer or string type. The index is the literal 0: a
// named constant is not 0 for good, and the rewrite would bake in its current
// value (D144).
func seedOf(info *types.Info, stmt ast.Stmt) (m *ast.Ident, s ast.Expr, ok bool) {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok || (assign.Tok != token.DEFINE && assign.Tok != token.ASSIGN) || len(assign.Lhs) != 1 {
		return nil, nil, false
	}
	// A non-identifier m (a field, st.m) is nil here and has no object, so
	// keeps rejects it.
	m, _ = assign.Lhs[0].(*ast.Ident)
	first, isIndex := ast.Unparen(assign.Rhs[0]).(*ast.IndexExpr)
	if !isIndex {
		return nil, nil, false
	}
	s = ast.Unparen(first.X)
	slice, isSlice := info.TypeOf(s).Underlying().(*types.Slice)
	if !isSlice || !exprident.IsInt(info, first.Index, 0) || !orderedNonFloat(slice.Elem()) {
		return nil, nil, false
	}
	return m, s, true
}

// scans matches for _, v := range s and for _, v := range s[1:], where the
// ranged slice is exprident.Same as s. A loop with no value variable, or one
// that assigns v (=, not :=), leaves v out of info.Defs, so keeps rejects it.
// The key needs no check: keeps accepts only a body that never uses it, and a
// declared key that is never used does not compile.
func scans(info *types.Info, loop *ast.RangeStmt, s ast.Expr) bool {
	x := ast.Unparen(loop.X)
	tail, ok := x.(*ast.SliceExpr)
	if !ok {
		return exprident.Same(info, x, s)
	}
	return exprident.IsInt(info, tail.Low, 1) && tail.High == nil && exprident.Same(info, tail.X, s)
}

// keeps matches a body that keeps the largest or smallest element seen in m:
// if v > m { m = v } (with any of the four comparisons, the operands in
// either order) or m = max(m, v) / min(m, v) (in either argument order). It
// returns true for the largest.
func keeps(info *types.Info, body *ast.BlockStmt, m, v types.Object) (larger, ok bool) {
	if len(body.List) != 1 {
		return false, false
	}
	switch stmt := body.List[0].(type) {
	case *ast.IfStmt:
		return keepsIf(info, stmt, m, v)
	case *ast.AssignStmt:
		call, ok := setsM(info, stmt, m).(*ast.CallExpr)
		if !ok || !pair(info, call.Args, m, v) {
			return false, false
		}
		switch {
		case objident.Builtin(info, call, "max"):
			return true, true
		case objident.Builtin(info, call, "min"):
			return false, true
		}
	}
	return false, false
}

// keepsIf matches if v > m { m = v } and its three other comparisons, with
// the operands in either order.
func keepsIf(info *types.Info, stmt *ast.IfStmt, m, v types.Object) (larger, ok bool) {
	cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok || stmt.Init != nil || stmt.Else != nil || len(stmt.Body.List) != 1 {
		return false, false
	}
	assign, ok := stmt.Body.List[0].(*ast.AssignStmt)
	if !ok || !stmtident.IsVar(info, setsM(info, assign, m), v) || !pair(info, []ast.Expr{cond.X, cond.Y}, v, m) {
		return false, false
	}
	greater := cond.Op == token.GTR || cond.Op == token.GEQ
	if !greater && cond.Op != token.LSS && cond.Op != token.LEQ {
		return false, false
	}
	// v > m keeps the largest, and so does m < v.
	return greater == stmtident.IsVar(info, cond.X, v), true
}

// setsM returns e when stmt is m = e, and nil otherwise.
func setsM(info *types.Info, stmt *ast.AssignStmt, m types.Object) ast.Expr {
	if stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || !stmtident.IsVar(info, stmt.Lhs[0], m) {
		return nil
	}
	return stmt.Rhs[0]
}

// pair reports whether args is a and b, in either order.
func pair(info *types.Info, args []ast.Expr, a, b types.Object) bool {
	if len(args) != 2 {
		return false
	}
	return stmtident.IsVar(info, args[0], a) && stmtident.IsVar(info, args[1], b) ||
		stmtident.IsVar(info, args[0], b) && stmtident.IsVar(info, args[1], a)
}

// orderedNonFloat reports whether t is an integer or string type: cmp.Ordered
// without the floats, whose NaN makes the scan and slices.Max disagree (the
// scan never replaces a NaN seed, slices.Max returns NaN, D145).
func orderedNonFloat(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsInteger|types.IsString) != 0
}
