package deletefunc

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.21"

// perIteration is the version from which each loop iteration has its own k
// and v, as each call of the maps.DeleteFunc predicate does.
const perIteration = "go1.22"

// Analyzer reports for k, v := range m { if cond { delete(m, k) } }, which
// maps.DeleteFunc replaces.
var Analyzer = &analysis.Analyzer{
	Name: "deletefunc",
	Doc: `reports a map loop that deletes only the matching entries; use maps.DeleteFunc

Map loop that deletes only the entries matching a condition → maps.DeleteFunc
(no auto-fix)

(Go 1.21)`,
	URL: rulesurl.TR("deletefunc"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		fresh := gover.FileAtLeast(pass, f, perIteration)
		ast.Inspect(f, func(n ast.Node) bool {
			if loop, ok := n.(*ast.RangeStmt); ok {
				check(pass, loop, fresh)
			}
			return true
		})
	}
	return nil, nil
}

// check reports loop when it is for k[, v] := range m { if cond { delete(m, k) } }.
// info.Defs has k and v only when the loop declares them with :=, so the
// IsVar check on the delete key also rejects for k = range m. Before Go 1.22
// (fresh false) the loop shares one k and v across iterations, so a function
// literal in cond that mentions them could see a later iteration's values,
// which the predicate's own k and v never do; such a loop is skipped.
func check(pass *analysis.Pass, loop *ast.RangeStmt, fresh bool) {
	info := pass.TypesInfo
	if !exprident.IsRef(loop.X) {
		return
	}
	if _, ok := info.TypeOf(loop.X).Underlying().(*types.Map); !ok {
		return // a type-parameter map's underlying type is an interface
	}
	key, _ := loop.Key.(*ast.Ident)
	val, _ := loop.Value.(*ast.Ident)
	cond, call := soleDelete(info, loop.Body)
	if call == nil || !exprident.Same(info, call.Args[0], loop.X) || !stmtident.IsVar(info, call.Args[1], info.Defs[key]) {
		return
	}
	if writes(info, cond, info.Defs[key], info.Defs[val]) {
		return
	}
	if !fresh && captures(info, cond, info.Defs[key], info.Defs[val]) {
		return
	}
	m := types.ExprString(ast.Unparen(loop.X))
	pass.Reportf(loop.Pos(), "loop deletes the entries of %s that match a condition; use maps.DeleteFunc(%s, <predicate>) (Go 1.21)", m, m)
}

// soleDelete returns the condition and the delete call when body is exactly
// if cond { delete(...) }, with no init and no else.
func soleDelete(info *types.Info, body *ast.BlockStmt) (ast.Expr, *ast.CallExpr) {
	if len(body.List) != 1 {
		return nil, nil
	}
	ifs, ok := body.List[0].(*ast.IfStmt)
	if !ok || ifs.Init != nil || ifs.Else != nil || len(ifs.Body.List) != 1 {
		return nil, nil
	}
	stmt, ok := ifs.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return nil, nil
	}
	call, ok := stmt.X.(*ast.CallExpr)
	if !ok || !objident.Builtin(info, call, "delete") {
		return nil, nil
	}
	return ifs.Cond, call
}

// writes reports whether cond can change key or val (design §5.5 condition
// 4): it assigns to, increments, decrements or takes the address of either, or
// of a part of either reached without a pointer, explicitly or implicitly
// (exprident.AddressOf). The predicate passed to maps.DeleteFunc gets its own
// copies, so the delete would see a different key.
func writes(info *types.Info, cond ast.Expr, key, val types.Object) bool {
	in := func(e ast.Expr) bool {
		return exprident.PartOf(info, e, func(root ast.Expr) bool {
			return stmtident.IsVar(info, root, key) || stmtident.IsVar(info, root, val)
		})
	}
	found := false
	ast.Inspect(cond, func(n ast.Node) bool {
		found = found || changes(info, n, in)
		return !found
	})
	return found
}

// captures reports whether cond holds a function literal that mentions key
// or val.
func captures(info *types.Info, cond ast.Expr, key, val types.Object) bool {
	found := false
	ast.Inspect(cond, func(n ast.Node) bool {
		if lit, ok := n.(*ast.FuncLit); ok {
			ast.Inspect(lit.Body, func(m ast.Node) bool {
				if id, ok := m.(*ast.Ident); ok {
					found = found || stmtident.IsVar(info, id, key) || stmtident.IsVar(info, id, val)
				}
				return !found
			})
		}
		return !found
	})
	return found
}

// changes reports whether n writes to, or takes the address of, an operand
// for which in is true.
func changes(info *types.Info, n ast.Node, in func(ast.Expr) bool) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		return slices.ContainsFunc(n.Lhs, in)
	case *ast.IncDecStmt:
		return in(n.X)
	case *ast.RangeStmt:
		return n.Tok == token.ASSIGN && (in(n.Key) || in(n.Value))
	}
	x := exprident.AddressOf(info, n)
	return x != nil && in(x)
}
