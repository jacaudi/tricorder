package newval

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
)

const (
	gate     = "go1.26"
	maxShown = 80 // the longest initializer a message quotes (Phase 4 design §7.3)
)

// Analyzer reports a variable declared only to take its address where
// new(<value>) is equivalent: a constant initializer at any distance from the
// &x, or a non-constant one whose &x is in the next statement.
var Analyzer = &analysis.Analyzer{
	Name: "newval",
	Doc:  "reports a variable declared only to take its address; use new(expr) (Go 1.26)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-newval",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		if !gover.FileAtLeast(pass, f, gate) {
			continue
		}
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil && !hasLabel(fn.Body) {
				checkFunc(pass, f, fn.Body)
			}
		}
	}
	return nil, nil
}

// hasLabel reports whether body contains a labeled statement (condition 4:
// a backward goto could re-run &x).
func hasLabel(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.LabeledStmt); ok {
			found = true
		}
		return !found
	})
	return found
}

type candidate struct {
	stmt  ast.Stmt // the *ast.AssignStmt or *ast.DeclStmt that declares obj
	value ast.Expr
	obj   types.Object
	uses  []*ast.Ident
}

func checkFunc(pass *analysis.Pass, f *ast.File, body *ast.BlockStmt) {
	cands := candidates(pass, body)
	if len(cands) == 0 {
		return
	}
	parents := recordUses(pass, body, cands)
	for _, c := range cands {
		if len(c.uses) != 1 {
			continue // condition 1: exactly one reference
		}
		anc := parents[c.uses[0]]
		addr, ok := anc[len(anc)-1].(*ast.UnaryExpr)
		if !ok || addr.Op != token.AND {
			continue
		}
		if !sameIteration(anc, c.stmt) || !resolvesSame(pass, c.value, addr.Pos()) {
			continue
		}
		if pass.TypesInfo.Types[c.value].Value == nil && !movable(pass.TypesInfo, anc, c) {
			continue // condition 6: new(<value>) would run at a different time
		}
		report(pass, f, c, addr)
	}
}

// candidates returns the single-variable declarations x := e, var x = e and
// var x T = e in body whose x new(e) could replace, keyed by x.
func candidates(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]*candidate {
	cands := map[types.Object]*candidate{}
	ast.Inspect(body, func(n ast.Node) bool {
		stmt, id, value, typ := singleVar(n)
		if stmt == nil || id.Name == "_" {
			return true
		}
		obj := pass.TypesInfo.Defs[id]
		if obj == nil || !newable(pass.TypesInfo, obj, value, typ) {
			return true // not a new variable, or new(value) is not a *T holding it
		}
		cands[obj] = &candidate{stmt: stmt, value: value, obj: obj}
		return true
	})
	return cands
}

// singleVar matches x := e, var x = e and var x T = e, returning the
// statement, x, e and T (nil when absent). stmt is nil for any other node.
func singleVar(n ast.Node) (stmt ast.Stmt, id *ast.Ident, value, typ ast.Expr) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		if n.Tok == token.DEFINE && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
			if id, ok := n.Lhs[0].(*ast.Ident); ok {
				return n, id, n.Rhs[0], nil
			}
		}
	case *ast.DeclStmt:
		if gd, ok := n.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR && len(gd.Specs) == 1 {
			if vs, ok := gd.Specs[0].(*ast.ValueSpec); ok && len(vs.Names) == 1 && len(vs.Values) == 1 {
				return n, vs.Names[0], vs.Values[0], vs.Type
			}
		}
	}
	return nil, nil, nil, nil
}

// newable reports whether new(value) allocates a variable of obj's type
// holding value. A composite literal is left to &T{...} (an unscheduled
// follow-up, D143). With an explicit type T, only a value of type T that has
// a type of its own (ownType) qualifies: a constant (var x int64 = 5), a
// comparison, a shift or a generic function (var f func(int) = g) would give
// new a different type, or none.
func newable(info *types.Info, obj types.Object, value, typ ast.Expr) bool {
	switch v := ast.Unparen(value).(type) {
	case *ast.CompositeLit:
		return false
	case *ast.UnaryExpr:
		if _, lit := ast.Unparen(v.X).(*ast.CompositeLit); lit && v.Op == token.AND {
			return false
		}
	}
	if typ == nil {
		return true
	}
	return types.Identical(obj.Type(), info.TypeOf(value)) && ownType(info, value)
}

