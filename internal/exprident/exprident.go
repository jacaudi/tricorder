package exprident

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/jacaudi/tricorder/internal/objident"
)

// Same reports whether a and b are the same effect-free expression: the same
// syntax, with every identifier resolving to the same object. Parentheses are
// ignored. It accepts identifiers denoting a variable, a function or nil;
// constants, compared by value and identical type; field selections and
// qualified package members; indexing of a non-function value and
// dereference; the unary operators - + ! ^ and every binary operator; and
// conversions and the builtins len and cap with one argument. Every other
// call, a method value (which binds its receiver), a function literal, &, <-,
// slicing and composite literals are not the same as anything.
func Same(info *types.Info, a, b ast.Expr) bool {
	a, b = ast.Unparen(a), ast.Unparen(b)
	if va, ok := constValue(info, a); ok {
		vb, ok := constValue(info, b)
		return ok && types.Identical(info.TypeOf(a), info.TypeOf(b)) && constant.Compare(va, token.EQL, vb)
	}
	switch a := a.(type) {
	case *ast.Ident:
		b, ok := b.(*ast.Ident)
		return ok && sameObject(info, a, b)
	case *ast.SelectorExpr:
		b, ok := b.(*ast.SelectorExpr)
		return ok && sameSelector(info, a, b)
	case *ast.CallExpr:
		b, ok := b.(*ast.CallExpr)
		return ok && sameCall(info, a, b)
	}
	return sameOperation(info, a, b)
}

// sameOperation compares two indexings, dereferences or operator expressions.
func sameOperation(info *types.Info, a, b ast.Expr) bool {
	switch a := a.(type) {
	case *ast.IndexExpr:
		b, ok := b.(*ast.IndexExpr)
		return ok && Same(info, a.X, b.X) && Same(info, a.Index, b.Index)
	case *ast.StarExpr:
		b, ok := b.(*ast.StarExpr)
		return ok && Same(info, a.X, b.X)
	case *ast.UnaryExpr:
		b, ok := b.(*ast.UnaryExpr)
		return ok && a.Op == b.Op && pureUnary(a.Op) && Same(info, a.X, b.X)
	case *ast.BinaryExpr:
		b, ok := b.(*ast.BinaryExpr)
		return ok && a.Op == b.Op && Same(info, a.X, b.X) && Same(info, a.Y, b.Y)
	}
	return false
}

// Pure reports whether e is an effect-free expression Same understands, so
// evaluating it twice gives the same value unless something writes to its
// operands in between: an assignment, a write through another pointer to the
// same variable (*q = 1 changes *p), a map store (m[k] = v), or another
// goroutine changing len or cap of a channel.
func Pure(info *types.Info, e ast.Expr) bool { return Same(info, e, e) }

// IsInt reports whether e, through parentheses, is written as the integer
// literal n, with a unary minus when n is negative. A named constant or a
// constant expression is not n: its value can be re-pointed later, and the
// rewrite would bake in the current one (D144).
func IsInt(info *types.Info, e ast.Expr, n int64) bool {
	e = ast.Unparen(e)
	want := constant.MakeInt64(n)
	if n < 0 {
		neg, ok := e.(*ast.UnaryExpr)
		if !ok || neg.Op != token.SUB {
			return false
		}
		e, want = ast.Unparen(neg.X), constant.UnaryOp(token.SUB, want, 0)
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return false
	}
	v, ok := constValue(info, lit)
	return ok && constant.Compare(v, token.EQL, want)
}

func constValue(info *types.Info, e ast.Expr) (constant.Value, bool) {
	v := info.Types[e].Value
	return v, v != nil
}

func pureUnary(op token.Token) bool {
	return op == token.SUB || op == token.ADD || op == token.NOT || op == token.XOR
}

// sameObject reports whether a and b denote the same variable, function or nil.
func sameObject(info *types.Info, a, b *ast.Ident) bool {
	obj := info.Uses[a]
	if obj != info.Uses[b] {
		return false
	}
	switch obj.(type) {
	case *types.Var, *types.Func, *types.Nil:
		return true
	}
	return false
}

// sameSelector compares two field selections field by field, or two
// qualified package members by object.
func sameSelector(info *types.Info, a, b *ast.SelectorExpr) bool {
	sa, sb := info.Selections[a], info.Selections[b]
	if sa == nil && sb == nil { // two qualified identifiers, pkg.Name
		return sameObject(info, a.Sel, b.Sel)
	}
	if sa == nil || sb == nil || sa.Kind() != types.FieldVal || sa.Obj() != sb.Obj() {
		return false
	}
	return Same(info, a.X, b.X)
}

// sameCall compares two conversions, or two calls of the builtin len or cap.
// Each takes exactly one argument, or the package would not type-check. A
// generic instantiation f[T] is an index whose operand is a type, never the
// same as anything, so indexing never matches a function value either.
func sameCall(info *types.Info, a, b *ast.CallExpr) bool {
	if ta, tb := info.Types[a.Fun], info.Types[b.Fun]; ta.IsType() {
		return tb.IsType() && types.Identical(ta.Type, tb.Type) && Same(info, a.Args[0], b.Args[0])
	}
	for _, name := range []string{"len", "cap"} {
		if objident.Builtin(info, a, name) && objident.Builtin(info, b, name) {
			return Same(info, a.Args[0], b.Args[0])
		}
	}
	return false
}
