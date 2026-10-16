package sortedkeys

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
)

const gate = "go1.23"

// Analyzer reports a seed, a loop that appends every key or value of a map to
// it, and optionally a sort, which slices.Collect or slices.Sorted with
// maps.Keys or maps.Values replaces.
var Analyzer = &analysis.Analyzer{
	Name: "sortedkeys",
	Doc:  "reports a loop that collects map keys or values; use slices.Collect or slices.Sorted with maps.Keys or maps.Values (Go 1.23)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-sortedkeys",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		stmtident.Lists(f, func(list []ast.Stmt) {
			for i := 1; i < len(list); i++ {
				check(pass, list, i)
			}
		})
	}
	return nil, nil
}

// check reports list[i] when it is a collect loop over a map whose slice is
// seeded by list[i-1] (design §6.3).
func check(pass *analysis.Pass, list []ast.Stmt, i int) {
	info := pass.TypesInfo
	loop, ok := list[i].(*ast.RangeStmt)
	if !ok {
		return
	}
	s, elem, which := collect(info, loop)
	if s == nil {
		return
	}
	made, ok := seed(info, list[i-1], s, elem, loop.X)
	if !ok || !objident.PackageAt(pass.Pkg, loop.Pos(), "slices") || !objident.PackageAt(pass.Pkg, loop.Pos(), "maps") {
		return
	}
	m := types.ExprString(loop.X)
	what, use := "collected in a loop", "slices.Collect"
	if i+1 < len(list) && sorts(info, list[i+1], s) {
		what, use = "appended and sorted by hand", "slices.Sorted"
	}
	note := ""
	if made {
		note = ", which returns nil rather than an empty slice for an empty map"
	}
	pass.Reportf(loop.Pos(), "%s of %s are %s; use %s(maps.%s(%s))%s (Go 1.23)", strings.ToLower(which), m, what, use, which, m, note)
}

// collect matches for k := range m { s = append(s, k) }, or the value form
// for _, v := range m { s = append(s, v) }, over a map (not a type
// parameter) that does not name s, and returns s, the appended loop variable
// and "Keys" or "Values". info.Defs has the loop variable only when the loop
// declares it with := and it is not blank, which rejects for k = range m and
// for k, _ := range m; a body that appends one variable cannot use the other.
func collect(info *types.Info, loop *ast.RangeStmt) (*types.Var, *ast.Ident, string) {
	if _, ok := info.TypeOf(loop.X).Underlying().(*types.Map); !ok || len(loop.Body.List) != 1 {
		return nil, nil, ""
	}
	e, which := loop.Key, "Keys"
	if loop.Value != nil {
		e, which = loop.Value, "Values"
	}
	elem, _ := e.(*ast.Ident)
	s := appended(info, loop.Body.List[0], info.Defs[elem])
	if s == nil || stmtident.Mentions(info, loop.X, s) {
		return nil, nil, ""
	}
	return s, elem, which
}

// appended returns s when stmt is s = append(s, x), with x denoting obj.
func appended(info *types.Info, stmt ast.Stmt, obj types.Object) *types.Var {
	as, ok := stmt.(*ast.AssignStmt)
	if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil
	}
	call, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || !objident.Builtin(info, call, "append") || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	lhs, _ := ast.Unparen(as.Lhs[0]).(*ast.Ident)
	s, _ := info.Uses[lhs].(*types.Var)
	if s == nil || !stmtident.IsVar(info, call.Args[0], s) || !stmtident.IsVar(info, call.Args[1], obj) {
		return nil
	}
	return s
}

// seed reports whether stmt declares s as an empty slice of elem's type: var
// s []K, s := []K(nil), s := make([]K, 0) or s := make([]K, 0, len(m)). made
// is true for the make forms, which are not nil. s's type is an unnamed slice
// whose element is identical to elem's type, so slices.Collect returns the
// same type; []K{} is not a seed (D140).
func seed(info *types.Info, stmt ast.Stmt, s *types.Var, elem *ast.Ident, m ast.Expr) (made, ok bool) {
	sl, isSlice := types.Unalias(s.Type()).(*types.Slice)
	if !isSlice || !types.Identical(sl.Elem(), info.TypeOf(elem)) {
		return false, false
	}
	switch stmt := stmt.(type) {
	case *ast.DeclStmt:
		return false, varSeed(info, stmt, s)
	case *ast.AssignStmt:
		return assignSeed(info, stmt, s, m)
	}
	return false, false
}

