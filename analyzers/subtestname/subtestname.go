package subtestname

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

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
checked. The test runner prints spaces as underscores, so write the
underscores.

(Google style: subtest names)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-subtestname",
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
			for _, e := range c.names(call.Args[0], stack) {
				c.report(e)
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
// holds arg's call's ancestors.
func (c *checker) names(arg ast.Expr, stack []ast.Node) []ast.Expr {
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
		return []ast.Expr{arg}
	}
	v, _ := c.pass.TypesInfo.Uses[id].(*types.Var)
	if v == nil {
		return []ast.Expr{arg}
	}
	body := outerBody(stack)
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
			return exprs
		case field == "" && tbl.IsMap && v == tbl.Key:
			return tbl.Keys
		}
	}
	return []ast.Expr{arg}
}

// outerBody returns the body of the outermost function in stack, which
// declares every local a table may be held in.
func outerBody(stack []ast.Node) *ast.BlockStmt {
	for _, n := range stack {
		switch fn := n.(type) {
		case *ast.FuncDecl:
			return fn.Body
		case *ast.FuncLit:
			return fn.Body
		}
	}
	return nil
}

// report reports e when it is a constant string with a problem.
func (c *checker) report(e ast.Expr) {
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
	if k := c.constObj(e); k != nil {
		if c.constants[k] {
			return
		}
		c.constants[k] = true
	}
	c.pass.Reportf(e.Pos(), "subtest name %q contains %s; name subtests without spaces, slashes or non-printing characters (Google style: subtest names)", s, what)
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

// constObj returns the named constant e is, an identifier or a qualified
// identifier, or nil.
func (c *checker) constObj(e ast.Expr) *types.Const {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return nil
	}
	k, _ := c.pass.TypesInfo.Uses[id].(*types.Const)
	return k
}
