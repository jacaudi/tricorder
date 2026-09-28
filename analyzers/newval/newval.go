package newval

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/gover"
	"github.com/jacaudi/tricorder/internal/scope"
)

const gate = "go1.26"

// Analyzer reports x := <constant>; ... &x where new(<constant>) is equivalent.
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
	stmt *ast.AssignStmt
	obj  types.Object
	uses []*ast.Ident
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
		if !sameIteration(anc, c.stmt) || !resolvesSame(pass, c.stmt.Rhs[0], addr.Pos()) {
			continue
		}
		report(pass, f, c, addr)
	}
}

// candidates returns x := <constant> declarations in body, keyed by x.
func candidates(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]*candidate {
	cands := map[types.Object]*candidate{}
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		id, ok := as.Lhs[0].(*ast.Ident)
		if !ok || id.Name == "_" {
			return true
		}
		obj := pass.TypesInfo.Defs[id]
		if obj == nil || pass.TypesInfo.Types[as.Rhs[0]].Value == nil {
			return true // not a new variable, or not a compile-time constant
		}
		cands[obj] = &candidate{stmt: as, obj: obj}
		return true
	})
	return cands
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

// sameIteration implements condition 2: no loop or closure lies between the
// declaration's block and the &x, so &x runs at most once per declaration.
func sameIteration(anc []ast.Node, decl *ast.AssignStmt) bool {
	start := -1
	for i, n := range anc {
		if b, ok := n.(*ast.BlockStmt); ok && slices.Contains(b.List, ast.Stmt(decl)) {
			start = i
		}
	}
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
	if sc == nil {
		return false
	}
	if _, obj := sc.LookupParent("new", pos); obj != types.Universe.Lookup("new") {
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
	src := nodeText(pass.Fset, c.stmt.Rhs[0])
	d := analysis.Diagnostic{
		Pos:     addr.Pos(),
		End:     addr.End(),
		Message: c.obj.Name() + " is declared only to take its address; use new(" + src + ") (Go 1.26)",
	}
	if isLiteral(c.stmt.Rhs[0]) {
		if start, end, ok := lineRange(pass.Fset, f, c.stmt); ok {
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
