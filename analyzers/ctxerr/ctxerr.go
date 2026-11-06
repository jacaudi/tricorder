package ctxerr

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a context-taking function with no error result that reads
// the context's Err or calls a context-taking function that can fail.
var Analyzer = &analysis.Analyzer{
	Name: "ctxerr",
	Doc: `reports a function that takes a context.Context, returns no error, and hides a cancellation or failure

Function declaration with a context.Context parameter and no error result
whose body, outside function literals, reads ctx.Err() or context.Cause
(cancellation message), or calls a function, method or function value that
takes a context.Context and returns error last (swallows message, naming the
callee); skips methods whose name and signature match a method of an exported
interface in a directly imported package (a slog.Handler's Enabled) and
functions with a parameter that can stop a test (*testing.T, testing.TB);
ctx.Done() alone, ctx.Value and logger calls are not reported; the call a go
statement starts is not counted (calls in its arguments are); _test.go files
included. Known false positives (D153): a goroutine entry function only ever
started with go (diyddns RetryLoop, runPruner); a function that returns its
error inside a result struct (diyddns sendAdvisory's Delivery{Err}); a
function that inspects cancellation (diyddns causeOf, runStream,
storeRejection; plan ruling 29) or reads ctx.Err() only to choose a log
message (diyddns service/grants.go:450); suppress with //nolint:tricorder //
ctxerr: <why>

Return the error.

(Google style: returning errors)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-ctxerr",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !inScope(pass, fn) {
				continue
			}
			check(pass, fn)
		}
	}
	return nil, nil
}

// inScope reports whether fn takes a context.Context and returns no error,
// and is neither a method whose signature an imported interface fixes nor a
// test helper, which fails through its parameter that can stop the test
// (design D181).
func inScope(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return false
	}
	sig := obj.Signature()
	return anyVar(sig.Params(), typeident.IsContext) &&
		!anyVar(sig.Params(), testident.CanStop) &&
		!anyVar(sig.Results(), typeident.IsError) &&
		!ifaceident.Foreign(pass.Pkg, obj)
}

// check reports fn when its body, outside function literals, reads a
// context's Err or calls a context-taking function that can fail. Reading
// Err takes precedence; otherwise the first such call is named. The call a go
// statement starts is not one: its error has nowhere to go (D181), and
// returning it would mean waiting for the goroutine.
func check(pass *analysis.Pass, fn *ast.FuncDecl) {
	info := pass.TypesInfo
	cancelled := false
	var failing ast.Expr      // the callee of the first call that can fail
	var started *ast.CallExpr // the call of the go statement just entered
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false // its body runs on its own terms, not as fn's
		case *ast.GoStmt:
			started = n.Call
		case *ast.CallExpr:
			if readsErr(info, n) {
				cancelled = true
			} else if failing == nil && n != started && fails(info, n) {
				failing = n.Fun
			}
		}
		return !cancelled
	})
	switch {
	case cancelled:
		pass.Reportf(fn.Name.Pos(), "%s reads ctx.Err() but returns no error, so the caller can't tell a cancelled run from a finished one; return the error (Google style: returning errors)", fn.Name.Name)
	case failing != nil:
		pass.Reportf(fn.Name.Pos(), "%s takes a context and calls %s, which can fail, but returns no error; return the error (Google style: returning errors)", fn.Name.Name, callee(failing))
	}
}

// callee prints fun, a failing call's callee; a selector too long for
// exprident.Print keeps its method or field name: ….DeleteUnusedByUser.
func callee(fun ast.Expr) string {
	s := exprident.Print(fun)
	if sel, ok := ast.Unparen(fun).(*ast.SelectorExpr); ok && s == "…" {
		return "…." + sel.Sel.Name
	}
	return s
}

// readsErr reports whether call is context.Cause or the Err method of
// context.Context, reached through any value whose method set has it (an
// interface or struct that embeds context.Context).
func readsErr(info *types.Info, call *ast.CallExpr) bool {
	if objident.PkgFunc(info, call, "context") == "Cause" {
		return true
	}
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	return ok && fn.FullName() == "(context.Context).Err"
}

// fails reports whether call calls a function, method or function value that
// takes a context.Context and returns an error as its last result.
func fails(info *types.Info, call *ast.CallExpr) bool {
	tv := info.Types[call.Fun]
	if tv.IsType() {
		return false // a conversion
	}
	sig, ok := tv.Type.Underlying().(*types.Signature)
	if !ok {
		return false
	}
	res := sig.Results()
	return res.Len() > 0 && typeident.IsError(res.At(res.Len()-1).Type()) && anyVar(sig.Params(), typeident.IsContext)
}

// anyVar reports whether pred holds for the type of a variable in t.
func anyVar(t *types.Tuple, pred func(types.Type) bool) bool {
	for v := range t.Variables() {
		if pred(v.Type()) {
			return true
		}
	}
	return false
}
