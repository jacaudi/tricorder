package ifassign

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports an if/else that assigns one variable in both branches and
// an error variable whose scope is wider than the next if.
var Analyzer = &analysis.Analyzer{
	Name: "ifassign",
	Doc: `reports an if/else that assigns one variable in both branches, and an error variable declared just before the only if that uses it

if c { x = A } else { x = B } → one diagnostic, at the if, when each branch holds
exactly one plain = assignment of one value to the same variable x, written as
an identifier (a field or an element is skipped), the if has no init statement
and is not the else of another if, and none of A, B and c mentions x. The
rewrite x = B; if c { x = A } moves B before the test, and D135 says a rewrite
never changes behaviour, so B must be panic-free (exprident.PanicFree: no call,
receive or function literal, dereference, index of a slice, array or string,
slice expression, type assertion, division by a value that may be zero, signed
shift count or interface comparison). When c has a call, B must also be a
constant or nil and x a variable of the function that no closure captures and
no address reaches (varident.Escapes), since the call may read x through either.
When c has no call but x is package-level or escapes, c must also be panic-free,
since a dereference, an indirect selector or an index reads x through its
address. A stays in the if, where a call is fine.

A := statement on one line whose names, ignoring _, are at least one, all new
(a redeclared name in a multi-name := is reused, and moving it would change which
variable the code means) and all of type error, immediately followed in the same
block by an if without an init statement whose condition uses one of them, when
none of them is used after that if → one diagnostic, at the assignment, naming
the variables. Uses inside the if, its else-if conditions and its else are fine.
Variables of any other type are not reported (D209: the guides write
got := f(); if got != want themselves). Test files are checked too; suppress
with //nolint:tricorder // ifassign: <why>.

(Uber: unnecessary else, reduce scope of variables)`,
	URL: rulesurl.TR("ifassign"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		elseOf := map[*ast.IfStmt]bool{} // ifs that are the else of another if
		escaped := sync.OnceValue(func() map[types.Object]bool { return varident.Escapes(pass.TypesInfo, f) })
		ast.Inspect(f, func(n ast.Node) bool {
			if ifs, ok := n.(*ast.IfStmt); ok {
				if next, ok := ifs.Else.(*ast.IfStmt); ok {
					elseOf[next] = true // the outer if is visited first
				}
				if !elseOf[ifs] {
					checkBranches(pass, ifs, escaped)
				}
			}
			return true
		})
		stmtident.Lists(f, func(list []ast.Stmt) { checkScope(pass, list) })
	}
	return nil, nil
}

// checkBranches reports ifs when both of its branches assign one value to the
// same variable and the else value can become the default.
func checkBranches(pass *analysis.Pass, ifs *ast.IfStmt, escaped func() map[types.Object]bool) {
	els, ok := ifs.Else.(*ast.BlockStmt)
	if !ok || ifs.Init != nil {
		return
	}
	info := pass.TypesInfo
	x, a := soleAssign(info, ifs.Body)
	y, b := soleAssign(info, els)
	if x == nil || x != y {
		return
	}
	// The condition is read before either branch writes x; after the rewrite it
	// would read x = B.
	if stmtident.Mentions(info, a, x) || stmtident.Mentions(info, b, x) || stmtident.Mentions(info, ifs.Cond, x) || !exprident.PanicFree(info, b) {
		return
	}
	// Hoisting B past the condition is safe only if the condition cannot read x
	// through an alias. x is reachable when it is package-level or a closure or
	// an address captures it. A call may read it through either, and may change
	// what B reads, so only a constant default hoists past a call. With no call,
	// a dereference, an indirect selector or an index can still read x through
	// its address, so the condition must read only plain values.
	reachable := x.Parent() == x.Pkg().Scope() || escaped()[x]
	if exprident.CallFree(info, ifs.Cond) {
		if reachable && !exprident.PanicFree(info, ifs.Cond) {
			return
		}
	} else if !isConstant(info, b) || reachable {
		return
	}
	pass.Reportf(ifs.Pos(), "assigns %s in both branches; assign the else value first and drop the else (Uber: unnecessary else)", x.Name())
}

// isConstant reports whether e is a constant or nil, a value no call changes.
func isConstant(info *types.Info, e ast.Expr) bool {
	return info.Types[e].Value != nil || objident.Predeclared(info, ast.Unparen(e), "nil")
}

// soleAssign returns the variable and the value of block, when it holds
// exactly one statement x = v with x an identifier.
func soleAssign(info *types.Info, block *ast.BlockStmt) (*types.Var, ast.Expr) {
	if len(block.List) != 1 {
		return nil, nil
	}
	as, ok := block.List[0].(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil, nil
	}
	id, ok := ast.Unparen(as.Lhs[0]).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, _ := info.Uses[id].(*types.Var) // nil for _
	return v, as.Rhs[0]
}

// checkScope reports each error-declaring := in list that only the next if
// uses.
func checkScope(pass *analysis.Pass, list []ast.Stmt) {
	info := pass.TypesInfo
	for i, stmt := range list[:max(len(list)-1, 0)] {
		decl, ok := stmt.(*ast.AssignStmt)
		next, isIf := list[i+1].(*ast.IfStmt)
		if !ok || !isIf || decl.Tok != token.DEFINE || next.Init != nil || !oneLine(pass.Fset, decl) {
			continue
		}
		vars := newErrors(info, decl)
		uses := func(n ast.Node) bool {
			return slices.ContainsFunc(vars, func(v *types.Var) bool { return stmtident.Mentions(info, n, v) })
		}
		if len(vars) == 0 || !uses(next.Cond) || slices.ContainsFunc(list[i+2:], func(s ast.Stmt) bool { return uses(s) }) {
			continue
		}
		names := make([]string, len(vars))
		for j, v := range vars {
			names[j] = v.Name()
		}
		verb, pronoun := "is", "it"
		if len(names) > 1 {
			verb, pronoun = "are", "them"
		}
		pass.Reportf(decl.Pos(), "%s %s used only by the next if; declare %s in the if statement (Uber: reduce scope of variables)", strings.Join(names, ", "), verb, pronoun)
	}
}

// oneLine reports whether n starts and ends on one line.
func oneLine(fset *token.FileSet, n ast.Node) bool {
	return fset.Position(n.Pos()).Line == fset.Position(n.End()).Line
}

// newErrors returns the variables decl declares, ignoring _, when there is at
// least one and every one is new and of type error; otherwise nil.
func newErrors(info *types.Info, decl *ast.AssignStmt) []*types.Var {
	var vars []*types.Var
	for _, l := range decl.Lhs {
		id, ok := l.(*ast.Ident)
		if !ok {
			return nil
		}
		if id.Name == "_" {
			continue
		}
		v, ok := info.Defs[id].(*types.Var) // nil for a name := reuses
		if !ok || !typeident.IsError(v.Type()) {
			return nil
		}
		vars = append(vars, v)
	}
	return vars
}
