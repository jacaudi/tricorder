package exprident

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"unicode/utf8"

	"github.com/jacaudi/tricorder/internal/objident"
)

// maxPrint is the longest source text, in characters, Print returns; a longer
// expression prints as an ellipsis.
const maxPrint = 40

// Print returns e's source text for a message, or "…" when that text is
// longer than 40 characters.
func Print(e ast.Expr) string {
	src := types.ExprString(e)
	if utf8.RuneCountInString(src) > maxPrint {
		return "…"
	}
	return src
}

// Callee returns fun, a call's callee, as a message names it: Print's text,
// or, when that is too long, the selected name after "…." (….Println), an
// identifier's own name, or the callee with its index expression stripped.
func Callee(fun ast.Expr) string {
	if s := Print(fun); s != "…" {
		return s
	}
	switch f := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return Callee(f.X)
	case *ast.IndexListExpr:
		return Callee(f.X)
	case *ast.SelectorExpr:
		return "…." + f.Sel.Name
	case *ast.Ident:
		return f.Name
	}
	return "…"
}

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

// AddressOf returns the operand whose address n takes, explicitly or
// implicitly, or nil when n takes none: x in &x; x in x.m, a method value or
// call whose pointer receiver takes &x from a non-pointer x (x.m() is
// (&x).m()); and x in x[i:j] unless x is a slice, a pointer or a string, so an
// array or a type parameter (which may be an array) counts. A method reached
// through a pointer, or called on a pointer, takes no address of x.
func AddressOf(info *types.Info, n ast.Node) ast.Expr {
	switch n := n.(type) {
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return n.X
		}
	case *ast.SelectorExpr:
		if addressedReceiver(info, n) {
			return n.X
		}
	case *ast.SliceExpr:
		switch info.TypeOf(n.X).Underlying().(type) {
		case *types.Slice, *types.Pointer, *types.Basic:
		default:
			return n.X
		}
	}
	return nil
}

// addressedReceiver reports whether sel selects a pointer-receiver method on
// an operand that is not itself a pointer, so selecting it takes the operand's
// address. The receiver type may be an alias of a pointer (type PT = *T).
func addressedReceiver(info *types.Info, sel *ast.SelectorExpr) bool {
	method := info.Selections[sel]
	// Indirect is also true for a pointer x itself (go.dev/issue/8353), so a
	// pointer operand needs no separate check.
	if method == nil || method.Kind() != types.MethodVal || method.Indirect() {
		return false
	}
	fn, _ := method.Obj().(*types.Func)
	_, ptrRecv := types.Unalias(fn.Signature().Recv().Type()).(*types.Pointer)
	return ptrRecv
}

// PartOf reports whether e, through parentheses, is a root, as root reports
// it, or a field or array element of a part reached without a pointer
// dereference: writing to e, or taking its address, changes the root. An
// element of a type parameter counts, since the type parameter may be an
// array.
func PartOf(info *types.Info, e ast.Expr, root func(ast.Expr) bool) bool {
	e = ast.Unparen(e)
	if root(e) {
		return true
	}
	switch e := e.(type) {
	case *ast.SelectorExpr:
		sel := info.Selections[e]
		return sel != nil && !sel.Indirect() && PartOf(info, e.X, root)
	case *ast.IndexExpr:
		t := info.TypeOf(e.X)
		_, isArray := t.Underlying().(*types.Array)
		_, isParam := types.Unalias(t).(*types.TypeParam)
		return (isArray || isParam) && PartOf(info, e.X, root)
	}
	return false
}

// Indexable returns e's source text for a message that appends an index or
// slice suffix to it, parenthesized when e is a unary or binary operation, so
// the suffix keeps its meaning: (*p)[0], not *p[0].
func Indexable(e ast.Expr) string {
	switch e.(type) {
	case *ast.StarExpr, *ast.UnaryExpr, *ast.BinaryExpr:
		return "(" + types.ExprString(e) + ")"
	}
	return types.ExprString(e)
}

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

