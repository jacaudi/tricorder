package testident

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/jacaudi/tricorder/internal/varident"
)

// Table is a table-driven test's row set: the composite literals a range
// statement iterates over, the row struct type, and the loop's variables.
type Table struct {
	Rows  []*ast.CompositeLit // one per row, in source order
	Keys  []ast.Expr          // a map table's keys, parallel to Rows; nil otherwise
	IsMap bool                // the table is a map literal
	Row   *types.Struct       // the row type's underlying struct
	Key   *types.Var          // nil for `for _, tt := range`
	Value *types.Var          // the row variable (`tt`); nil for `for i := range`
}

// TableOf reports the table rng ranges over: a slice, array or map
// literal of struct rows, either written in the range expression or held
// in a local variable whose only value is that literal (varident.SoleValue
// over body).
//
// A row is a composite literal or the address of one. A row that is
// anything else (a call, a variable) makes TableOf return false, so no rule
// guesses.
func TableOf(info *types.Info, body *ast.BlockStmt, rng *ast.RangeStmt) (Table, bool) {
	lit := tableLit(info, body, rng.X)
	if lit == nil {
		return Table{}, false
	}
	var elem types.Type
	var t Table
	switch u := info.TypeOf(lit).Underlying().(type) {
	case *types.Slice:
		elem = u.Elem()
	case *types.Array:
		elem = u.Elem()
	case *types.Map:
		elem, t.IsMap = u.Elem(), true
	default:
		return Table{}, false
	}
	if ptr, ok := types.Unalias(elem).(*types.Pointer); ok {
		elem = ptr.Elem()
	}
	row, ok := elem.Underlying().(*types.Struct)
	if !ok {
		return Table{}, false
	}
	t.Row = row
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if t.IsMap {
				t.Keys = append(t.Keys, kv.Key)
			}
			elt = kv.Value
		}
		elt = ast.Unparen(elt)
		if addr, ok := elt.(*ast.UnaryExpr); ok && addr.Op == token.AND {
			elt = ast.Unparen(addr.X)
		}
		rowLit, ok := elt.(*ast.CompositeLit)
		if !ok {
			return Table{}, false
		}
		t.Rows = append(t.Rows, rowLit)
	}
	t.Key = rangeVar(info, rng.Key)
	t.Value = rangeVar(info, rng.Value)
	return t, true
}

// OuterBody returns the body of the outermost function, declared or literal,
// in stack, the ancestors of a node: the scope that declares every local a
// table may be held in, so it is what TableOf reads its body argument from.
// It returns nil when stack holds no function.
func OuterBody(stack []ast.Node) *ast.BlockStmt {
	for _, n := range stack {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			return fn.Body
		case *ast.FuncLit:
			return fn.Body
		}
	}
	return nil
}

// tableLit returns the composite literal x is, or the one a local variable
// x names holds as its only value, or nil.
func tableLit(info *types.Info, body *ast.BlockStmt, x ast.Expr) *ast.CompositeLit {
	x = ast.Unparen(x)
	if id, ok := x.(*ast.Ident); ok {
		v, ok := info.Uses[id].(*types.Var)
		if !ok {
			return nil
		}
		x = ast.Unparen(varident.SoleValue(info, body, v))
	}
	lit, _ := x.(*ast.CompositeLit)
	return lit
}

// rangeVar returns the variable a range clause's key or value expression
// names, or nil when it is absent or blank.
func rangeVar(info *types.Info, e ast.Expr) *types.Var {
	id, ok := e.(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	v, _ := info.ObjectOf(id).(*types.Var)
	return v
}

// Field returns the expression row gives field name, keyed or positional,
// or nil when the row leaves it zero.
func (t Table) Field(row *ast.CompositeLit, name string) ast.Expr {
	for i, elt := range row.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == name {
				return kv.Value
			}
		} else if i < t.Row.NumFields() && t.Row.Field(i).Name() == name {
			return elt
		}
	}
	return nil
}
