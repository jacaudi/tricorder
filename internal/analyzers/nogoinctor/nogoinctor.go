package nogoinctor

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/ctorident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports goroutines started directly in New* functions and Build methods.
var Analyzer = &analysis.Analyzer{
	Name: "nogoinctor",
	Doc: `reports a goroutine started in a library constructor or Build method

Goroutine started in a New* function or Build method: a go statement, or
sync.WaitGroup.Go, errgroup's Go or TryGo, time.AfterFunc or
context.AfterFunc. A context.AfterFunc or time.AfterFunc is reported even
when its stop (Timer.Stop) is kept: neither waits for f, so nothing can
wait for the goroutine (commit f858dac, owner decision 2026-11-30); a
constructor whose Close calls it says so with
//nolint:tricorder // nogoinctor: <why>.

(go-standards §13)`,
	URL: rulesurl.TR("nogoinctor"),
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
			spawner, ok := objident.Spawner(pass.TypesInfo, n)
			switch {
			case !ok:
			case stopper(spawner) != "":
				stop := stopper(spawner)
				pass.Reportf(n.Pos(), "%s registers %s, whose f runs in its own goroutine and whose %s does not wait for f; register it in an explicit Start/Stop (or Close) that calls %s and coordinates with f, or justify it with //nolint:tricorder // nogoinctor: <why> (go-standards §13)", fn.Name.Name, spawner.FullName(), stop, strings.TrimPrefix(stop, "Timer."))
			default:
				pass.Reportf(n.Pos(), "%s starts a goroutine via %s; expose Start(ctx)/Stop() instead (go-standards §13)", fn.Name.Name, label(spawner))
			}
		}
		return true
	})
}

// stopper names, for a spawner that registers f to run later, what stops
// it, or "": neither stop waits for f (go doc context.AfterFunc,
// time.Timer.Stop).
func stopper(fn *types.Func) string {
	switch fn.FullName() {
	case "context.AfterFunc":
		return "stop"
	case "time.AfterFunc":
		return "Timer.Stop"
	}
	return ""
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
