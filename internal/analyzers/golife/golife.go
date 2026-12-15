package golife

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/ctorident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports go statements whose goroutine has no way to stop or be
// waited for.
var Analyzer = &analysis.Analyzer{
	Name: "golife",
	Doc: `reports a go statement whose goroutine has no way to stop or be waited for

go statement whose goroutine has no way to stop or be waited for: neither the
function literal's body (or, for go f(…) / go x.m(…), the body of f / m when
declared in the package) nor the call's arguments mention a context.Context, a
channel, a select, a sync.WaitGroup, an errgroup.Group or a sync.Cond (a
callee from another package is judged by its arguments alone); a body with an
unconditional for holding no return, break or goto is named as looping
forever; goroutines nogoinctor reports are left to it; _test.go files included

(go-standards §13)`,
	URL: rulesurl.TR("golife"),
	Run: run,
}

const advice = "pass it a context.Context or a done channel, and wait for it with sync.WaitGroup or errgroup (go-standards §13)"

func run(pass *analysis.Pass) (any, error) {
	decls := objident.FuncDecls(pass.TypesInfo, pass.Files)
	ctorFiles := scope.Files(pass, false) // the files nogoinctor checks
	for _, f := range scope.Files(pass, true) {
		inCtorFile := slices.Contains(ctorFiles, f)
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			stmt, ok := n.(*ast.GoStmt)
			if !ok || inCtorFile && nogoinctorReports(pass.Pkg, stack) {
				return true
			}
			body := goroutineBody(pass.TypesInfo, decls, stmt.Call)
			bodySignals := body != nil && signals(pass.TypesInfo, body)
			argSignals := slices.ContainsFunc(stmt.Call.Args, func(e ast.Expr) bool { return signals(pass.TypesInfo, e) })
			if bodySignals || argSignals {
				return true
			}
			if body != nil && loopsForever(body) {
				pass.Reportf(stmt.Pos(), "goroutine loops forever with no exit; %s", advice)
			} else {
				pass.Reportf(stmt.Pos(), "goroutine has no way to stop or be waited for; %s", advice)
			}
			return true
		})
	}
	return nil, nil
}

// nogoinctorReports reports whether the go statement under stack, in a file
// nogoinctor checks, is directly in the body of a library constructor, not
// inside a function literal: nogoinctor reports it.
func nogoinctorReports(pkg *types.Package, stack []ast.Node) bool {
	for _, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.FuncDecl:
			return ctorident.Library(pkg, n)
		}
	}
	return false
}

// goroutineBody returns the body of what the go statement's call runs: a
// function literal's, or that of the function or method declared in this
// package that call invokes. It returns nil for a callee from another package
// or held in a variable, which is judged by the call's arguments alone.
func goroutineBody(info *types.Info, decls map[*types.Func]*ast.FuncDecl, call *ast.CallExpr) *ast.BlockStmt {
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		return lit.Body
	}
	// Callee returns a generic function or method itself, the key FuncDecls
	// uses, for a call of an instance.
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	if decl := decls[fn]; decl != nil {
		return decl.Body
	}
	return nil
}

// signals reports whether root mentions a way to stop or wait for a
// goroutine: a select statement, or an expression whose type signalType
// accepts.
func signals(info *types.Info, root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = true
		case ast.Expr:
			found = found || signalType(info.TypeOf(n))
		}
		return !found
	})
	return found
}

// signalType reports whether t, which may be nil, is a channel type,
// context.Context, or sync.WaitGroup, sync.Cond or errgroup.Group or a
// pointer to one.
func signalType(t types.Type) bool {
	if t == nil {
		return false
	}
	if _, ok := t.Underlying().(*types.Chan); ok {
		return true
	}
	return typeident.IsContext(t) ||
		typeident.IsOrPtr(t, "sync", "WaitGroup") ||
		typeident.IsOrPtr(t, "sync", "Cond") ||
		typeident.IsOrPtr(t, "golang.org/x/sync/errgroup", "Group")
}

// loopsForever reports whether body has, as a statement of its own list, a
// for statement with no condition whose body holds no return, break or goto
// outside function literals. A break that ends only an inner switch counts:
// the message then makes the weaker claim.
func loopsForever(body *ast.BlockStmt) bool {
	return slices.ContainsFunc(body.List, func(s ast.Stmt) bool {
		if labeled, ok := s.(*ast.LabeledStmt); ok {
			s = labeled.Stmt
		}
		loop, ok := s.(*ast.ForStmt)
		return ok && loop.Cond == nil && !exits(loop.Body)
	})
}

// exits reports whether body holds a return, break or goto outside function
// literals.
func exits(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.BranchStmt:
			found = found || n.Tok == token.BREAK || n.Tok == token.GOTO
		}
		return !found
	})
	return found
}