// ownType reports whether e has a type of its own, which it keeps wherever it
// is written: e is not a constant, nil or a generic function left to type
// inference, and through parentheses it is a call, an identifier, a selector,
// an index or instantiation, a dereference, a type assertion or a slice
// expression. The others can take their type from where they are written:
// var x int64 = 1 << n makes the shift an int64, where new(1 << n) does not,
// and new(g) of a generic g does not compile.
func ownType(info *types.Info, e ast.Expr) bool {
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
	if sel, ok := ast.Unparen(e).(*ast.SelectorExpr); ok {
		e = sel.Sel
	}
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	inst, ok := info.Instances[id]
	return ok && inst.TypeArgs.Len() > explicit
}

// recordUses appends each reference to a candidate to its uses and returns
// the ancestor stack of every such reference.
func recordUses(pass *analysis.Pass, body *ast.BlockStmt, cands map[types.Object]*candidate) map[*ast.Ident][]ast.Node {
	var stack []ast.Node
	parents := map[*ast.Ident][]ast.Node{}
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if id, ok := n.(*ast.Ident); ok {
			if c := cands[pass.TypesInfo.Uses[id]]; c != nil {
				c.uses = append(c.uses, id)
				parents[id] = slices.Clone(stack)
			}
		}
		stack = append(stack, n)
		return true
	})
	return parents
}

// declBlock returns the index in anc of the block that lists decl, or -1.
func declBlock(anc []ast.Node, decl ast.Stmt) int {
	start := -1
	for i, n := range anc {
		if b, ok := n.(*ast.BlockStmt); ok && slices.Contains(b.List, decl) {
			start = i
		}
	}
	return start
}

// sameIteration implements condition 2: no loop or closure lies between the
// declaration's block and the &x, so &x runs at most once per declaration.
func sameIteration(anc []ast.Node, decl ast.Stmt) bool {
	start := declBlock(anc, decl)
	if start < 0 {
		return false
	}
	for _, n := range anc[start+1:] {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			return false
		}
	}
	return true
}

// resolvesSame implements conditions 3 and 5: new is the builtin at pos, and
// every identifier in expr resolves to the same object there as at its
// declaration.
func resolvesSame(pass *analysis.Pass, expr ast.Expr, pos token.Pos) bool {
	sc := pass.Pkg.Scope().Innermost(pos)
	if !objident.PredeclaredAt(sc, pos, "new") {
		return false
	}
	ok := true
	ast.Inspect(expr, func(n ast.Node) bool {
		if sel, isSel := n.(*ast.SelectorExpr); isSel {
			ast.Inspect(sel.X, func(m ast.Node) bool { return checkIdent(pass, sc, m, pos, &ok) })
			return false
		}
		return checkIdent(pass, sc, n, pos, &ok)
	})
	return ok
}

func checkIdent(pass *analysis.Pass, sc *types.Scope, n ast.Node, pos token.Pos, ok *bool) bool {
	id, isIdent := n.(*ast.Ident)
	if !isIdent {
		return true
	}
	want := pass.TypesInfo.Uses[id]
	if want == nil {
		return true
	}
	if _, got := sc.LookupParent(id.Name, pos); got != want {
		*ok = false
	}
	return true
}

func report(pass *analysis.Pass, f *ast.File, c *candidate, addr *ast.UnaryExpr) {
	src := nodeText(pass.Fset, c.value)
	shown := src // the message elides a long initializer; a fix keeps it whole
	if utf8.RuneCountInString(src) > maxShown || strings.Contains(src, "\n") {
		shown = "..."
	}
	d := analysis.Diagnostic{
		Pos:     addr.Pos(),
		End:     addr.End(),
		Message: c.obj.Name() + " is declared only to take its address; use new(" + shown + ") (Go 1.26)",
	}
	// Only x := <literal> is fixed: Phase 4 adds no fixes (D132), so a var
	// declaration is reported without one.
	if as, ok := c.stmt.(*ast.AssignStmt); ok && isLiteral(c.value) {
		if start, end, ok := lineRange(pass.Fset, f, as); ok {
			d.SuggestedFixes = []analysis.SuggestedFix{{
				Message: "replace with new(" + src + ")",
				TextEdits: []analysis.TextEdit{
					{Pos: addr.Pos(), End: addr.End(), NewText: []byte("new(" + src + ")")},
					{Pos: start, End: end},
				},
			}}
		}
	}
	pass.Report(d)
}

