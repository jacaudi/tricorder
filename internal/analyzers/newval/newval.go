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

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/stmtident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

const (
	gate     = "go1.26"
	maxShown = 80 // the longest initializer a message quotes (Phase 4 design §7.3)
)

// Analyzer reports a variable declared only to take its address where a
// pointer expression is equivalent: new(<value>) for a constant initializer at
// any distance from the &x, or a non-constant one whose &x is in the next
// statement; &T{...} for a composite literal under the same conditions; new(T)
// for var x T.
var Analyzer = &analysis.Analyzer{
	Name: "newval",
	Doc: `reports a variable declared only to take its address; use new(expr), &T{...} or new(T)

Suggest new(expr) for a variable declared only to take its address: x :=
<constant> or var x = <constant> at any distance, or a non-constant
initializer whose &x is in the next statement (Go 1.26; fix for basic literals
in := only). Suggest &T{...} for x := T{...} under the same conditions, and
new(T) for var x T at any distance, at any Go version (no fix), unless T is a
slice, map or chan: initstyle reports new of one, and var x T with &x is the
form it accepts, as in json.Unmarshal(b, &v).

(Go 1.26 for new(expr))`,
	URL: rulesurl.TR("newval"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		modern := gover.FileAtLeast(pass, f, gate)
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil && !stmtident.HasGoto(fn.Body) {
				checkFunc(pass, f, fn.Body, modern)
			}
		}
	}
	return nil, nil
}

// form is the rewrite a declaration gets. Only formNew needs Go 1.26: &T{...}
// and new(T) have always compiled.
type form int

const (
	formNew  form = iota // x := <expr> or var x = <expr>: new(<expr>)
	formLit              // x := T{...}: &T{...} (Effective Go: composite literals)
	formZero             // var x T: new(T) (Google style: declaring variables with zero values)
)

func (f form) String() string {
	return [...]string{formNew: "new(expr)", formLit: "&T{...}", formZero: "new(T)"}[f]
}

// advice is the rewrite of f, with shown standing for the initializer (or the
// type, for formZero), and the source that recommends it.
func (f form) advice(shown string) string {
	switch f {
	case formNew:
		return "new(" + shown + ") (Go 1.26)"
	case formLit:
		return "&" + shown + " (Effective Go: composite literals)"
	case formZero:
		return "new(" + shown + ") (Google style: declaring variables with zero values)"
	}
	return shown // unreachable: the cases cover every form
}

type candidate struct {
	stmt ast.Stmt // the *ast.AssignStmt or *ast.DeclStmt that declares obj
	form form
	expr ast.Expr // the initializer; for formZero, the type T
	obj  types.Object
	uses []*ast.Ident
}

func checkFunc(pass *analysis.Pass, f *ast.File, body *ast.BlockStmt, modern bool) {
	cands := candidates(pass, body, modern)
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
		// &T{...} does not use new, so condition 3 does not bar it.
		if !sameIteration(anc, c.stmt) || !resolvesSame(pass, c.expr, addr.Pos(), c.form != formLit) {
			continue
		}
		if c.moves(pass.TypesInfo) && !movable(pass.TypesInfo, anc, c) {
			continue // condition 6: the rewrite would run at a different time
		}
		report(pass, f, c, addr)
	}
}

// moves reports whether the rewrite evaluates the initializer at the &x rather
// than at the declaration, in a way condition 6 must judge: a constant, a
// literal of constants and a zero value have no evaluation order.
func (c *candidate) moves(info *types.Info) bool {
	switch c.form {
	case formNew:
		return info.Types[c.expr].Value == nil
	case formLit:
		return !fixed(info, c.expr)
	case formZero:
		return false
	}
	return false // unreachable: the cases cover every form
}

// fixed reports whether e is a constant, nil or a composite literal of fixed
// elements, so evaluating it reads no variable and runs no call. A struct
// field key reads nothing; a map or array key is an element.
func fixed(info *types.Info, e ast.Expr) bool {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		tv := info.Types[e]
		return tv.Value != nil || tv.IsNil()
	}
	for _, elt := range lit.Elts {
		if kv, isKV := elt.(*ast.KeyValueExpr); isKV {
			if !fieldKey(info, kv) && !fixed(info, kv.Key) {
				return false
			}
			elt = kv.Value
		}
		if !fixed(info, elt) {
			return false
		}
	}
	return true
}

// candidates returns the single-variable declarations x := e, var x = e,
// var x T = e and var x T in body that a pointer expression could replace,
// keyed by x. formNew candidates are left out below Go 1.26 (modern false).
func candidates(pass *analysis.Pass, body *ast.BlockStmt, modern bool) map[types.Object]*candidate {
	cands := map[types.Object]*candidate{}
	ast.Inspect(body, func(n ast.Node) bool {
		stmt, id, value, typ := singleVar(n)
		if stmt == nil || id.Name == "_" {
			return true
		}
		obj := pass.TypesInfo.Defs[id]
		if obj == nil {
			return true // not a new variable
		}
		f, ok := classify(pass.TypesInfo, obj, value, typ)
		if !ok || (f == formNew && !modern) {
			return true // no pointer expression holds the same variable
		}
		expr := value
		if f == formZero {
			expr = typ
		}
		cands[obj] = &candidate{stmt: stmt, form: f, expr: expr, obj: obj}
		return true
	})
	return cands
}

