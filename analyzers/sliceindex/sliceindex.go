package sliceindex

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// Analyzer reports a search loop that returns the index of the first match, or -1.
var Analyzer = &analysis.Analyzer{
	Name: "sliceindex",
	Doc:  "reports a loop that returns the index of the first matching slice element, or -1; use slices.Index or slices.IndexFunc (Go 1.21)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-sliceindex",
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

// check reports stmt when it is a search loop and next is return -1.
func check(pass *analysis.Pass, stmt, next ast.Stmt) {
	info := pass.TypesInfo
	loop, ok := stmtident.VisitIndexLoop(info, stmt)
	if !ok || !returnsMinusOne(info, next) {
		return
	}
	cond, ok := foundCondition(info, loop)
	if !ok {
		return
	}
	if refs, ok := scan(info, loop, cond); !ok || refs == 0 {
		return
	}
	s := types.ExprString(loop.Slice)
	if x, ok := needle(info, loop, cond); ok {
		pass.Reportf(stmt.Pos(), "loop returns the index of the first element of %s equal to %s, or -1; use slices.Index(%s, %s) (Go 1.21)", s, types.ExprString(x), s, types.ExprString(x))
		return
	}
	pass.Reportf(stmt.Pos(), "loop returns the index of the first element of %s that matches, or -1; use slices.IndexFunc(%s, <predicate>) (Go 1.21)", s, s)
}

// returnsMinusOne reports whether stmt returns the literal -1 alone, so the
// enclosing function has exactly one result.
func returnsMinusOne(info *types.Info, stmt ast.Stmt) bool {
	ret, ok := stmt.(*ast.ReturnStmt)
	return ok && len(ret.Results) == 1 && exprident.IsInt(info, ret.Results[0], -1)
}

// foundCondition returns C when the loop body is exactly if C { return i }.
func foundCondition(info *types.Info, loop stmtident.IndexLoop) (ast.Expr, bool) {
	if len(loop.Body.List) != 1 {
		return nil, false
	}
	stmt, ok := loop.Body.List[0].(*ast.IfStmt)
	if !ok || stmt.Init != nil || stmt.Else != nil || len(stmt.Body.List) != 1 {
		return nil, false
	}
	ret, ok := stmt.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || !stmtident.IsVar(info, ret.Results[0], info.Defs[loop.Index]) {
		return nil, false
	}
	return stmt.Cond, true
}

// scan counts the references in e to the current element: the value variable
// or s[i]. ok is false when e uses the index any other way, contains a
// function literal, & or <-, or takes the element's address implicitly, by a
// pointer-method call or by slicing an array in it, or reads s[i] after a call.
func scan(info *types.Info, loop stmtident.IndexLoop, e ast.Expr) (refs int, ok bool) {
	ok = !readsAfterCall(info, loop, e)
	index := info.Defs[loop.Index]
	var value types.Object
	if loop.Value != nil {
		value = info.Defs[loop.Value]
	}
	ast.Inspect(e, func(n ast.Node) bool {
		if rejects(info, loop, n) {
			ok = false
		}
		switch n := n.(type) {
		case *ast.IndexExpr:
			if isIndexed(info, loop, n) {
				refs++
				return false
			}
		case *ast.Ident:
			switch obj := info.Uses[n]; {
			case obj == index:
				ok = false
			case value != nil && obj == value:
				refs++
			}
		}
		return ok
	})
	return refs, ok
}

// readsAfterCall reports whether e reads s[i] after a call that is neither a
// builtin nor a conversion. Such a call may write the backing array through
// another path: the loop re-reads s[i], the IndexFunc predicate holds a copy
// taken before the call. Source order stands for evaluation order, except that
// a call happens after its own operands, so a read among its arguments is
// fine.
func readsAfterCall(info *types.Info, loop stmtident.IndexLoop, e ast.Expr) bool {
	var stack []ast.Node
	called, reads := false, false
	ast.Inspect(e, func(n ast.Node) bool {
		if n == nil { // every node still on the stack has had its children visited
			if call, ok := stack[len(stack)-1].(*ast.CallExpr); ok {
				tv := info.Types[call.Fun]
				called = called || (!tv.IsBuiltin() && !tv.IsType())
			}
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		if index, ok := n.(*ast.IndexExpr); ok && called && isIndexed(info, loop, index) {
			reads = true
		}
		return true
	})
	return reads
}

// rejects reports whether n bars the rewrite: a function literal, & or <-,
// or an implicit address of the element (a pointer-method value or call, or
// slicing an array in it), which the loop takes of the slice element and the
// IndexFunc predicate of a copy. scan only ever clears ok, so a later node
// cannot undo it.
func rejects(info *types.Info, loop stmtident.IndexLoop, n ast.Node) bool {
	switch n := n.(type) {
	case *ast.FuncLit:
		return true
	case *ast.UnaryExpr:
		return n.Op == token.AND || n.Op == token.ARROW
	}
	x := exprident.AddressOf(info, n)
	return x != nil && exprident.PartOf(info, x, func(e ast.Expr) bool {
		index, ok := e.(*ast.IndexExpr)
		return ok && isIndexed(info, loop, index)
	})
}

// needle returns x when cond is elem == x or x == elem and slices.Index can
// take x: x does not involve the element, has the element type, and cannot
// panic when evaluated before the search (a constant, or a reference that
// dereferences no pointer, design §5.2).
func needle(info *types.Info, loop stmtident.IndexLoop, cond ast.Expr) (ast.Expr, bool) {
	eq, ok := cond.(*ast.BinaryExpr)
	if !ok || eq.Op != token.EQL {
		return nil, false
	}
	for _, pair := range [][2]ast.Expr{{eq.X, eq.Y}, {eq.Y, eq.X}} {
		elem, x := pair[0], ast.Unparen(pair[1])
		if !isElem(info, loop, elem) {
			continue
		}
		if refs, _ := scan(info, loop, x); refs != 0 { // the scan of cond already passed
			continue
		}
		safe := info.Types[x].Value != nil || exprident.Direct(info, x)
		if safe && types.Identical(info.TypeOf(elem), info.TypeOf(x)) {
			return x, true
		}
	}
	return nil, false
}

// isElem reports whether e is exactly the current element.
func isElem(info *types.Info, loop stmtident.IndexLoop, e ast.Expr) bool {
	e = ast.Unparen(e)
	if stmtident.IsVar(info, e, info.Defs[loop.Value]) { // false when there is no value variable
		return true
	}
	index, ok := e.(*ast.IndexExpr)
	return ok && isIndexed(info, loop, index)
}

// isIndexed reports whether e is s[i].
func isIndexed(info *types.Info, loop stmtident.IndexLoop, e *ast.IndexExpr) bool {
	return exprident.Same(info, e.X, loop.Slice) && stmtident.IsVar(info, e.Index, info.Defs[loop.Index])
}