// isLiteral reports whether e is a basic literal, optionally with unary + or -.
func isLiteral(e ast.Expr) bool {
	if u, ok := e.(*ast.UnaryExpr); ok && (u.Op == token.SUB || u.Op == token.ADD) {
		e = u.X
	}
	_, ok := e.(*ast.BasicLit)
	return ok
}

// lineRange returns the byte range of the whole line(s) holding stmt, when
// stmt is alone on them, so deleting it leaves no blank indented line.
func lineRange(fset *token.FileSet, f *ast.File, stmt ast.Stmt) (start, end token.Pos, ok bool) {
	tf := fset.File(stmt.Pos())
	if tf == nil {
		return token.NoPos, token.NoPos, false
	}
	first := tf.Line(stmt.Pos())
	last := tf.Line(stmt.End())
	if last >= tf.LineCount() || !aloneOnLines(tf, f, stmt) {
		return token.NoPos, token.NoPos, false
	}
	start = tf.LineStart(first)
	end = tf.LineStart(last + 1)
	for _, n := range f.Comments {
		if n.Pos() < end && n.End() > start {
			return token.NoPos, token.NoPos, false // keep comments touching the line(s)
		}
		if tf.Line(n.End()) == first-1 {
			return token.NoPos, token.NoPos, false // keep a comment documenting the line above
		}
	}
	return start, end, true
}

// aloneOnLines reports whether stmt shares none of its lines with a sibling
// statement or with its block's braces, so deleting those lines removes only stmt.
func aloneOnLines(tf *token.File, f *ast.File, stmt ast.Stmt) bool {
	var block *ast.BlockStmt
	ast.Inspect(f, func(n ast.Node) bool {
		if b, ok := n.(*ast.BlockStmt); ok && slices.Contains(b.List, stmt) {
			block = b
		}
		return block == nil
	})
	if block == nil {
		return false
	}
	first, last := tf.Line(stmt.Pos()), tf.Line(stmt.End())
	if tf.Line(block.Lbrace) == first || tf.Line(block.Rbrace) == last {
		return false
	}
	i := slices.Index(block.List, stmt)
	if i > 0 && tf.Line(block.List[i-1].End()) == first {
		return false
	}
	return i+1 == len(block.List) || tf.Line(block.List[i+1].Pos()) != last
}

func nodeText(fset *token.FileSet, n ast.Node) string {
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, n); err != nil {
		return "expr"
	}
	return buf.String()
}

// movable implements condition 6 (Phase 4 design §7.3, D143) for a
// non-constant initializer, which new(<value>) evaluates at the &x rather
// than at the declaration. The spec orders calls and receives but leaves
// variable reads unordered against them, so only provable cases pass:
//
//   - (a) the &x is in S2, the statement right after the declaration, which
//     is an expression statement, a return, an = or := assignment to plain
//     identifiers, or a var declaration;
//   - (b) S2 reaches the &x only through call arguments, composite-literal
//     elements, key-value values, &T{} and parentheses;
//   - (c) a call-free initializer allows variable reads elsewhere in S2, but
//     no other call or receive;
//   - (d) an initializer with a call or receive allows only constants, types,
//     nil and package-level functions elsewhere in S2. A call on the path is
//     off the path itself, so its callee must be one of those too: a method
//     call reads its receiver, a function variable is a read.
//
// No call on the path may be a builtin: unsafe.Sizeof(new(*p)) never
// evaluates *p, so it would drop the nil-pointer panic of x := *p (probed).
// anc is the ancestor stack of the use of x, ending at the &x.
func movable(info *types.Info, anc []ast.Node, c *candidate) bool {
	start := declBlock(anc, c.stmt)
	block, ok := anc[start].(*ast.BlockStmt) // sameIteration found it
	if !ok {
		return false
	}
	i := slices.Index(block.List, c.stmt)
	if i+1 == len(block.List) || anc[start+1] != ast.Node(block.List[i+1]) {
		return false // (a): not the next statement
	}
	path := anc[start+1:]
	pure := callFree(info, c.value)
	onPath := map[ast.Node]bool{}
	notRead := map[ast.Node]bool{} // assignment targets and struct field keys
	for k := range len(path) - 1 {
		if !step(info, path[k], path[k+1], notRead) {
			return false // (a) or (b)
		}
		onPath[path[k]] = true
	}
	addr := path[len(path)-1]
	ast.Inspect(path[0], func(n ast.Node) bool {
		switch {
		case !ok || n == nil || n == addr || notRead[n]:
			return false
		case onPath[n]:
			return true
		}
		if pure {
			ok = callFree(info, n) // (c)
		} else {
			ok = inert(info, n) // (d)
		}
		return false // n roots a subtree off the path, judged whole
	})
	return ok
}