// IsRef reports whether e, through parentheses, is an identifier or a chain
// of selectors rooted in one (a, a.b.c, pkg.V): no call, index, slice,
// dereference or conversion.
func IsRef(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return IsRef(e.X)
	}
	return false
}

// Direct reports whether e is IsRef and no selector in its chain dereferences
// a pointer, explicitly or implicitly through an embedded pointer field. The
// root identifier may itself be a pointer; only a dereference through it
// counts. Evaluating a Direct e that selects only fields never panics; a
// method value on a nil interface (r.Read) still does.
func Direct(info *types.Info, e ast.Expr) bool {
	if !IsRef(e) {
		return false
	}
	for {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok {
			return true // the root identifier
		}
		if s := info.Selections[sel]; s != nil && s.Indirect() { // nil for a qualified identifier, pkg.V
			return false
		}
		e = sel.X
	}
}

// CallFree reports whether n runs no call, receive or function literal, other
// than conversions and the builtins len and cap: it only reads variables.
func CallFree(info *types.Info, n ast.Node) bool {
	ok := true
	ast.Inspect(n, func(m ast.Node) bool {
		switch m := m.(type) {
		case *ast.FuncLit:
			ok = false
		case *ast.UnaryExpr:
			if m.Op == token.ARROW {
				ok = false
			}
		case *ast.CallExpr:
			if !info.Types[m.Fun].IsType() && !objident.Builtin(info, m, "len") && !objident.Builtin(info, m, "cap") {
				ok = false
			}
		}
		return ok
	})
	return ok
}

// PanicFree reports whether evaluating n can neither run a call (CallFree)
// nor panic, so a rewrite may evaluate it earlier, or when the original would
// not have, and keep the program's behaviour. Constants and types are not
// evaluated. What it rejects: a dereference; a field or method value reached
// through a pointer, or a method value of an interface; an index of a slice,
// array, pointer to array, string or type parameter (a map read is fine); a
// slice expression; a type assertion; an integer / or % whose divisor is not
// a non-zero constant; a shift by a signed count that is not constant; ==
// or != between two values that may hold interfaces (a struct or array with an
// interface inside included) unless one side is nil; and a conversion to an
// array or a pointer to an array from a different type. It does not catch a
// map index or a map literal whose key type is an interface: a key with a
// non-comparable dynamic type panics.
func PanicFree(info *types.Info, n ast.Node) bool {
	if !CallFree(info, n) {
		return false
	}
	ok := true
	ast.Inspect(n, func(m ast.Node) bool {
		if e, isExpr := m.(ast.Expr); isExpr && (info.Types[e].Value != nil || info.Types[e].IsType()) {
			return false // a constant or a type is not evaluated
		}
		switch m := m.(type) {
		case *ast.StarExpr, *ast.SliceExpr, *ast.TypeAssertExpr:
			ok = false
		case *ast.IndexExpr:
			ok = isMapOrFunc(info.TypeOf(m.X))
		case *ast.SelectorExpr:
			ok = safeSelector(info, m)
		case *ast.BinaryExpr:
			ok = safeBinary(info, m)
		case *ast.CallExpr: // a conversion, since CallFree holds
			ok = safeConversion(info, m)
		}
		return ok
	})
	return ok
}

// isMapOrFunc reports whether indexing a value of type t cannot panic: a map
// read, or the instantiation of a generic function.
func isMapOrFunc(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Map, *types.Signature:
		return true
	}
	return false
}

// safeSelector reports whether selecting sel cannot dereference a nil pointer
// or a nil interface.
func safeSelector(info *types.Info, sel *ast.SelectorExpr) bool {
	s := info.Selections[sel]
	if s == nil { // a qualified identifier, pkg.Name
		return true
	}
	return !s.Indirect() && (s.Kind() != types.MethodVal || !types.IsInterface(s.Recv()))
}

