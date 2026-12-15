package ctxerr

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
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
functions with a parameter that can stop a test (*testing.T, testing.TB); a
method that satisfies an interface its consumer declares, in a package this one
does not import, is reported on purpose: change the consumer's interface too;
ctx.Done() alone, ctx.Value and logger calls are not reported; the call a go
statement starts is not counted (calls in its arguments are); a function that
the package's non-test code references, and only ever as the function a go
statement starts, is told to start with Go on a zero-value errgroup.Group,
whose Wait blocks until it returns (go-standards §13; amends D181); _test.go
files included. Known false positives (D153): a function that returns its
error inside a result struct (diyddns sendAdvisory's Delivery{Err}); a
function that inspects cancellation (diyddns causeOf, runStream,
storeRejection; plan ruling 29) or reads ctx.Err() only to choose a log
message (diyddns service/grants.go:450); suppress with //nolint:tricorder //
ctxerr: <why>

Return the error.

(Google style: returning errors)`,
	URL: rulesurl.TR("ctxerr"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	goOnly := objident.GoOnly(pass.TypesInfo, scope.Files(pass, false))
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !inScope(pass, fn) {
				continue
			}
			check(pass, fn, goOnly[pass.TypesInfo.Defs[fn.Name]])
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
// statement starts is not one: returning its error would mean waiting for
// the goroutine (D181). When the package's non-test code only ever starts fn
// with go, the advice names errgroup, which gives that error somewhere to go
// (go-standards §13; amends D181).
func check(pass *analysis.Pass, fn *ast.FuncDecl, goOnly bool) {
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
	advice := "return the error (Google style: returning errors)"
	if goOnly {
		advice = fmt.Sprintf("return the error and start %s with Go on a zero-value errgroup.Group, whose Wait blocks until it returns, then returns its error (Google style: returning errors; go-standards §13)", fn.Name.Name)
	}
	switch {
	case cancelled:
		pass.Reportf(fn.Name.Pos(), "%s reads ctx.Err() but returns no error, so the caller can't tell a cancelled run from a finished one; %s", fn.Name.Name, advice)
	case failing != nil:
		pass.Reportf(fn.Name.Pos(), "%s takes a context and calls %s, which can fail, but returns no error; %s", fn.Name.Name, exprident.Callee(failing), advice)
	}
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
