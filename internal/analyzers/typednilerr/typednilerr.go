package typednilerr

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a concrete error value that may be nil converted to error,
// and an exported function whose last result is a concrete error type.
var Analyzer = &analysis.Analyzer{
	Name: "typednilerr",
	Doc: `reports a concrete error value that may be nil converted to error, and an exported function that returns a concrete error type

Concrete error value that may be nil (a pointer, map, slice, channel or
function type implementing error) returned, assigned or passed as error;
exported function, or exported method of an exported type, whose last result
is a concrete error type (no auto-fix). Not reported: a value that is &T{…},
new(T), a call of a function that never returns nil for that result (an object
fact, so it crosses packages), or a local, or an unexported package-level
variable, whose every assignment in the function (for a package-level
variable, in the package) is one of those and whose address is not taken (var
p *T assigns nil); an identifier inside if x != nil { … } not reassigned there
before the use; a value assigned to _, as in var _ error = (*T)(nil)

(Google style: returning errors)`,
	URL:       rulesurl.TR("typednilerr"),
	Run:       run,
	FactTypes: []analysis.Fact{new(nonNil)},
}

// nonNil is the object fact on a function that names, by index, each result
// of a nillable concrete error type for which every return statement yields a
// provably non-nil value (design §6.1). Results is exported so the fact
// encodes for the packages that import this one.
type nonNil struct {
	Results []int
}

func (*nonNil) AFact() {}

// String prints the fact as nonNil[0] or nonNil[0 1], for analysistest.
func (n *nonNil) String() string { return fmt.Sprintf("nonNil%v", n.Results) }

type checker struct {
	pass  *analysis.Pass
	facts map[*types.Func][]int // the nonNil results of this package's functions
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, facts: map[*types.Func][]int{}}
	c.solve()
	for fn, results := range c.facts {
		pass.ExportObjectFact(fn, &nonNil{Results: results})
	}
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			c.declaration(decl)
			c.conversions(decl)
		}
	}
	return nil, nil
}

// solve computes the facts of the package's functions over every file,
// generated files included, to the least fixed point: it starts from no facts
// and repeats until no function gains a result, so a call that recurses
// proves nothing.
func (c *checker) solve() {
	var funcs []*ast.FuncDecl
	for _, f := range c.pass.Files {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
				funcs = append(funcs, fd)
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, fd := range funcs {
			fn, ok := c.pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			// A result once proven stays proven, so a longer list is a change.
			if results := c.results(fd, fn); len(results) > len(c.facts[fn]) {
				c.facts[fn] = results
				changed = true
			}
		}
	}
}

// results returns the indices of fn's results of a nillable concrete error
// type for which every return statement in fd's body, nested function
// literals excluded, yields a provably non-nil value. A bare return proves
// nothing; a body with no return statement never returns nil.
func (c *checker) results(fd *ast.FuncDecl, fn *types.Func) []int {
	var returns []*ast.ReturnStmt
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if ret, ok := n.(*ast.ReturnStmt); ok {
			returns = append(returns, ret)
		}
		_, lit := n.(*ast.FuncLit)
		return !lit
	})
	sig := fn.Signature().Results()
	var proven []int
	for i := range sig.Len() {
		if !nillableError(sig.At(i).Type()) {
			continue
		}
		mayBeNil := slices.ContainsFunc(returns, func(ret *ast.ReturnStmt) bool {
			x, idx := operand(ret.Results, sig.Len(), i)
			return !c.nonNil(fd, x, idx, nil)
		})
		if !mayBeNil {
			proven = append(proven, i)
		}
	}
	return proven
}