// safeBinary reports whether be cannot panic: the division, shift and
// comparison cases that can.
func safeBinary(info *types.Info, be *ast.BinaryExpr) bool {
	if be.Op == token.QUO || be.Op == token.REM {
		if b, ok := info.TypeOf(be).Underlying().(*types.Basic); ok && b.Info()&(types.IsFloat|types.IsComplex) != 0 {
			return true
		}
		v := info.Types[be.Y].Value
		return v != nil && constant.Sign(v) != 0
	}
	if be.Op == token.SHL || be.Op == token.SHR {
		if info.Types[be.Y].Value != nil {
			return true
		}
		b, ok := info.TypeOf(be.Y).Underlying().(*types.Basic)
		return ok && b.Info()&types.IsUnsigned != 0
	}
	if be.Op == token.EQL || be.Op == token.NEQ {
		return objident.Predeclared(info, ast.Unparen(be.X), "nil") || objident.Predeclared(info, ast.Unparen(be.Y), "nil") ||
			!holdsInterface(info.TypeOf(be.X)) || !holdsInterface(info.TypeOf(be.Y))
	}
	return true
}

// holdsInterface reports whether comparing two values of type t can compare
// interface values, which panics when their dynamic types are not comparable.
func holdsInterface(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return true
	case *types.Array:
		return holdsInterface(u.Elem())
	case *types.Struct:
		for f := range u.Fields() {
			if holdsInterface(f.Type()) {
				return true
			}
		}
	}
	return false
}

// safeConversion reports whether call, when it is a conversion, cannot panic:
// converting a slice to an array or a pointer to an array panics when the
// slice is too short.
func safeConversion(info *types.Info, call *ast.CallExpr) bool {
	if !info.Types[call.Fun].IsType() {
		return true
	}
	t := info.TypeOf(call)
	ptr, isPtr := t.Underlying().(*types.Pointer)
	if _, isArray := t.Underlying().(*types.Array); !isArray && (!isPtr || !isArrayType(ptr.Elem())) {
		return true
	}
	return types.Identical(t, info.TypeOf(call.Args[0]))
}

func isArrayType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Array)
	return ok
}

// OwnType reports whether e has a type of its own, which it keeps wherever it
// is written: e is not a constant, nil or a generic function left to type
// inference, and through parentheses it is a call, an identifier, a selector,
// an index or instantiation, a dereference, a type assertion or a slice
// expression. The others can take their type from where they are written:
// var x int64 = 1 << n makes the shift an int64, where new(1 << n) does not,
// and new(g) of a generic g does not compile.
func OwnType(info *types.Info, e ast.Expr) bool {
	e = ast.Unparen(e)
	if info.Types[e].Value != nil || objident.Predeclared(info, e, "nil") || inferred(info, e) {
		return false
	}
	switch e.(type) {
	case *ast.CallExpr, *ast.Ident, *ast.SelectorExpr, *ast.IndexExpr, *ast.IndexListExpr, *ast.StarExpr, *ast.TypeAssertExpr, *ast.SliceExpr:
		return true
	}
	return false
}

// Instance returns the instantiation that e, a generic function's name (g or
// pkg.G), records in info.Instances.
func Instance(info *types.Info, e ast.Expr) (types.Instance, bool) {
	if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok {
		e = sel.Sel
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return types.Instance{}, false
	}
	inst, ok := info.Instances[id]
	return inst, ok
}

// inferred reports whether e names a generic function and leaves some of its
// type arguments to inference: g or pkg.G, or g[int] when g has more type
// parameters, which only the context may supply (new(g[int]) cannot infer the
// rest; probed). A partial instantiation that constraint inference completes
// (slices.Sort[[]int]) counts too: a miss, never a false positive.
func inferred(info *types.Info, e ast.Expr) bool {
	explicit := 0
	switch x := e.(type) {
	case *ast.IndexExpr:
		e, explicit = x.X, 1
	case *ast.IndexListExpr:
		e, explicit = x.X, len(x.Indices)
	}
	inst, ok := Instance(info, e)
	return ok && inst.TypeArgs.Len() > explicit
}
