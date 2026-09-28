package ctxname

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a function whose single context.Context parameter is
// named something other than ctx.
var Analyzer = &analysis.Analyzer{
	Name: "ctxname",
	Doc:  "reports a context.Context parameter not named ctx (go-standards §13)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ctxname",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch fn := n.(type) {
			case *ast.FuncDecl:
				check(pass, fn.Type)
			case *ast.FuncLit:
				check(pass, fn.Type)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, ft *ast.FuncType) {
	var ctxParams []*ast.Ident
	unnamed := 0
	for _, field := range ft.Params.List {
		if !isContext(pass.TypesInfo.TypeOf(field.Type)) {
			continue
		}
		if len(field.Names) == 0 {
			unnamed++
			continue
		}
		ctxParams = append(ctxParams, field.Names...)
	}
	if len(ctxParams)+unnamed != 1 || len(ctxParams) != 1 {
		return
	}
	name := ctxParams[0]
	if name.Name == "ctx" || name.Name == "_" {
		return
	}
	pass.Reportf(name.Pos(), "context.Context parameter %q is not named ctx; rename it ctx (go-standards §13)", name.Name)
}

func isContext(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named) // aliases of context.Context count too
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == "context" && obj.Name() == "Context"
}
