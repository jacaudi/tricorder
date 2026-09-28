package cobrarune

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

const message = "Run swallows errors; use RunE and return the error (go-standards §6)"

// Analyzer reports cobra.Command values that set Run instead of RunE.
var Analyzer = &analysis.Analyzer{
	Name: "cobrarune",
	Doc:  "reports a cobra.Command that sets Run instead of RunE (go-standards §6)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobrarune",
	Run:  run,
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
	if !isCommand(pass.TypesInfo.TypeOf(lit)) {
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
		if isCommand(pass.TypesInfo.TypeOf(sel.X)) {
			pass.Reportf(sel.Pos(), message)
		}
	}
}

// isCommand reports whether t is cobra.Command or *cobra.Command.
func isCommand(t types.Type) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "github.com/spf13/cobra" && obj.Name() == "Command"
}