// nonNil reports whether x, or its idx-th value when x has several, is
// provably non-nil: &T{…}, new(T), a call whose callee carries the nonNil fact
// for that result, or a variable whose every assignment is one of those and
// whose address is not taken: a local variable of root, or an unexported
// package-level variable of this package. A nil x (a bare return, or an
// assignment with no value of its own) proves nothing. seen holds the
// variables being decided, so a cycle of assignments proves nothing.
func (c *checker) nonNil(root ast.Node, x ast.Expr, idx int, seen []*types.Var) bool {
	info := c.pass.TypesInfo
	switch x := ast.Unparen(x).(type) {
	case *ast.UnaryExpr:
		_, lit := ast.Unparen(x.X).(*ast.CompositeLit)
		return x.Op == token.AND && lit
	case *ast.CallExpr:
		if objident.Builtin(info, x, "new") {
			return true
		}
		fn := typeutil.StaticCallee(info, x)
		return fn != nil && slices.Contains(c.resultsOf(fn), idx)
	case *ast.Ident:
		v, ok := info.Uses[x].(*types.Var)
		if !ok || slices.Contains(seen, v) {
			return false
		}
		values, ok := c.assignments(root, v)
		return ok && !slices.ContainsFunc(values, func(a value) bool {
			return !c.nonNil(a.root, a.expr, a.idx, append(seen, v))
		})
	}
	return false
}

// resultsOf returns the nonNil results of fn: this package's from the fixed
// point so far, another package's from its exported fact.
func (c *checker) resultsOf(fn *types.Func) []int {
	if fn.Pkg() == c.pass.Pkg {
		return c.facts[fn]
	}
	var fact nonNil
	if c.pass.ImportObjectFact(fn, &fact) {
		return fact.Results
	}
	return nil
}

// value is an expression assigned to a variable, or its idx-th value when the
// expression has several (a multi-value call or a comma-ok form), with the
// top-level declaration it appears in, which holds the locals it may name.
type value struct {
	expr ast.Expr
	idx  int
	root ast.Node
}

// assignments returns every value assigned to the variable v, nested function
// literals included: by root, for a local variable of root, or by any
// declaration in the package's files, for an unexported package-level
// variable of this package. An assignment with no value of its own (a
// declaration without one, which assigns nil, a range clause or an
// op-assignment) records a nil expression, which proves nothing. It reports
// false when v is neither (a parameter, a named result, a type switch's
// symbol, or an exported or imported package-level variable, which another
// package may assign), and when the walked code takes v's address, since a
// write through the pointer is an assignment this walk cannot see.
func (c *checker) assignments(root ast.Node, v *types.Var) ([]value, bool) {
	a := &assigner{info: c.pass.TypesInfo, v: v}
	switch {
	case v.Parent() != c.pass.Pkg.Scope():
		a.walk(root)
	case !v.Exported():
		for _, f := range c.pass.Files {
			for _, decl := range f.Decls {
				a.walk(decl)
			}
		}
	}
	return a.values, a.declared && !a.addressed
}

// assigner records the values the walked code assigns to v, whether it
// declares v, and whether it takes v's address.
type assigner struct {
	info      *types.Info
	v         *types.Var
	root      ast.Node // the top-level declaration being walked
	values    []value
	declared  bool
	addressed bool
}

func (a *assigner) walk(root ast.Node) {
	a.root = root
	ast.Inspect(root, a.visit)
}

func (a *assigner) visit(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.AssignStmt:
		plain := n.Tok == token.ASSIGN || n.Tok == token.DEFINE
		for i, lhs := range n.Lhs {
			if plain {
				a.assign(lhs, n.Rhs, len(n.Lhs), i)
			} else {
				a.assign(lhs, nil, len(n.Lhs), i)
			}
		}
	case *ast.ValueSpec:
		for i, name := range n.Names {
			a.assign(name, n.Values, len(n.Names), i)
		}
	case *ast.RangeStmt:
		a.assign(n.Key, nil, 1, 0)
		a.assign(n.Value, nil, 1, 0)
	}
	if x := exprident.AddressOf(a.info, n); x != nil && a.is(x) {
		a.addressed = true
	}
	return !a.addressed
}

// assign records the i-th of n values when lhs denotes v, noting when lhs
// also declares v. lhs may be nil: a range clause can omit its key or value.
func (a *assigner) assign(lhs ast.Expr, values []ast.Expr, n, i int) {
	if !a.is(lhs) {
		return
	}
	id, _ := ast.Unparen(lhs).(*ast.Ident)
	a.declared = a.declared || a.info.Defs[id] == a.v
	x, idx := operand(values, n, i)
	a.values = append(a.values, value{x, idx, a.root})
}

