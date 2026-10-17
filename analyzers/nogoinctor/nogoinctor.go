package nogoinctor

import (
	"go/ast"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// constructorName matches NewFoo, New2, New_x and lowercase newFoo; the bare
// name New is checked separately so that a function named new is not matched.
var constructorName = regexp.MustCompile(`^[Nn]ew[A-Z0-9_]`)

// Analyzer reports goroutines started directly in New* functions and Build methods.
var Analyzer = &analysis.Analyzer{
	Name: "nogoinctor",
	Doc:  "reports goroutines started directly in a library constructor or Build method (go-standards §13)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-nogoinctor",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !inScope(fn) {
				continue
			}
			check(pass, fn)
		}
	}
	return nil, nil
}

// inScope reports whether fn is a New* function (no receiver) or a method named Build.
func inScope(fn *ast.FuncDecl) bool {
	if fn.Recv == nil {
		return fn.Name.Name == "New" || constructorName.MatchString(fn.Name.Name)
	}
	return fn.Name.Name == "Build"
}

func check(pass *analysis.Pass, fn *ast.FuncDecl) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // work defined here runs later, not in the constructor
		case *ast.GoStmt:
			pass.Reportf(n.Pos(), "%s starts a goroutine; expose Start(ctx)/Stop() instead (go-standards §13)", fn.Name.Name)
		case *ast.CallExpr:
			if what, ok := spawner(pass, n); ok {
				pass.Reportf(n.Pos(), "%s starts a goroutine via %s; expose Start(ctx)/Stop() instead (go-standards §13)", fn.Name.Name, what)
			}
		}
		return true
	})
}

// spawner names the goroutine-starting call, or reports false for any other
// call.
func spawner(pass *analysis.Pass, call *ast.CallExpr) (string, bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	fn, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() == nil {
		return "", false
	}
	switch fn.FullName() {
	case "(*sync.WaitGroup).Go":
		return "sync.WaitGroup.Go", true
	case "(*golang.org/x/sync/errgroup.Group).Go":
		return "errgroup.Group.Go", true
	case "time.AfterFunc":
		return "time.AfterFunc", true
	}
	return "", false
}
