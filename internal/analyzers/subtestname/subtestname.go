package subtestname

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports a subtest name with a space, a slash or a non-printing
// character.
var Analyzer = &analysis.Analyzer{
	Name: "subtestname",
	Doc: `reports a t.Run or b.Run subtest name with a space, a slash or a non-printing character

Call of Run on a testing.T or testing.B whose name argument is a constant
string, or tt.<field> where tt is the row variable of a table-driven test and
the field is a constant string in a row, or the key variable of a map table
whose row keys are constant strings; the table is a slice, array or map
literal of struct rows, written in the range expression or held in a local
variable with no other value; a name containing a space, a slash or a rune
that is not printable (unicode.IsPrint) → one diagnostic per such string, at
the constant, naming the first of space, slash, non-printing character that it
contains, once per named constant; checks _test.go files only. A copy of the
row variable (tt := tt) is not resolved: names read through it are not
checked; modernize forvar (GS-76) removes such copies. The test runner prints spaces as underscores, so write the
underscores.

Fix, the one documented exception to D154 (commit a03a82e): when the reported name
is a string literal with spaces and no slash or non-printing character, each
space becomes _ in the literal's own quoting, as the test runner already
names it. No fix for a named constant, a space written as an escape, a name
another name of the same Run would then equal, or a table name or map key the
test reads for anything but the subtest name (renaming it could change the
test's input).

(Google style: subtest names)`,
	URL: rulesurl.TR("subtestname"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, reported: map[token.Pos]bool{}, constants: map[*types.Const]bool{}}
	for _, f := range scope.TestFiles(pass) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			if _, name := testident.Method(pass.TypesInfo, call); name != "Run" {
				return true
			}
			names, fixable := c.names(call.Args[0], stack)
			for _, e := range names {
				c.report(e, names, fixable)
			}
			return true
		})
	}
	return nil, nil
}

// checker holds the pass and what it has already reported, so a table name
// used by two Run calls, or a named constant used by two, is reported once.
type checker struct {
	pass      *analysis.Pass
	reported  map[token.Pos]bool
	constants map[*types.Const]bool
}

// names returns the expressions that spell the name arg gives a subtest:
// arg itself, a table's name field in every row, or a map table's keys. stack
// holds arg's call's ancestors. fixable reports whether a table's name is
// used only as the subtest name (onlyName).
func (c *checker) names(arg ast.Expr, stack []ast.Node) (names []ast.Expr, fixable bool) {
	var id *ast.Ident
	var field string
	switch a := ast.Unparen(arg).(type) {
	case *ast.SelectorExpr:
		id, _ = a.X.(*ast.Ident)
		field = a.Sel.Name
	case *ast.Ident:
		id = a
	}
	if id == nil {
		return []ast.Expr{arg}, true
	}
	v, _ := c.pass.TypesInfo.Uses[id].(*types.Var)
	if v == nil {
		return []ast.Expr{arg}, true
	}
	body := testident.OuterBody(stack)
	for _, n := range stack {
		rng, ok := n.(*ast.RangeStmt)
		if !ok {
			continue
		}
		tbl, ok := testident.TableOf(c.pass.TypesInfo, body, rng)
		if !ok {
			continue
		}
		switch {
		case field != "" && v == tbl.Value:
			var exprs []ast.Expr
			for _, row := range tbl.Rows {
				if e := tbl.Field(row, field); e != nil {
					exprs = append(exprs, e)
				}
			}
			return exprs, onlyName(c.pass.TypesInfo, body, rng, v, arg)
		case field == "" && tbl.IsMap && v == tbl.Key:
			return tbl.Keys, onlyName(c.pass.TypesInfo, body, rng, v, arg)
		}
	}
	return []ast.Expr{arg}, true
}

// onlyName reports whether the table name arg reads, through the range
// variable v, reaches the subtest and nothing else: in rng's body v is read
// only by arg or as another field, and a table held in a variable of body is
// read only by rng. Otherwise the name may also be test input, and renaming
// it would change what the test checks (D133).
func onlyName(info *types.Info, body *ast.BlockStmt, rng *ast.RangeStmt, v *types.Var, arg ast.Expr) bool {
	arg = ast.Unparen(arg)
	field := ""
	if sel, ok := arg.(*ast.SelectorExpr); ok {
		field = sel.Sel.Name
	}
	only := true
	ast.Inspect(rng.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if x, ok := ast.Unparen(n.X).(*ast.Ident); ok && info.Uses[x] == v && n != arg {
				sel := info.Selections[n]
				only = only && sel != nil && sel.Kind() == types.FieldVal && n.Sel.Name != field
				return false
			}
			if n == arg {
				return false
			}
		case *ast.Ident:
			only = only && (n == arg || info.Uses[n] != v)
		}
		return only
	})
	if tbl, ok := ast.Unparen(rng.X).(*ast.Ident); ok && only {
		return reads(info, body, info.Uses[tbl]) == 1
	}
	return only
}

// reads returns how many identifiers in root use obj.
func reads(info *types.Info, root ast.Node, obj types.Object) int {
	n := 0
	ast.Inspect(root, func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == obj {
			n++
		}
		return true
	})
	return n
}

// report reports e when it is a constant string with a problem, with the fix
// when fixable allows it (spacesFix).
func (c *checker) report(e ast.Expr, names []ast.Expr, fixable bool) {
	tv := c.pass.TypesInfo.Types[e]
	if tv.Value == nil || tv.Value.Kind() != constant.String || c.reported[e.Pos()] {
		return
	}
	s := constant.StringVal(tv.Value)
	what := problem(s)
	if what == "" {
		return
	}
	c.reported[e.Pos()] = true
	if k := objident.Const(c.pass.TypesInfo, e); k != nil {
		if c.constants[k] {
			return
		}
		c.constants[k] = true
	}
	d := analysis.Diagnostic{Pos: e.Pos(), Message: fmt.Sprintf("subtest name %q contains %s; name subtests without spaces, slashes or non-printing characters (Google style: subtest names)", s, what)}
	if fixable {
		d.SuggestedFixes = c.spacesFix(e, s, names)
	}
	c.pass.Report(d)
}

// spacesFix is the one fix subtestname offers, the documented exception to
// D154: in a string literal e whose value s has spaces and no slash or
// non-printing character, each space becomes _, as the test runner already
// prints it, so test selection and output stay the same. It edits the
// literal's source text, keeping its quoting; a space written as an escape,
// or a result another name in names already has, gets no fix.
func (c *checker) spacesFix(e ast.Expr, s string, names []ast.Expr) []analysis.SuggestedFix {
	want := strings.ReplaceAll(s, " ", "_")
	lit, ok := e.(*ast.BasicLit)
	if !ok || problem(want) != "" {
		return nil
	}
	text := strings.ReplaceAll(lit.Value, " ", "_")
	if got, err := strconv.Unquote(text); err != nil || got != want {
		return nil
	}
	for _, n := range names {
		if v := c.pass.TypesInfo.Types[n].Value; v != nil && v.Kind() == constant.String && constant.StringVal(v) == want {
			return nil
		}
	}
	return []analysis.SuggestedFix{{
		Message:   "replace each space with _",
		TextEdits: []analysis.TextEdit{{Pos: lit.Pos(), End: lit.End(), NewText: []byte(text)}},
	}}
}

// problem returns the first of a space, a slash and a non-printing character
// that s contains, or "".
func problem(s string) string {
	switch {
	case strings.Contains(s, " "):
		return "a space"
	case strings.Contains(s, "/"):
		return "a slash"
	case strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }):
		return "a non-printing character"
	}
	return ""
}
