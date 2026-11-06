package fatalloop

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports t.Fatal, t.Fatalf and t.FailNow called in a loop.
var Analyzer = &analysis.Analyzer{
	Name: "fatalloop",
	Doc: `reports t.Fatal, t.Fatalf or t.FailNow in a loop outside a t.Run subtest

t.Fatal, t.Fatalf or t.FailNow in a loop outside a t.Run subtest, except the
if err != nil setup shape

(Go test comments: keep going)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-fatalloop",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.TestFiles(pass) {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			recv, name := testident.Method(pass.TypesInfo, call)
			if (recv != testident.T && recv != testident.TB) || !stopsTest(name) {
				return true
			}
			if inLoop(stack) && !isSetup(pass.TypesInfo, stack) {
				pass.Reportf(call.Pos(), "t.%s in a loop stops at the first failing case; use t.Error and continue, or a t.Run subtest (Go test comments: keep going)", name)
			}
			return true
		})
	}
	return nil, nil
}

// stopsTest reports whether name is a testing method that stops the test.
func stopsTest(name string) bool {
	switch name {
	case "Fatal", "Fatalf", "FailNow":
		return true
	default:
		return false
	}
}

// inLoop reports whether a node under stack is in a for or range statement
// of its own function. A function literal is a boundary: a t.Run closure, a
// goroutine or a helper declared in a loop is not in that loop.
func inLoop(stack []ast.Node) bool {
	for _, n := range slices.Backward(stack) {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return true
		case *ast.FuncLit:
			return false
		}
	}
	return false
}

// isSetup reports whether the call under stack has the setup shape: it is a
// statement directly in the body of an if whose condition is <ident> != nil,
// where <ident> has type error. stack is the call's ancestors inside a loop,
// so it holds at least a file, a function, its body and the loop.
func isSetup(info *types.Info, stack []ast.Node) bool {
	n := len(stack)
	_, isStmt := stack[n-1].(*ast.ExprStmt)
	body, isBlock := stack[n-2].(*ast.BlockStmt)
	ifStmt, isIf := stack[n-3].(*ast.IfStmt)
	if !isStmt || !isBlock || !isIf || ifStmt.Body != body {
		return false
	}
	cond, ok := ast.Unparen(ifStmt.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.NEQ {
		return false
	}
	id, ok := ast.Unparen(cond.X).(*ast.Ident)
	if !ok || !info.Types[cond.Y].IsNil() {
		return false
	}
	return typeident.IsError(info.TypeOf(id))
}
