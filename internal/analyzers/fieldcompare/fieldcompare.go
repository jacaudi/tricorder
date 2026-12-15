package fieldcompare

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a test that compares two values one field at a time or
// compares marshaled JSON bytes.
var Analyzer = &analysis.Analyzer{
	Name: "fieldcompare",
	Doc: `reports a test that compares structs field by field or compares marshaled JSON bytes

In one function declared in a _test.go file, function literals inside it
included, comparisons a.F == b.F or a.F != b.F (either operand order, the same
field name on both sides, a and b two different variables) between the same two
variables on three or more distinct fields → one diagnostic per pair of
variables, at the first comparison of the pair in source order, naming the
variables as that comparison writes them. The comparisons may be in separate
statements or joined by || and &&. Only a field selected directly from a
variable counts: a.b.F is not followed, and a comparison with any other
operator is not one. A call bytes.Equal(x, y) where x and y are both variables
declared in the same function, each assigned (with =, := or var, multi-value
included) only from calls of encoding/json's Marshal or MarshalIndent in it,
never from anything else → one diagnostic, at the call. Known false positive
(D153): a comparison of only the fields that matter, where the others are
irrelevant or unexported; suppress with //nolint:tricorder // fieldcompare:
<why>. Fewer than three fields are not reported (design §8.2). Checks _test.go
files only.

(Go test comments: compare full structures, compare stable results; Google style: full structure comparisons)`,
	URL: rulesurl.TR("fieldcompare"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				check(pass, fn)
			}
		}
	}
	return nil, nil
}

// pairKey names two variables whichever way round a comparison writes them.
type pairKey struct{ lo, hi *types.Var }

// comparison is what fn's comparisons of one pair of variables add up to.
type comparison struct {
	first  *ast.BinaryExpr // the first one in source order
	names  [2]string       // the variables as first writes them
	fields map[string]bool
}

// scan collects what one function's body holds: the comparisons of each pair
// of variables, the bytes.Equal calls and the variables assigned from a
// Marshal, and those assigned from anything else.
type scan struct {
	info      *types.Info
	pairs     []*comparison // first-seen order, so reports are stable
	byPair    map[pairKey]*comparison
	equals    []*ast.CallExpr
	marshaled map[types.Object]bool
	other     map[types.Object]bool
}

// check reports fn's field-by-field comparisons and JSON byte comparisons.
func check(pass *analysis.Pass, fn *ast.FuncDecl) {
	s := &scan{info: pass.TypesInfo, byPair: map[pairKey]*comparison{}, marshaled: map[types.Object]bool{}, other: map[types.Object]bool{}}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			s.compare(n)
		case *ast.CallExpr:
			if objident.PkgFunc(s.info, n, "bytes") == "Equal" && len(n.Args) == 2 {
				s.equals = append(s.equals, n)
			}
		case *ast.AssignStmt:
			s.assign(n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			s.assign(identExprs(n.Names), n.Values) // var x T has no values: no assignment
		}
		return true
	})

	for _, c := range s.pairs {
		if len(c.fields) >= 3 {
			pass.Reportf(c.first.Pos(), "compares %d fields of %s and %s one by one; compare the whole value (Go test comments: compare full structures)", len(c.fields), c.names[0], c.names[1])
		}
	}
	for _, call := range s.equals {
		if s.fromMarshal(fn, call.Args[0]) && s.fromMarshal(fn, call.Args[1]) {
			pass.Reportf(call.Pos(), "compares JSON bytes; compare the decoded values (Go test comments: compare stable results)")
		}
	}
}

// compare records be when it is v.F == w.F or v.F != w.F for two different
// variables v and w.
func (s *scan) compare(be *ast.BinaryExpr) {
	if be.Op != token.EQL && be.Op != token.NEQ {
		return
	}
	x, field, ok := fieldOf(s.info, be.X)
	y, other, ok2 := fieldOf(s.info, be.Y)
	if !ok || !ok2 || field != other || x == y {
		return
	}
	key := pairKey{x, y}
	if x.Pos() > y.Pos() {
		key = pairKey{y, x}
	}
	c := s.byPair[key]
	if c == nil {
		c = &comparison{first: be, names: [2]string{x.Name(), y.Name()}, fields: map[string]bool{}}
		s.byPair[key] = c
		s.pairs = append(s.pairs, c)
	}
	c.fields[field] = true
}

// assign records, for each variable of lhs, whether the matching value of rhs
// is a Marshal call. A variable counts as marshaled by one assignment, and as
// assigned otherwise by any other, op-assignments included.
func (s *scan) assign(lhs, rhs []ast.Expr) {
	if len(rhs) == 0 {
		return
	}
	for i, l := range lhs {
		id, isIdent := ast.Unparen(l).(*ast.Ident)
		if !isIdent {
			continue
		}
		// x, err := f() has one value on the right for every variable.
		call, ok := ast.Unparen(rhs[min(i, len(rhs)-1)]).(*ast.CallExpr)
		if ok && isMarshal(s.info, call) {
			s.marshaled[s.info.ObjectOf(id)] = true
		} else {
			s.other[s.info.ObjectOf(id)] = true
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

// fromMarshal reports whether e is a variable declared in fn whose every
// assignment is a Marshal call.
func (s *scan) fromMarshal(fn *ast.FuncDecl, e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	obj := s.info.Uses[id]
	return s.marshaled[obj] && !s.other[obj] && fn.Pos() <= obj.Pos() && obj.Pos() < fn.End()
}

// fieldOf returns the variable and the field name of e when e, through
// parentheses, selects a field directly from a variable: v.F.
func fieldOf(info *types.Info, e ast.Expr) (*types.Var, string, bool) {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return nil, "", false
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil, "", false
	}
	if s, ok := info.Selections[sel]; !ok || s.Kind() != types.FieldVal {
		return nil, "", false
	}
	v, ok := info.Uses[id].(*types.Var)
	return v, sel.Sel.Name, ok
}

// isMarshal reports whether call is encoding/json's Marshal or MarshalIndent.
func isMarshal(info *types.Info, call *ast.CallExpr) bool {
	name := objident.PkgFunc(info, call, "encoding/json")
	return name == "Marshal" || name == "MarshalIndent"
}
