package linebreak

import (
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports line-broken signatures, statement headers and case lists.
var Analyzer = &analysis.Analyzer{
	Name: "linebreak",
	Doc: `reports a function signature, if/for/switch header or case list broken across lines

Three forms, one diagnostic each. A function declaration whose type-parameter,
parameter or result list (from its opening bracket to its closing one) spans
lines is reported at the function name; a single unparenthesised result is no
list. An if, for (range included) or switch (type switch included) statement
whose header (init, condition, post, tag) has a line break outside every
composite literal, function literal, multi-line string and interface or
struct type literal it contains (a break between a call's arguments counts)
is reported at the keyword. A case clause of
two or more expressions whose first starts on the case line and whose last
starts on a later line is reported at the case keyword; a case whose
expressions all start after the case line (the long form, with one or
several expressions per line) and a single expression spanning lines are
not. Call sites, function literals' signatures, function types and
interface methods are skipped. Generated files are skipped; test files are
checked too.

(Google style: function formatting, conditionals and loops)`,
	URL: rulesurl.TR("linebreak"),
	Run: run,
}

// span is a run of lines a literal covers: the break after line `from` up to
// the line `to` lies inside it.
type span struct{ from, to int }

func run(pass *analysis.Pass) (any, error) {
	line := func(p token.Pos) int { return pass.Fset.Position(p).Line }
	header := func(keyword string, kw token.Pos, body *ast.BlockStmt, nodes ...ast.Node) {
		if headerBroken(line, kw, body, nodes) {
			pass.Reportf(kw, "%s condition is broken across lines; keep it on one line, extracting locals if it is long (Google style: conditionals and loops)", keyword)
		}
	}
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if signatureBroken(line, n.Type) {
					pass.Reportf(n.Name.Pos(), "signature of %s is broken across lines; keep it on one line (Google style: function formatting)", n.Name.Name)
				}
			case *ast.IfStmt:
				header("if", n.If, n.Body, n.Init, n.Cond)
			case *ast.ForStmt:
				header("for", n.For, n.Body, n.Init, n.Cond, n.Post)
			case *ast.RangeStmt:
				header("for", n.For, n.Body, n.Key, n.Value, n.X)
			case *ast.SwitchStmt:
				header("switch", n.Switch, n.Body, n.Init, n.Tag)
			case *ast.TypeSwitchStmt:
				header("switch", n.Switch, n.Body, n.Init, n.Assign)
			case *ast.CaseClause:
				if caseBroken(line, n) {
					pass.Reportf(n.Case, "case list continues from the case line; keep it on one line, or start every expression on a line after case (Google style: conditionals and loops)")
				}
			}
			return true
		})
	}
	return nil, nil
}

// signatureBroken reports whether any of a function's type-parameter,
// parameter or result lists spans lines.
func signatureBroken(line func(token.Pos) int, t *ast.FuncType) bool {
	return listBroken(line, t.TypeParams) || listBroken(line, t.Params) || listBroken(line, t.Results)
}

// caseBroken reports whether a case list of two or more expressions starts on
// the case line and its last expression starts on a later one.
func caseBroken(line func(token.Pos) int, c *ast.CaseClause) bool {
	return len(c.List) >= 2 && line(c.List[0].Pos()) == line(c.Case) && line(c.List[len(c.List)-1].Pos()) > line(c.Case)
}

// listBroken reports whether a parenthesised or bracketed list spans lines. A
// single unparenthesised result has no brackets: both positions are NoPos,
// so it is never broken.
func listBroken(line func(token.Pos) int, fl *ast.FieldList) bool {
	return fl != nil && line(fl.Opening) != line(fl.Closing)
}

// headerBroken reports whether a statement's header, from its keyword to the
// body's opening brace, has a line break outside every composite literal,
// function literal, multi-line basic literal and interface or struct type
// literal in the header's nodes. A break between a call's arguments is the
// header's (D218, C8): the call can move above the statement. A line break is
// inside one of them when it covers both of the break's lines.
func headerBroken(line func(token.Pos) int, kw token.Pos, body *ast.BlockStmt, nodes []ast.Node) bool {
	first, last := line(kw), line(body.Lbrace)
	if first == last {
		return false
	}
	var inside []span
	for _, n := range nodes {
		if n == nil {
			continue
		}
		ast.Inspect(n, func(c ast.Node) bool {
			switch c.(type) {
			case *ast.CompositeLit, *ast.FuncLit, *ast.BasicLit, *ast.InterfaceType, *ast.StructType:
				inside = append(inside, span{line(c.Pos()), line(c.End())})
				return false
			}
			return true
		})
	}
	for l := first; l < last; l++ {
		if !slices.ContainsFunc(inside, func(s span) bool { return s.from <= l && l < s.to }) {
			return true
		}
	}
	return false
}
