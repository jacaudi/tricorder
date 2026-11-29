package nogoinctor

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/ctorident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports goroutines started directly in New* functions and Build methods.
var Analyzer = &analysis.Analyzer{
	Name: "nogoinctor",
	Doc: `reports a goroutine started in a library constructor or Build method

Goroutine started in a New* function or Build method

(go-standards §13)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-nogoinctor",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !ctorident.Library(pass.Pkg, fn) {
				continue
			}
			check(pass, fn)
		}
	}
	return nil, nil
}

func check(pass *analysis.Pass, fn *ast.FuncDecl) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // work defined here runs later, not in the constructor
		case *ast.GoStmt:
			pass.Reportf(n.Pos(), "%s starts a goroutine; expose Start(ctx)/Stop() instead (go-standards §13)", fn.Name.Name)
		case *ast.CallExpr:
			if spawner, ok := objident.Spawner(pass.TypesInfo, n); ok {
				pass.Reportf(n.Pos(), "%s starts a goroutine via %s; expose Start(ctx)/Stop() instead (go-standards §13)", fn.Name.Name, label(spawner))
			}
		}
		return true
	})
}

// label names the spawner fn in the message: package, receiver base type
// and method, as in errgroup.Group.Go, or package and function.
func label(fn *types.Func) string {
	if recv := fn.Signature().Recv(); recv != nil {
		if named, _ := typeident.ReceiverBase(recv.Type()); named != nil {
			return fn.Pkg().Name() + "." + named.Obj().Name() + "." + fn.Name()
		}
	}
	return fn.Pkg().Name() + "." + fn.Name()
}
