package fatalloop

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports t.Fatal, t.Fatalf and t.FailNow called in a loop.
var Analyzer = &analysis.Analyzer{
	Name: "fatalloop",
	Doc: `reports t.Fatal, t.Fatalf or t.FailNow in a loop outside a t.Run subtest

t.Fatal, t.Fatalf or t.FailNow in a loop outside a t.Run subtest, except the
if err != nil setup shape; the setup shape is reported too in a range over a
table (a slice, array or map literal of struct rows, written in the range
expression or held in a local variable with no other value) whose body reads a
field of the row variable whose name starts with want, since there the failure
belongs to one entry

(Go test comments: keep going)`,
	URL: rulesurl.TR("fatalloop"),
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
			if inLoop(stack) && (!isSetup(pass.TypesInfo, stack) || inWantTable(pass.TypesInfo, stack)) {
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

// inWantTable reports whether a node under stack is in a range over a table
// (testident.TableOf) whose body reads a want field of the row variable, in
// its own function: there a failure that stops the test belongs to one entry,
// not to the setup (Go test comments: keep going). A function literal is a
// boundary, as in inLoop.
func inWantTable(info *types.Info, stack []ast.Node) bool {
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.RangeStmt:
			tbl, ok := testident.TableOf(info, testident.OuterBody(stack), n)
			if ok && readsWant(info, n.Body, tbl.Value) {
				return true
			}
		}
	}
	return false
}

// readsWant reports whether body selects a field whose name starts with want
// from the row variable row, function literals included.
func readsWant(info *types.Info, body *ast.BlockStmt, row *types.Var) bool {
	if row == nil {
		return false
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if ok && strings.HasPrefix(sel.Sel.Name, "want") {
			id, isIdent := ast.Unparen(sel.X).(*ast.Ident)
			s := info.Selections[sel]
			found = found || isIdent && s != nil && s.Kind() == types.FieldVal && info.Uses[id] == row
		}
		return !found
	})
	return found
}