// is reports whether e, through parentheses, is an identifier denoting v.
func (a *assigner) is(e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && a.info.ObjectOf(id) == a.v
}

// operand returns the expression that yields the i-th of n values, and that
// value's index within it: values[i] when each value has its own expression,
// or the i-th value of a lone multi-value expression. It returns nil when
// values is empty: a bare return, or a declaration without a value.
func operand(values []ast.Expr, n, i int) (ast.Expr, int) {
	switch len(values) {
	case n:
		return values[i], 0
	case 1:
		return values[0], i
	}
	return nil, 0
}

// declaration reports an exported function, or an exported method of an
// exported type, whose last result is a concrete type implementing error.
func (c *checker) declaration(decl ast.Decl) {
	fd, ok := decl.(*ast.FuncDecl)
	if !ok || !fd.Name.IsExported() {
		return
	}
	fn, ok := c.pass.TypesInfo.Defs[fd.Name].(*types.Func)
	if !ok {
		return
	}
	sig := fn.Signature()
	if sig.Results().Len() == 0 || sig.Recv() != nil && !exportedType(sig.Recv().Type()) {
		return
	}
	last := sig.Results().At(sig.Results().Len() - 1).Type()
	if types.IsInterface(last) || !typeident.ImplementsError(last) {
		return
	}
	fields := fd.Type.Results.List
	pos := fields[len(fields)-1].Type.Pos()
	name := types.TypeString(last, types.RelativeTo(c.pass.Pkg))
	if !typeident.Nillable(last) {
		// A value type has no nil, so only the interface advice applies.
		c.pass.Reportf(pos, "%s returns the concrete error type %s; return error (Google style: returning errors)", fd.Name.Name, name)
		return
	}
	c.pass.Reportf(pos, "%s returns the concrete error type %s; return error, so a nil %s can never become a non-nil error (Google style: returning errors)", fd.Name.Name, name, name)
}

// exportedType reports whether t, or the type t points to, is an exported
// named type.
func exportedType(t types.Type) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Exported()
}

// conversions reports each value in decl of a nillable concrete error type
// that may be nil and flows into a destination of type error: a result, an
// assigned or declared variable, or a parameter.
func (c *checker) conversions(decl ast.Decl) {
	info := c.pass.TypesInfo
	var stack []ast.Node
	ast.Inspect(decl, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		switch n := n.(type) {
		case *ast.ReturnStmt:
			results := enclosingResults(info, stack)
			for i := range results.Len() {
				x, idx := operand(n.Results, results.Len(), i)
				c.convert(decl, stack, results.At(i).Type(), x, idx)
			}
		case *ast.AssignStmt:
			if n.Tok == token.ASSIGN || n.Tok == token.DEFINE {
				for i, lhs := range n.Lhs {
					x, idx := operand(n.Rhs, len(n.Lhs), i)
					c.convert(decl, stack, dest(info, lhs), x, idx)
				}
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				x, idx := operand(n.Values, len(n.Names), i)
				c.convert(decl, stack, dest(info, name), x, idx)
			}
		case *ast.CallExpr:
			c.arguments(decl, stack, n)
		}
		stack = append(stack, n)
		return true
	})
}

// enclosingResults returns the results of the innermost function in stack.
func enclosingResults(info *types.Info, stack []ast.Node) *types.Tuple {
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit:
			if sig, ok := info.TypeOf(n).(*types.Signature); ok {
				return sig.Results()
			}
			return nil
		case *ast.FuncDecl:
			if fn, ok := info.Defs[n.Name].(*types.Func); ok {
				return fn.Signature().Results()
			}
			return nil
		}
	}
	return nil
}

// dest returns the type of the variable lhs denotes, or nil for the blank
// identifier, whose value nothing observes (var _ error = (*T)(nil) is the
// interface-satisfaction idiom).
func dest(info *types.Info, lhs ast.Expr) types.Type {
	if id, ok := lhs.(*ast.Ident); ok && id.Name == "_" {
		return nil
	}
	return info.TypeOf(lhs)
}