// step reports whether parent evaluates child, which leads to the &x,
// unconditionally and as one of the operand kinds (a) and (b) allow. It
// records the names in parent that are written, not read, in notRead.
func step(info *types.Info, parent, child ast.Node, notRead map[ast.Node]bool) bool {
	switch p := parent.(type) {
	case *ast.ExprStmt, *ast.ReturnStmt, *ast.ParenExpr, *ast.DeclStmt, *ast.GenDecl, *ast.ValueSpec, *ast.CompositeLit:
		// A type holding &x (an array length) fails the next step, and a
		// const declaration can hold &x only in a builtin call, rejected below.
		return true
	case *ast.AssignStmt:
		if p.Tok != token.DEFINE && p.Tok != token.ASSIGN {
			return false
		}
		for _, lhs := range p.Lhs {
			if _, ok := lhs.(*ast.Ident); !ok {
				return false // an index or indirection target is evaluated first
			}
			notRead[lhs] = true
		}
		return true
	case *ast.CallExpr:
		_, builtin := typeutil.Callee(info, p).(*types.Builtin)
		isArg := slices.ContainsFunc(p.Args, func(e ast.Expr) bool { return ast.Node(e) == child })
		return isArg && !builtin
	case *ast.KeyValueExpr:
		if fieldKey(info, p) {
			notRead[p.Key] = true
		}
		return child == ast.Node(p.Value)
	case *ast.UnaryExpr:
		return p.Op == token.AND // &T{...}: any other operand of & fails the next step
	}
	return false
}

// fieldKey reports whether kv's key names a struct field, which reads nothing.
func fieldKey(info *types.Info, kv *ast.KeyValueExpr) bool {
	id, ok := kv.Key.(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := info.Uses[id].(*types.Var)
	return ok && v.IsField()
}

// callFree reports whether n runs no call, receive or function literal, other
// than conversions and the builtins len and cap: it only reads variables.
func callFree(info *types.Info, n ast.Node) bool {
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

// inert reports whether n reads no variable, runs no call or receive, and
// cannot panic: it is built from constants, types, nil, package-level
// functions, explicit instantiations and conversions.
func inert(info *types.Info, n ast.Node) bool {
	ok := true
	ast.Inspect(n, func(m ast.Node) bool {
		if !ok {
			return false
		}
		if e, isExpr := m.(ast.Expr); isExpr {
			if tv := info.Types[e]; tv.Value != nil || tv.IsType() || tv.IsNil() {
				return false
			}
		}
		if kv, isKV := m.(*ast.KeyValueExpr); isKV && fieldKey(info, kv) {
			ok = inert(info, kv.Value)
			return false
		}
		ok = !effectful(info, m)
		return ok
	})
	return ok
}

// effectful reports whether evaluating m itself, not its operands, reads a
// variable, runs a call or receive, or may panic.
func effectful(info *types.Info, m ast.Node) bool {
	switch m := m.(type) {
	case *ast.FuncLit, *ast.StarExpr, *ast.SliceExpr, *ast.TypeAssertExpr:
		return true // a StarExpr that denotes a type never gets here; the others may panic or run code
	case *ast.UnaryExpr:
		return m.Op == token.ARROW // a receive runs before e's calls and may block
	case *ast.IndexExpr:
		return !instantiation(info, m.X)
	case *ast.CallExpr:
		return !info.Types[m.Fun].IsType()
	case *ast.Ident:
		if info.Defs[m] != nil {
			return false
		}
		switch info.Uses[m].(type) {
		case *types.Func, *types.PkgName:
			return false
		}
		return true // a variable read
	}
	return false
}

// instantiation reports whether x, the operand of an index expression, names
// a generic function, so the index expression instantiates it.
func instantiation(info *types.Info, x ast.Expr) bool {
	if sel, ok := ast.Unparen(x).(*ast.SelectorExpr); ok {
		x = sel.Sel
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	_, ok = info.Instances[id]
	return ok
}
