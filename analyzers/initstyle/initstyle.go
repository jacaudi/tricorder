package initstyle

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

// Analyzer reports new of a slice, map or chan type, a struct built empty
// and then filled field by field, var x = v inside a function, and x := T{}
// for a zero struct or array.
var Analyzer = &analysis.Analyzer{
	Name: "initstyle",
	Doc: `reports new([]T), new(T) or &T{} filled field by field, var x = v in a function, and x := T{} for a zero value

new(T) with a slice, map or chan type argument (a Go 1.26 new(expr) value is
not one) → make; p := new(T), p := &T{}, var p = new(T) or var p = &T{} (T a
struct) directly followed by p.f = <expr> to a field declared directly in T
(not promoted) whose right-hand side does not name p → one composite literal,
protobuf messages (ProtoReflect on T or *T) skipped; an ungrouped single-name
untyped var x = v in a function → x := v, unless x is the operand of & in the
function (newval's domain) or v is an empty slice literal (left to revive
enforce-slice-style, which asks for a nil slice); a single-name x := T{} or
var x = T{} with an empty struct or array literal → var x T ([...]T{}
skipped). One diagnostic per declaration: the field-by-field fill is tried
first, then the zero-value literal, then :=. Grouped var ( … ) blocks,
multi-name, typed and blank declarations, x := T{} with an empty map literal,
and empty slice literals (revive enforce-slice-style reports them) are not
reported by the declaration clauses (new of a slice, map or chan type is
reported wherever it appears); _test.go files included

(Effective Go: allocation with make, composite literals; Uber: local variable
declarations)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-initstyle",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if kind := madeKind(info, call); kind != "" {
					t := exprident.Print(call.Args[0])
					pass.Reportf(call.Pos(), "new(%s) returns a pointer to a nil %s; use make(%s, …), which returns the %s itself, not a pointer to it (Effective Go: allocation with make)", t, kind, t, kind)
				}
			}
			return true
		})
		addressed := addressedVars(info, f)
		// Statement lists exist only in function bodies, so every declaration
		// found here is inside a function.
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i := range list {
				check(pass, list, i, addressed)
			}
		})
	}
	return nil, nil
}

// madeKind returns "slice", "map" or "chan" when call is the builtin new with
// a type argument of that underlying type, which make builds instead. A Go
// 1.26 new(expr) takes a value, not a type, and a type parameter's
// underlying type is its constraint interface.
func madeKind(info *types.Info, call *ast.CallExpr) string {
	if !objident.Builtin(info, call, "new") || len(call.Args) != 1 {
		return ""
	}
	tv := info.Types[call.Args[0]]
	if !tv.IsType() {
		return ""
	}
	switch tv.Type.Underlying().(type) {
	case *types.Slice:
		return "slice"
	case *types.Map:
		return "map"
	case *types.Chan:
		return "chan"
	}
	return ""
}

// addressedVars returns the variables that are the operand of & in f. A local
// variable is visible only inside its function, so this is also the set for
// any one function of f.
func addressedVars(info *types.Info, f *ast.File) map[types.Object]bool {
	addressed := map[types.Object]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.AND {
			if id, ok := ast.Unparen(u.X).(*ast.Ident); ok {
				addressed[info.Uses[id]] = true
			}
		}
		return true
	})
	return addressed
}

// decl is a single-variable declaration x := v, or an ungrouped untyped
// var x = v.
type decl struct {
	id    *ast.Ident
	value ast.Expr
	isVar bool
}

// single matches x := v and var x = v with one name and no type, outside a
// var ( … ) group. A blank x is skipped: _ := v does not compile, and no
// _.f = e can follow.
func single(stmt ast.Stmt) (decl, bool) {
	var d decl
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		if s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return decl{}, false
		}
		id, ok := s.Lhs[0].(*ast.Ident)
		if !ok {
			return decl{}, false
		}
		d = decl{id: id, value: s.Rhs[0]}
	case *ast.DeclStmt:
		gd, ok := s.Decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR || gd.Lparen.IsValid() || len(gd.Specs) != 1 {
			return decl{}, false
		}
		vs, ok := gd.Specs[0].(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 || vs.Type != nil {
			return decl{}, false
		}
		d = decl{id: vs.Names[0], value: vs.Values[0], isVar: true}
	default:
		return decl{}, false
	}
	return d, d.id.Name != "_"
}

// check reports list[i] when it is a declaration of addendum §5.5's clause 2,
// 4 or 3, tried in that order, so each declaration gets one diagnostic.
func check(pass *analysis.Pass, list []ast.Stmt, i int, addressed map[types.Object]bool) {
	info := pass.TypesInfo
	d, ok := single(list[i])
	if !ok {
		return
	}
	obj := info.Defs[d.id]
	if obj == nil {
		return
	}
	if filled(info, d.value, obj, list[i+1:]) {
		pass.Reportf(list[i].Pos(), "%s is built with %s and then filled field by field; set the fields in one composite literal (Effective Go: composite literals)", d.id.Name, exprident.Print(d.value))
		return
	}
	if lit := zeroLiteral(info, d.value); lit != nil {
		form := d.id.Name + " :="
		if d.isVar {
			form = "var " + d.id.Name + " ="
		}
		t := exprident.Print(lit.Type)
		pass.Reportf(list[i].Pos(), "%s %s{} spells out the zero value; declare var %s %s (Uber: use var for zero-value structs)", form, t, d.id.Name, t)
		return
	}
	if d.isVar && !addressed[obj] && !madeNew(info, d.value) && !emptySlice(info, d.value) {
		v := exprident.Print(d.value)
		pass.Reportf(list[i].Pos(), "var %s = %s inside a function; use %s := %s (Uber: local variable declarations)", d.id.Name, v, d.id.Name, v)
	}
}

// madeNew reports whether e is a new call that madeKind reports.
func madeNew(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	return ok && madeKind(info, call) != ""
}

// emptySlice reports whether e is a slice composite literal with no
// elements. revive enforce-slice-style (enabled, nil) reports var s = []T{}
// and asks for var s []T, so := advice would contradict it (D153).
func emptySlice(info *types.Info, e ast.Expr) bool {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 0 {
		return false
	}
	_, ok = info.TypeOf(lit).Underlying().(*types.Slice)
	return ok
}

// filled reports whether value is new(T) or an empty &T{}, T a struct that is
// not a protobuf message, and the next statement, rest[0], is an assignment
// v.f = e to a field declared directly in T (a promoted field cannot be keyed
// in a composite literal) whose e does not name v. The assignments that
// follow it fold into the literal up to the first that does not qualify, so
// only the first decides.
func filled(info *types.Info, value ast.Expr, v types.Object, rest []ast.Stmt) bool {
	t := builtStruct(info, value)
	if t == nil || len(rest) == 0 || protoMessage(t) {
		return false
	}
	as, ok := rest[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return false
	}
	sel, ok := as.Lhs[0].(*ast.SelectorExpr)
	if !ok || !stmtident.IsVar(info, sel.X, v) {
		return false
	}
	field := info.Selections[sel]
	return field != nil && field.Kind() == types.FieldVal && len(field.Index()) == 1 && !stmtident.Mentions(info, as.Rhs[0], v)
}

// builtStruct returns T when e is new(T) or &T{} with no elements, and T's
// underlying type is a struct.
func builtStruct(info *types.Info, e ast.Expr) types.Type {
	var t types.Type
	switch e := ast.Unparen(e).(type) {
	case *ast.CallExpr:
		if objident.Builtin(info, e, "new") && len(e.Args) == 1 && info.Types[e.Args[0]].IsType() {
			t = info.Types[e.Args[0]].Type
		}
	case *ast.UnaryExpr:
		if lit, ok := ast.Unparen(e.X).(*ast.CompositeLit); ok && e.Op == token.AND && len(lit.Elts) == 0 {
			t = info.TypeOf(lit)
		}
	}
	if t == nil {
		return nil
	}
	if _, ok := t.Underlying().(*types.Struct); !ok {
		return nil
	}
	return t
}

// protoMessage reports whether t or *t has a ProtoReflect method, as every
// generated protobuf message has on *t.
func protoMessage(t types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(t), false, nil, "ProtoReflect")
	_, ok := obj.(*types.Func)
	return ok
}

// zeroLiteral returns e, through parentheses, when it is a composite literal
// with no elements whose type is a struct or array. [...]T{} is skipped:
// var x [...]T does not compile.
func zeroLiteral(info *types.Info, e ast.Expr) *ast.CompositeLit {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || len(lit.Elts) != 0 || lit.Type == nil {
		return nil
	}
	if arr, ok := lit.Type.(*ast.ArrayType); ok {
		if _, dots := arr.Len.(*ast.Ellipsis); dots {
			return nil
		}
	}
	switch info.TypeOf(lit).Underlying().(type) {
	case *types.Struct, *types.Array:
		return lit
	}
	return nil
}
