package constbytes

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a []byte conversion of a constant string that escapes on
// every iteration of a loop.
var Analyzer = &analysis.Analyzer{
	Name: "constbytes",
	Doc: `reports a []byte conversion of a constant string in a loop whose result escapes; convert it once before the loop

[]byte(c) with c a constant string ([]byte or an alias of it; a named
byte-slice type is not matched) in the body of a for or range statement of the
same function (a conversion in a function literal counts only for a loop
inside the literal), whose result escapes syntactically on every iteration: an
argument of a call through an interface method (a type parameter's included)
or a func-typed variable, field or parameter; assigned to a package-level
variable, a variable declared before the loop body (range and for variables
included), a map or slice element, or a field, except a field of a struct or
array declared in the loop body and reached without a dereference (it stays on
the stack); an element (not spread) of append; sent on a channel → convert it
once before the loop (every use then shares one array, so no receiver may
modify it). Arguments of concrete functions and methods (bytes.Equal,
(*bytes.Buffer).Write, append(dst, b...)) and a conversion in a return are not
reported; _test.go files included. Known false positives (D153): an interface
call the compiler devirtualizes; a func variable bound to a concrete closure
(diyddns hub_test.go:105); suppress with //nolint:tricorder // constbytes:
<why>. Known miss: a concrete callee that stores or boxes its argument
(fmt.Println)

The conversion allocates on every iteration.

(Uber: avoid repeated string-to-byte conversions)`,
	URL: rulesurl.TR("constbytes"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			conv, ok := n.(*ast.CallExpr)
			if !ok || !constConversion(info, conv) {
				return true
			}
			if body := loopBody(conv, stack); body != nil && escapes(info, conv, stack, body) {
				pass.Reportf(conv.Pos(), "[]byte(%s) allocates a new slice on every iteration because it escapes; convert it once before the loop, and then every use shares one array, so no receiver may modify it (Uber: avoid repeated string-to-byte conversions)", exprident.Print(conv.Args[0]))
			}
			return true
		})
	}
	return nil, nil
}

// constConversion reports whether call converts a constant string to []byte,
// written as []byte or an alias of it. A named byte-slice type is not []byte.
func constConversion(info *types.Info, call *ast.CallExpr) bool {
	tv := info.Types[call.Fun]
	if !tv.IsType() || len(call.Args) != 1 {
		return false
	}
	s, ok := types.Unalias(tv.Type).(*types.Slice)
	if !ok || !types.Identical(s.Elem(), types.Typ[types.Byte]) {
		return false
	}
	_, ok = constident.String(info, call.Args[0])
	return ok
}

// loopBody returns the body of the innermost for or range statement whose
// body holds conv, whose ancestors are stack, or nil when a function literal
// or a return statement comes first: a literal's body runs on its own terms,
// and a return runs once per call, not once per iteration.
func loopBody(conv ast.Node, stack []ast.Node) *ast.BlockStmt {
	child := conv
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.ReturnStmt:
			return nil
		case *ast.ForStmt:
			if child == n.Body {
				return n.Body
			}
		case *ast.RangeStmt:
			if child == n.Body {
				return n.Body
			}
		}
		child = n
	}
	return nil
}

// escapes reports whether conv, in the loop body body, escapes on each
// iteration by a shape the syntax shows: an argument of a call through an
// interface method or a function variable, a store that outlives the
// iteration, an element of append, or a channel send.
func escapes(info *types.Info, conv *ast.CallExpr, stack []ast.Node, body *ast.BlockStmt) bool {
	var e ast.Expr = conv
	i := len(stack) - 1
	for ; i > 0; i-- {
		paren, ok := stack[i].(*ast.ParenExpr)
		if !ok {
			break
		}
		e = paren
	}
	switch p := stack[i].(type) {
	case *ast.CallExpr:
		return escapingArg(info, p, slices.Index(p.Args, e))
	case *ast.AssignStmt:
		k := slices.Index(p.Rhs, e)
		return p.Tok == token.ASSIGN && k >= 0 && len(p.Lhs) == len(p.Rhs) && outlives(info, p.Lhs[k], body)
	case *ast.SendStmt:
		return p.Value == e
	}
	return false
}

// escapingArg reports whether call's argument k escapes: an element of
// append, not its spread final argument, or any argument of a call through an
// interface method (a type parameter's included) or through a variable,
// field or parameter of func type. A concrete callee is trusted not to keep
// it.
func escapingArg(info *types.Info, call *ast.CallExpr, k int) bool {
	if k < 0 {
		return false // the callee itself, not an argument (unreachable in type-checked code)
	}
	if objident.Builtin(info, call, "append") {
		return k > 0 && (!call.Ellipsis.IsValid() || k < len(call.Args)-1)
	}
	switch callee := typeutil.Callee(info, call).(type) {
	case *types.Func:
		recv := callee.Signature().Recv()
		return recv != nil && types.IsInterface(recv.Type())
	case *types.Var:
		return true
	}
	return false
}

// outlives reports whether lhs, assigned in the loop body body, holds its
// value past the iteration: a variable declared outside body; a map or slice
// element; or a field (any selector, so a qualified package-level variable
// too) unless it is part of a variable declared in body, reached without a
// dereference (exprident.PartOf). That struct or array is made again on the
// stack on every iteration (go build -gcflags=-m: does not escape); an element
// store or a store through a pointer escapes wherever its root is declared.
func outlives(info *types.Info, lhs ast.Expr, body *ast.BlockStmt) bool {
	switch l := ast.Unparen(lhs).(type) {
	case *ast.Ident:
		v, ok := info.Uses[l].(*types.Var) // none for _
		return ok && outside(v, body)
	case *ast.SelectorExpr:
		return !exprident.PartOf(info, l, func(r ast.Expr) bool {
			id, ok := r.(*ast.Ident)
			if !ok {
				return false
			}
			v, ok := info.Uses[id].(*types.Var)
			return ok && !outside(v, body)
		})
	case *ast.IndexExpr:
		switch info.TypeOf(l.X).Underlying().(type) {
		case *types.Map, *types.Slice:
			return true
		}
	}
	return false
}

// outside reports whether v is package-level or declared before body. A range
// or for-loop variable is declared before body, and the compiler moves a
// value assigned to it to the heap too.
func outside(v *types.Var, body *ast.BlockStmt) bool {
	return v.Parent() == v.Pkg().Scope() || v.Pos() < body.Lbrace
}
