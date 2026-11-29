package varident

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/jacaudi/tricorder/internal/exprident"
)

// SoleValue returns the expression assigned to the local variable v by the
// only assignment to v in body, nested function literals included.
//
// It returns nil when body does not declare v: the value of a parameter, a
// named result, a variable of an enclosing function or a package-level
// variable comes from outside body, so one assignment inside it does not
// make the value known (design D100). It also returns nil when body assigns
// v more than once or never, when the one assignment has no expression of
// its own for v (a multi-value call, a range clause, an increment or an
// op-assignment such as +=), and when body takes v's address, because a
// write through the pointer is an assignment this walk cannot see.
func SoleValue(info *types.Info, body *ast.BlockStmt, v *types.Var) ast.Expr {
	c := &counter{info: info, v: v}
	ast.Inspect(body, c.visit)
	if !c.declared || c.addressed || c.assignments != 1 {
		return nil
	}
	return c.value
}

// AssignedOnce reports whether root declares the variable v and assigns it
// exactly once, by any form of assignment (a multi-value call included), and
// does not take its address. A var x T declaration without a value is not an
// assignment, and a parameter or named result is not declared. Pass the
// whole function body or file, so every assignment to v is under root.
func AssignedOnce(info *types.Info, root ast.Node, v *types.Var) bool {
	c := &counter{info: info, v: v}
	ast.Inspect(root, c.visit)
	return c.declared && !c.addressed && c.assignments == 1
}

// counter records whether the walked code declares v or takes its address,
// counts the assignments to v and keeps the last assigned value.
type counter struct {
	info        *types.Info
	v           *types.Var
	value       ast.Expr
	assignments int
	declared    bool
	addressed   bool
}

func (c *counter) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		plain := n.Tok == token.ASSIGN || n.Tok == token.DEFINE
		for i, lhs := range n.Lhs {
			if plain {
				c.assign(lhs, paired(n.Rhs, len(n.Lhs), i))
			} else {
				c.assign(lhs, nil)
			}
		}
	case *ast.ValueSpec:
		for i, name := range n.Names {
			if len(n.Values) > 0 {
				c.assign(name, paired(n.Values, len(n.Names), i))
			} else if c.info.Defs[name] == c.v {
				c.declared = true // var x T declares x without assigning it
			}
		}
	case *ast.RangeStmt:
		c.assign(n.Key, nil)
		c.assign(n.Value, nil)
	case *ast.IncDecStmt:
		c.assign(n.X, nil)
	case *ast.UnaryExpr:
		if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && n.Op == token.AND && c.info.Uses[id] == c.v {
			c.addressed = true
		}
	}
	return true
}

// assign records an assignment of value to lhs when lhs names v, and notes
// when that assignment is also v's declaration. lhs may be nil: a range
// clause can omit its key or value.
func (c *counter) assign(lhs, value ast.Expr) {
	id, ok := ast.Unparen(lhs).(*ast.Ident)
	if !ok {
		return
	}
	declares := c.info.Defs[id] == c.v
	if !declares && c.info.Uses[id] != c.v {
		return
	}
	c.declared = c.declared || declares
	c.assignments++
	c.value = value
}

// paired returns the value assigned to the i-th of n variables, or nil when
// the statement does not give each variable its own value (x, y := f()).
func paired(values []ast.Expr, n, i int) ast.Expr {
	if len(values) != n {
		return nil
	}
	return values[i]
}

// Escapes returns the variables under root that code other than their own
// function body can reach: those a function literal captures, and those whose
// address, or the address of a part of which, is taken, explicitly or
// implicitly (exprident.AddressOf). Pass the whole file, so a literal that
// captures a variable and the variable's declaration are both under root.
func Escapes(info *types.Info, root ast.Node) map[types.Object]bool {
	escaped := map[types.Object]bool{}
	mark := func(e ast.Expr) bool {
		if id, ok := e.(*ast.Ident); ok {
			escaped[info.Uses[id]] = true
		}
		return false
	}
	ast.Inspect(root, func(n ast.Node) bool {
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
