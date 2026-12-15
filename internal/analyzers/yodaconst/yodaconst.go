package yodaconst

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a named constant compared on the left of == or !=.
var Analyzer = &analysis.Analyzer{
	Name: "yodaconst",
	Doc: `reports a named constant on the left of an equality comparison with a non-constant

x == y or x != y whose left operand is a named constant (an identifier or a
qualified pkg.Name that resolves to a constant, parentheses allowed) and whose
right operand is not constant → one diagnostic per comparison, at the
comparison. A literal or a constant expression on the left (Limit+1, -Limit) is
not reported: literals are gocritic yodaStyleExpr's and staticcheck ST1017's,
and this reports only named constants (D216). The predeclared true and false
are skipped, since true == b is a boolean-expression smell, not a Yoda
condition; so are the ordering operators. Test files are checked too.

(Google style: conditionals and loops)`,
	URL: rulesurl.TR("yodaconst"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			be, ok := n.(*ast.BinaryExpr)
			if !ok || (be.Op != token.EQL && be.Op != token.NEQ) {
				return true
			}
			left := ast.Unparen(be.X)
			k := objident.Const(pass.TypesInfo, left)
			// The predeclared true and false are not named constants here.
			if k != nil && k.Parent() != types.Universe && pass.TypesInfo.Types[be.Y].Value == nil {
				pass.Reportf(be.Pos(), "constant %s is on the left of the comparison; put the variable on the left (Google style: conditionals and loops)", exprident.Print(left))
			}
			return true
		})
	}
	return nil, nil
}
