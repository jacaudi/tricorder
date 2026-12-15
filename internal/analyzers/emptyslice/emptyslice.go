package emptyslice

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a slice tested for emptiness by comparing it with nil.
var Analyzer = &analysis.Analyzer{
	Name: "emptyslice",
	Doc: `reports a slice parameter or local compared with nil to test whether it is empty

x == nil or x != nil (either operand order, parentheses allowed) where x is an
identifier whose type is an unnamed slice type (a named type such as net.IP or
json.RawMessage is skipped, and so is a type parameter), whose object is a
parameter or a local variable of the enclosing function (a field, a
package-level variable and a named result are skipped), and no assignment or
definition of which in that function has a call on its right-hand side → one
diagnostic per comparison, at the comparison, suggesting len(x) == 0 for x == nil
and len(x) != 0 for x != nil. Calls are the ones a value can
come out of with a meaningful nil: a conversion, len and cap are not calls,
append and make are, and so is a receive; a variable whose address is taken is
skipped, since a write through the pointer is not seen. Multi-value
assignments count, and so do a type-switch variable whose value comes from a
call and a range variable whose value comes from a call, an iterator function
or a channel. Test files
are checked too. Known false positive (D153): JSON normalisation
if s == nil { s = []T{} }, where len(s) == 0 works too; suppress with
//nolint:tricorder // emptyslice: <why>.

(Uber: nil is a valid slice; Google style: nil slices)`,
	URL: rulesurl.TR("emptyslice"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.FuncDecl, *ast.FuncLit: // the outermost function owns the variables of its literals
				check(pass, n)
				return false
			}
			return true
		})
	}
	return nil, nil
}

// nilTest is a comparison of the variable v with nil.
type nilTest struct {
	cmp *ast.BinaryExpr
	v   types.Object
}

// check reports the nil tests in fn, a function declaration or literal, that
// the narrowing of D208 leaves.
func check(pass *analysis.Pass, fn ast.Node) {
	skip, tests := scan(pass.TypesInfo, fn)
	for _, t := range tests {
		if skip[t.v] || !isSlice(t.v.Type()) || !declaredIn(t.v, fn) {
			continue
		}
		pass.Reportf(t.cmp.Pos(), "tests slice emptiness with %s; use len(%s) %s 0 (Uber: nil is a valid slice)", exprident.Print(t.cmp), t.v.Name(), t.cmp.Op)
	}
}

// scan walks fn and returns the variables it must not report, the result
// variables and the variables a call may set, and its nil comparisons.
func scan(info *types.Info, fn ast.Node) (map[types.Object]bool, []nilTest) {
	skip := map[types.Object]bool{}
	var tests []nilTest
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncType:
			for _, name := range resultNames(n) {
				skip[info.Defs[name]] = true
			}
		case *ast.AssignStmt:
			assign(info, skip, n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			assign(info, skip, identExprs(n.Names), n.Values)
		case *ast.RangeStmt:
			skipFromCall(info, skip, n.X, n.Key, n.Value)
		case *ast.TypeSwitchStmt:
			skipClauses(info, skip, n)
		case *ast.UnaryExpr:
			if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && n.Op == token.AND {
				skip[info.Uses[id]] = true
			}
		case *ast.BinaryExpr:
			if v := nilTested(info, n); v != nil {
				tests = append(tests, nilTest{n, v})
			}
		}
		return true
	})
	return skip, tests
}

// skipFromCall marks the variables of vars when e, the value they take their
// own values from, runs a call, or is an iterator function that ranging calls
// or a channel that ranging receives from.
func skipFromCall(info *types.Info, skip map[types.Object]bool, e ast.Expr, vars ...ast.Expr) {
	switch info.TypeOf(e).Underlying().(type) {
	case *types.Signature, *types.Chan:
	default:
		if exprident.CallFree(info, e) {
			return
		}
	}
	for _, v := range vars {
		if id, ok := ast.Unparen(v).(*ast.Ident); ok {
			skip[info.ObjectOf(id)] = true
		}
	}
}

// skipClauses marks the variable a type switch binds in each clause when its
// guard runs a call. The guard's own identifier has no object; each clause has
// an implicit one.
func skipClauses(info *types.Info, skip map[types.Object]bool, sw *ast.TypeSwitchStmt) {
	var guard ast.Expr
	switch a := sw.Assign.(type) {
	case *ast.AssignStmt:
		guard = a.Rhs[0]
	case *ast.ExprStmt:
		guard = a.X
	}
	if guard == nil || exprident.CallFree(info, guard) {
		return
	}
	for _, clause := range sw.Body.List {
		skip[info.Implicits[clause]] = true
	}
}

// resultNames returns the names of ft's named results.
func resultNames(ft *ast.FuncType) []*ast.Ident {
	if ft.Results == nil {
		return nil
	}
	var names []*ast.Ident
	for _, field := range ft.Results.List {
		names = append(names, field.Names...)
	}
	return names
}

// assign marks each variable of lhs that the matching value of rhs can set
// from a call.
func assign(info *types.Info, skip map[types.Object]bool, lhs, rhs []ast.Expr) {
	if len(rhs) == 0 { // var x T
		return
	}
	for i, l := range lhs {
		id, ok := ast.Unparen(l).(*ast.Ident)
		if !ok {
			continue
		}
		// x, err := f() has one value on the right for every variable.
		if !exprident.CallFree(info, rhs[min(i, len(rhs)-1)]) {
			skip[info.ObjectOf(id)] = true
		}
	}
}

// identExprs returns ids as expressions.
func identExprs(ids []*ast.Ident) []ast.Expr {
	out := make([]ast.Expr, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// nilTested returns the variable that be compares with nil, either way
// round, or nil when be is not such a comparison.
func nilTested(info *types.Info, be *ast.BinaryExpr) types.Object {
	if be.Op != token.EQL && be.Op != token.NEQ {
		return nil
	}
	x, y := ast.Unparen(be.X), ast.Unparen(be.Y)
	if objident.Predeclared(info, x, "nil") {
		x = y
	} else if !objident.Predeclared(info, y, "nil") {
		return nil
	}
	if id, ok := x.(*ast.Ident); ok {
		if v, ok := info.Uses[id].(*types.Var); ok {
			return v
		}
	}
	return nil
}

// isSlice reports whether t is an unnamed slice type, or an alias of one.
func isSlice(t types.Type) bool {
	_, ok := types.Unalias(t).(*types.Slice)
	return ok
}

// declaredIn reports whether v is declared inside fn: a parameter, a local
// or a variable of a nested function literal, not a package-level variable.
func declaredIn(v types.Object, fn ast.Node) bool {
	return fn.Pos() <= v.Pos() && v.Pos() < fn.End()
}
