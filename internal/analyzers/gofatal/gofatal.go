package gofatal

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// Analyzer reports a call that stops the test, made directly in a function
// literal run by sync.WaitGroup.Go or errgroup's Go or TryGo.
var Analyzer = &analysis.Analyzer{
	Name: "gofatal",
	Doc: `reports t.Fatal or another test-stopping call inside a goroutine run by WaitGroup.Go or errgroup

A call that stops the test (FailNow, Fatal, Fatalf, SkipNow, Skip or Skipf on
a testing type; any testify require function or method except require.New and
the require.TestingT methods other than FailNow, which do not stop the test
(narrows design §5.0 and plan ruling 9); assert.FailNow / FailNowf) directly
in the body of a function literal passed to (*sync.WaitGroup).Go or errgroup's
Go / TryGo, not inside a nested function literal; go statements are left to
govet testinggoroutine and SA2002; _test.go files included

The call ends only that goroutine, not the test.

(Google best practices: don't call t.Fatal from separate goroutines)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-gofatal",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			lit, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
			if !ok {
				return true
			}
			if what, ok := spawner(pass.TypesInfo, call); ok {
				check(pass, lit.Body, what)
			}
			return true
		})
	}
	return nil, nil
}

// spawner names, with its article, the method call invokes when that method
// runs its function argument in a new goroutine: (*sync.WaitGroup).Go, or
// errgroup's (*Group).Go or TryGo. It reports false for any other call, so a
// toolchain without WaitGroup.Go matches nothing.
func spawner(info *types.Info, call *ast.CallExpr) (string, bool) {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok {
		return "", false
	}
	switch fn.FullName() {
	case "(*sync.WaitGroup).Go":
		return "a wg.Go", true
	case "(*golang.org/x/sync/errgroup.Group).Go":
		return "an errgroup.Go", true
	case "(*golang.org/x/sync/errgroup.Group).TryGo":
		return "an errgroup.TryGo", true
	}
	return "", false
}

// check reports each call in body, the body of a function literal run in a
// new goroutine by the spawner what names, that stops the test. A nested
// function literal runs wherever it is called or started: a t.Run subtest has
// a goroutine of its own, and a go statement, which starts a third goroutine,
// is govet testinggoroutine's and SA2002's.
func check(pass *analysis.Pass, body *ast.BlockStmt, what string) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.GoStmt:
			return false
		case *ast.CallExpr:
			if testident.Stops(pass.TypesInfo, n) {
				pass.Reportf(n.Pos(), "%s inside %s goroutine does not stop the test; it ends only this goroutine; record the failure with t.Error and return, or send the error back to the test goroutine (Google best practices: don't call t.Fatal from separate goroutines)", exprident.Print(n), what)
			}
		}
		return true
	})
}