// singleVar matches x := e, var x = e, var x T = e and var x T, returning the
// statement, x, e (nil for var x T) and T (nil when absent). def is nil for
// any other node.
func singleVar(n ast.Node) (def ast.Stmt, id *ast.Ident, value, typ ast.Expr) {
	switch n := n.(type) {
	case *ast.AssignStmt:
		if n.Tok == token.DEFINE && len(n.Lhs) == 1 && len(n.Rhs) == 1 {
			if id, ok := n.Lhs[0].(*ast.Ident); ok {
				return n, id, n.Rhs[0], nil
			}
		}
	case *ast.DeclStmt:
		if gd, ok := n.Decl.(*ast.GenDecl); ok && gd.Tok == token.VAR && len(gd.Specs) == 1 {
			if vs, ok := gd.Specs[0].(*ast.ValueSpec); ok && len(vs.Names) == 1 && len(vs.Values) <= 1 {
				if len(vs.Values) == 1 {
					value = vs.Values[0]
				}
				return n, vs.Names[0], value, vs.Type
			}
		}
	}
	return nil, nil, nil, nil
}

// classify returns the rewrite that allocates a variable of obj's type holding
// value, and false when there is none. A value-less declaration is formZero,
// unless T is a slice, map or chan: initstyle reports new of one, and accepts
// var x T with &x (commit bf2c1f0). A composite literal is formLit;
// x := &T{...} is already a pointer and gets none. With an explicit type T,
// only a value of type T qualifies; for formNew it must also have a type of
// its own (exprident.OwnType): a constant (var x int64 = 5), a comparison, a
// shift or a generic function (var f func(int) = g) would give new a
// different type, or none.
func classify(info *types.Info, obj types.Object, value, typ ast.Expr) (form, bool) {
	if value == nil {
		return formZero, typeident.MakeKind(obj.Type()) == ""
	}
	switch v := ast.Unparen(value).(type) {
	case *ast.CompositeLit:
		return formLit, typ == nil || types.Identical(obj.Type(), info.TypeOf(value))
	case *ast.UnaryExpr:
		if _, lit := ast.Unparen(v.X).(*ast.CompositeLit); lit && v.Op == token.AND {
			return formNew, false
		}
	}
	if typ == nil {
		return formNew, true
	}
	return formNew, types.Identical(obj.Type(), info.TypeOf(value)) && exprident.OwnType(info, value)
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

// declBlock returns the index in anc of the block or clause that lists decl, or -1.
func declBlock(anc []ast.Node, decl ast.Stmt) int {
	start := -1
	for i, n := range anc {
		if list, ok := stmtident.Body(n); ok && slices.Contains(list, decl) {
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

// resolvesSame implements conditions 3 and 5: new is the builtin at pos (when
// usesNew; &T{...} does not use it), and every identifier in expr resolves to
// the same object there as at its declaration.
func resolvesSame(pass *analysis.Pass, expr ast.Expr, pos token.Pos, usesNew bool) bool {
	sc := pass.Pkg.Scope().Innermost(pos)
	if usesNew && !objident.PredeclaredAt(sc, pos, "new") {
		return false
	}
	ok := true
	var walk func(ast.Node) bool
	walk = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			ast.Inspect(n.X, func(m ast.Node) bool { return checkIdent(pass, sc, m, pos, &ok) })
			return false
		case *ast.KeyValueExpr:
			if fieldKey(pass.TypesInfo, n) { // the key names a field, not a variable in scope
				ast.Inspect(n.Value, walk)
				return false
			}
		}
		return checkIdent(pass, sc, n, pos, &ok)
	}
	ast.Inspect(expr, walk)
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
	src := nodeText(pass.Fset, c.expr)
	shown := src // the message elides a long initializer; a fix keeps it whole
	if utf8.RuneCountInString(src) > maxShown || strings.Contains(src, "\n") {
		shown = "..."
	}
	d := analysis.Diagnostic{
		Pos:     addr.Pos(),
		End:     addr.End(),
		Message: c.obj.Name() + " is declared only to take its address; use " + c.form.advice(shown),
	}
	// Only x := <literal> is fixed: Phase 4 adds no fixes (D132), so a var
	// declaration is reported without one.
	if as, ok := c.stmt.(*ast.AssignStmt); ok && isLiteral(c.expr) {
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
// statement or with the brace or colon that opens its list, so deleting those
// lines removes only stmt.
func aloneOnLines(tf *token.File, f *ast.File, stmt ast.Stmt) bool {
	var holder ast.Node
	var list []ast.Stmt
	ast.Inspect(f, func(n ast.Node) bool {
		if l, ok := stmtident.Body(n); ok && slices.Contains(l, stmt) {
			holder, list = n, l
		}
		return holder == nil
	})
	first, last := tf.Line(stmt.Pos()), tf.Line(stmt.End())
	switch h := holder.(type) {
	case *ast.BlockStmt:
		if tf.Line(h.Lbrace) == first || tf.Line(h.Rbrace) == last {
			return false
		}
	case *ast.CaseClause: // a clause has no closing token: the &x after stmt keeps it from the clause's end
		if tf.Line(h.Colon) == first {
			return false
		}
	case *ast.CommClause:
		if tf.Line(h.Colon) == first {
			return false
		}
	default:
		return false
	}
	i := slices.Index(list, stmt)
	if i > 0 && tf.Line(list[i-1].End()) == first {
		return false
	}
	return i+1 == len(list) || tf.Line(list[i+1].Pos()) != last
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
	list, ok := stmtident.Body(anc[start]) // sameIteration found it
	if !ok {
		return false
	}
	i := slices.Index(list, c.stmt)
	if i+1 == len(list) || anc[start+1] != ast.Node(list[i+1]) {
		return false // (a): not the next statement
	}
	path := anc[start+1:]
	pure := exprident.CallFree(info, c.expr)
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
			ok = exprident.CallFree(info, n) // (c)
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
		_, inst := exprident.Instance(info, m.X)
		return !inst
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