// arguments checks each argument of call against the parameter that receives
// it. A conversion has no parameters, and a slice spread with ... into a
// variadic parameter converts no element.
func (c *checker) arguments(root ast.Node, stack []ast.Node, call *ast.CallExpr) {
	info := c.pass.TypesInfo
	if info.Types[call.Fun].IsType() {
		return
	}
	sig, ok := info.TypeOf(call.Fun).Underlying().(*types.Signature)
	if !ok {
		return
	}
	n := len(call.Args)
	if n == 1 {
		if tuple, ok := info.TypeOf(call.Args[0]).(*types.Tuple); ok {
			n = tuple.Len()
		}
	}
	for i := range n {
		x, idx := operand(call.Args, n, i)
		c.convert(root, stack, param(sig, i, call.Ellipsis.IsValid()), x, idx)
	}
}

// param returns the type of the parameter that receives argument i: the
// element type of a variadic parameter, unless the call spreads a slice.
func param(sig *types.Signature, i int, spread bool) types.Type {
	params := sig.Params()
	last := params.Len() - 1
	if !sig.Variadic() || i < last {
		if i > last {
			return nil
		}
		return params.At(i).Type()
	}
	t := params.At(last).Type()
	if slice, ok := t.Underlying().(*types.Slice); ok && !spread {
		return slice.Elem()
	}
	return t
}

// convert reports x, or its idx-th value, when dst is error and the value has
// a nillable concrete error type, may be nil, and is not guarded by x != nil.
func (c *checker) convert(root ast.Node, stack []ast.Node, dst types.Type, x ast.Expr, idx int) {
	info := c.pass.TypesInfo
	if x == nil || dst == nil || !typeident.IsError(dst) {
		return
	}
	t := info.TypeOf(x)
	if tuple, ok := t.(*types.Tuple); ok {
		t = tuple.At(idx).Type()
	}
	if t == nil || !nillableError(t) || c.nonNil(root, x, idx, nil) || guarded(info, stack, x) {
		return
	}
	name := types.TypeString(t, types.RelativeTo(c.pass.Pkg))
	c.pass.Reportf(x.Pos(), "%s has concrete type %s and may be nil; a nil %s stored in an error is a non-nil error, so err != nil is true; return a literal nil on the no-error path (Google style: returning errors)", exprident.Print(x), name, name)
}

// nillableError reports whether t is a concrete error type with a nil value:
// a pointer, map, slice, channel or function type implementing error.
func nillableError(t types.Type) bool {
	return typeident.Nillable(t) && typeident.ImplementsError(t)
}

// guarded reports whether x is an identifier inside the body of an if
// statement in stack whose condition is x != nil, alone or as an operand of
// &&, with no assignment to x in that body before x.
func guarded(info *types.Info, stack []ast.Node, x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	v := info.Uses[id]
	if v == nil {
		return false
	}
	for i := range len(stack) - 1 {
		s, ok := stack[i].(*ast.IfStmt)
		if ok && stack[i+1] == ast.Node(s.Body) && checksNonNil(info, s.Cond, v) && !assignedBefore(info, s.Body, v, x.Pos()) {
			return true
		}
	}
	return false
}

// checksNonNil reports whether cond is v != nil (or nil != v), alone or as an
// operand of &&.
func checksNonNil(info *types.Info, cond ast.Expr, v types.Object) bool {
	b, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return false
	}
	if b.Op == token.LAND {
		return checksNonNil(info, b.X, v) || checksNonNil(info, b.Y, v)
	}
	isNil := func(e ast.Expr) bool { return objident.Predeclared(info, ast.Unparen(e), "nil") }
	return b.Op == token.NEQ && (stmtident.IsVar(info, b.X, v) && isNil(b.Y) || isNil(b.X) && stmtident.IsVar(info, b.Y, v))
}

// assignedBefore reports whether body assigns v in a statement that starts
// before pos.
func assignedBefore(info *types.Info, body *ast.BlockStmt, v types.Object, pos token.Pos) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if ok && as.Pos() < pos && slices.ContainsFunc(as.Lhs, func(lhs ast.Expr) bool { return stmtident.IsVar(info, lhs, v) }) {
			found = true
		}
		return !found
	})
	return found
}
