package cobrarune

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

const message = "Run swallows errors; use RunE and return the error (go-standards §6)"

// Analyzer reports cobra.Command values that set Run instead of RunE.
var Analyzer = &analysis.Analyzer{
	Name: "cobrarune",
	Doc: `reports a cobra.Command that sets Run instead of RunE

(go-standards §6)`,
	URL: rulesurl.TR("cobrarune"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				checkLiteral(pass, n)
			case *ast.AssignStmt:
				checkAssign(pass, n)
			}
			return true
		})
	}
	return nil, nil
}

func checkLiteral(pass *analysis.Pass, lit *ast.CompositeLit) {
	if !cobraident.IsCommand(pass.TypesInfo.TypeOf(lit)) {
		return
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Run" {
			pass.Reportf(key.Pos(), message)
		}
	}
}

func checkAssign(pass *analysis.Pass, as *ast.AssignStmt) {
	for _, lhs := range as.Lhs {
		sel, ok := lhs.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Run" {
			continue
		}
		if cobraident.IsCommand(pass.TypesInfo.TypeOf(sel.X)) {
			pass.Reportf(sel.Pos(), message)
		}
	}
}
