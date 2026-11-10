package stmtident

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
)

// IndexLoop is a loop that visits every index of Slice from 0 upward.
type IndexLoop struct {
	Index *ast.Ident // the index variable the loop declares
	Value *ast.Ident // the element variable of for i, v := range s; nil when absent or blank
	Slice ast.Expr   // s, without parentheses
	Body  *ast.BlockStmt
	Array bool // Slice is an array or a pointer to an array, not a slice
}

// VisitIndexLoop recognizes, for an effect-free expression s (exprident.Pure)
// whose underlying type is a slice, an array or a pointer to an array:
//
//	for i := range s        (and for i, v := range s)
//	for i := range len(s)
//	for i := 0; i < len(s); i++
//
// The loop must declare its variables with :=, and len must be the builtin.
// VisitIndexLoop does not look at the body.
func VisitIndexLoop(info *types.Info, stmt ast.Stmt) (IndexLoop, bool) {
	switch loop := stmt.(type) {
	case *ast.RangeStmt:
		return visitRange(info, loop)
	case *ast.ForStmt:
		return visitFor(info, loop)
	}
	return IndexLoop{}, false
}

func visitRange(info *types.Info, loop *ast.RangeStmt) (IndexLoop, bool) {
	key, ok := loop.Key.(*ast.Ident)
	if !ok || key.Name == "_" || loop.Tok != token.DEFINE {
		return IndexLoop{}, false
	}
	var val *ast.Ident
	if v, _ := loop.Value.(*ast.Ident); v != nil && v.Name != "_" {
		val = v
	}
	x := ast.Unparen(loop.X)
	if s, array, ok := lenArg(info, x); ok {
		return IndexLoop{Index: key, Slice: s, Body: loop.Body, Array: array}, true
	}
	if array, ok := indexable(info, x); ok {
		return IndexLoop{Index: key, Value: val, Slice: x, Body: loop.Body, Array: array}, true
	}
	return IndexLoop{}, false
}

func visitFor(info *types.Info, loop *ast.ForStmt) (IndexLoop, bool) {
	init, ok := loop.Init.(*ast.AssignStmt)
	if !ok || len(init.Lhs) != 1 {
		return IndexLoop{}, false
	}
	// info.Defs has i only when the loop declares it with :=, so the IsVar
	// checks below also reject for i = 0; ...
	i, _ := init.Lhs[0].(*ast.Ident)
	obj := info.Defs[i]
	if !exprident.IsInt(info, init.Rhs[0], 0) {
		return IndexLoop{}, false
	}
	cond, ok := loop.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || !IsVar(info, cond.X, obj) {
		return IndexLoop{}, false
	}
	s, array, ok := lenArg(info, ast.Unparen(cond.Y))
	post, isInc := loop.Post.(*ast.IncDecStmt)
	// The condition is inside the scope of i, so a bound such as len(ss[i]) names
	// the loop's own i and changes slice on every pass.
	if !ok || Mentions(info, s, obj) || !isInc || post.Tok != token.INC || !IsVar(info, post.X, obj) {
		return IndexLoop{}, false
	}
	return IndexLoop{Index: i, Slice: s, Body: loop.Body, Array: array}, true
}

// IsVar reports whether e, through parentheses, is an identifier denoting obj.
func IsVar(info *types.Info, e ast.Expr, obj types.Object) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && obj != nil && info.Uses[id] == obj
}

// Mentions reports whether any identifier in n, an expression or a statement,
// denotes obj.
func Mentions(info *types.Info, n ast.Node, obj types.Object) bool {
	found := false
	ast.Inspect(n, func(m ast.Node) bool {
		if id, ok := m.(*ast.Ident); ok && IsVar(info, id, obj) {
			found = true
		}
		return !found
	})
	return found
}

// lenArg returns s when e is the builtin len(s) of an indexable s.
func lenArg(info *types.Info, e ast.Expr) (s ast.Expr, array, ok bool) {
	call, isCall := e.(*ast.CallExpr)
	if !isCall || !objident.Builtin(info, call, "len") {
		return nil, false, false
	}
	s = ast.Unparen(call.Args[0])
	array, ok = indexable(info, s)
	return s, array, ok
}

// indexable reports whether e is effect-free and its underlying type is a
// slice, an array or a pointer to an array; array tells the last two from
// a slice.
func indexable(info *types.Info, e ast.Expr) (array, ok bool) {
	switch t := info.TypeOf(e).Underlying().(type) {
	case *types.Slice:
		ok = true
	case *types.Array:
		array, ok = true, true
	case *types.Pointer:
		_, array = t.Elem().Underlying().(*types.Array)
		ok = array
	}
	return array, ok && exprident.Pure(info, e)
}

// Lists calls fn once for every statement list under root: the body of a
// block, a case clause or a select clause, nested lists included. The list of
// a switch or select body holds its clauses.
func Lists(root ast.Node, fn func(list []ast.Stmt)) {
	ast.Inspect(root, func(n ast.Node) bool {
		if list, ok := Body(n); ok {
			fn(list)
		}
		return true
	})
}

// Body returns the statement list n holds, as Lists visits it: the body of a
// block, a case clause or a select clause.
func Body(n ast.Node) ([]ast.Stmt, bool) {
	switch n := n.(type) {
	case *ast.BlockStmt:
		return n.List, true
	case *ast.CaseClause:
		return n.Body, true
	case *ast.CommClause:
		return n.Body, true
	}
	return nil, false
}

// HasGoto reports whether n contains a goto statement, nested function
// literals included. Only a goto can jump backwards to re-run a statement
// outside a loop; a labeled break or continue stays within its loop.
func HasGoto(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(m ast.Node) bool {
		if b, ok := m.(*ast.BranchStmt); ok && b.Tok == token.GOTO {
			found = true
		}
		return !found
	})
	return found
}