// varSeed reports whether stmt is var s T, with no value.
func varSeed(info *types.Info, stmt *ast.DeclStmt, s *types.Var) bool {
	gd, _ := stmt.Decl.(*ast.GenDecl)
	if gd.Tok != token.VAR || len(gd.Specs) != 1 {
		return false
	}
	vs, _ := gd.Specs[0].(*ast.ValueSpec)
	return len(vs.Names) == 1 && len(vs.Values) == 0 && info.Defs[vs.Names[0]] == s
}

// assignSeed reports whether stmt is s := T(nil), or s := make(T, 0) or s :=
// make(T, 0, len(m)), for which made is true.
func assignSeed(info *types.Info, stmt *ast.AssignStmt, s *types.Var, m ast.Expr) (made, ok bool) {
	if len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
		return false, false
	}
	id, _ := stmt.Lhs[0].(*ast.Ident)
	call, isCall := ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
	if id == nil || info.Defs[id] != s || !isCall {
		return false, false
	}
	if info.Types[call.Fun].IsType() {
		return false, info.Types[call.Args[0]].IsNil()
	}
	return true, objident.Builtin(info, call, "make") && makesEmpty(info, call, m)
}

// makesEmpty reports whether call, a make of a slice, is make(T, 0) or
// make(T, 0, len(m)), with the length written as the literal 0.
func makesEmpty(info *types.Info, call *ast.CallExpr, m ast.Expr) bool {
	if !exprident.IsInt(info, call.Args[1], 0) {
		return false
	}
	if len(call.Args) == 2 {
		return true
	}
	capCall, ok := ast.Unparen(call.Args[2]).(*ast.CallExpr)
	return ok && objident.Builtin(info, capCall, "len") && exprident.Same(info, capCall.Args[0], m)
}

// sorts reports whether stmt sorts s in ascending order as slices.Sorted
// does: sort.Strings(s), sort.Ints(s), sort.Float64s(s), slices.Sort(s), or
// sort.Slice(s, func(i, j int) bool { return s[i] < s[j] }) on integers or strings.
func sorts(info *types.Info, stmt ast.Stmt, s *types.Var) bool {
	es, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 || !stmtident.IsVar(info, call.Args[0], s) {
		return false
	}
	switch objident.PkgFunc(info, call, "sort") {
	case "Strings", "Ints", "Float64s":
		return true
	case "Slice":
		return totalOrder(info.TypeOf(call.Args[0])) && ascending(info, call.Args[1], s)
	}
	return objident.PkgFunc(info, call, "slices") == "Sort"
}

// ascending reports whether e is func(i, j int) bool { return s[i] < s[j] }.
func ascending(info *types.Info, e ast.Expr, s *types.Var) bool {
	lit, ok := e.(*ast.FuncLit)
	if !ok || len(lit.Body.List) != 1 || len(lit.Type.Params.List) != 1 || len(lit.Type.Params.List[0].Names) != 2 {
		return false
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	less, ok := ret.Results[0].(*ast.BinaryExpr)
	if !ok || less.Op != token.LSS {
		return false
	}
	names := lit.Type.Params.List[0].Names
	index := func(e ast.Expr, param *ast.Ident) bool {
		ix, ok := e.(*ast.IndexExpr)
		return ok && stmtident.IsVar(info, ix.X, s) && stmtident.IsVar(info, ix.Index, info.Defs[param])
	}
	return index(less.X, names[0]) && index(less.Y, names[1])
}

// totalOrder reports whether < is a total order on the elements of the slice
// type t, as slices.Sorted's order is: integers and strings. Floats are not
// (NaN), nor is a type parameter, whose type set may hold floats.
func totalOrder(t types.Type) bool {
	s, ok := t.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := s.Elem().Underlying().(*types.Basic)
	return ok && b.Info()&(types.IsInteger|types.IsString) != 0
}
