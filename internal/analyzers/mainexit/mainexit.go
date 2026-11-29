package mainexit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a func main that exits in more than one place, and a
// cobra main that exits every Execute error with the same code.
var Analyzer = &analysis.Analyzer{
	Name: "mainexit",
	Doc: `reports a func main that exits more than once, or exits every cobra Execute error with the same code

os.Exit, syscall.Exit, log.Fatal* or cobra.CheckErr more than once in func
main; in a cobra main, an os.Exit (in main or a function it calls directly)
that gives every Execute error the same code, with no
errors.Is/errors.As/errors.AsType in main, a function it calls directly or a
same-package exit-code function (codes above 2 allowed)

(Uber: exit once; go-standards §6.3)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-mainexit",
	Run: run,
}

type checker struct {
	pass  *analysis.Pass
	decls map[*types.Func]*ast.FuncDecl // the package's functions, test files excluded
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() != "main" {
		return nil, nil
	}
	c := &checker{pass: pass, decls: objident.FuncDecls(pass.TypesInfo, scope.Files(pass, false))}
	fn, ok := pass.Pkg.Scope().Lookup("main").(*types.Func)
	if !ok || c.decls[fn] == nil {
		return nil, nil
	}
	main := c.decls[fn]
	c.exitOnce(main)
	if slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == cobraident.Path }) {
		c.decodeOnce(main)
	}
	return nil, nil
}

// exitOnce reports every exit call in main after the first in source order,
// function literals included.
func (c *checker) exitOnce(main *ast.FuncDecl) {
	exits := c.calls(main.Body, isExit)
	if len(exits) < 2 {
		return
	}
	for _, call := range exits[1:] {
		c.pass.Reportf(call.Pos(), "main exits in %d places; exit once: have run() return an error and call os.Exit at the end of main (Uber: exit once)", len(exits))
	}
}

// decodeOnce reports each os.Exit call, in main or in a same-package
// function main calls directly, whose unit leaves a cobra Execute error
// undecoded. The unit of an exit in main is main and every function it calls
// directly; the unit of an exit in a callee is main and that callee. An exit
// with a constant code above 2 is a documented extra code (D159) and is not
// reported.
func (c *checker) decodeOnce(main *ast.FuncDecl) {
	info := c.pass.TypesInfo
	all := c.withCallees(main)
	for _, fn := range all {
		unit := all
		if fn != main {
			unit = []*ast.FuncDecl{main, fn}
		}
		if !c.undecoded(unit) {
			continue
		}
		for _, call := range c.calls(fn.Body, isOSExit) {
			if v := info.Types[call.Args[0]].Value; v != nil && constant.Compare(v, token.GTR, constant.MakeInt64(2)) {
				continue
			}
			c.pass.Reportf(call.Pos(), "every Execute error exits with the same code; decode it once with errors.As or errors.Is so usage errors exit 2 (go-standards §6.3)")
		}
	}
}

// undecoded reports whether unit executes a cobra command and exits without
// decoding the error. The decoders are unit and every same-package function
// called inside an os.Exit argument in unit, so os.Exit(exitCode(err)) is
// judged by exitCode's body. undecoded holds when a decoder calls Execute,
// ExecuteC or ExecuteContext on a *cobra.Command, no decoder calls
// errors.Is, errors.As or errors.AsType, and no os.Exit argument in unit
// calls another package's function, whose decoding cannot be seen.
func (c *checker) undecoded(unit []*ast.FuncDecl) bool {
	decoders := slices.Clone(unit)
	for _, fn := range unit {
		for _, exit := range c.calls(fn.Body, isOSExit) {
			for _, call := range c.calls(exit.Args[0], anyCall) {
				callee, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
				if !ok {
					continue
				}
				if callee.Pkg() != nil && callee.Pkg() != c.pass.Pkg {
					return false
				}
				if d := c.decls[callee]; d != nil && !slices.Contains(decoders, d) {
					decoders = append(decoders, d)
				}
			}
		}
	}
	has := func(match func(*types.Info, *ast.CallExpr) bool) bool {
		return slices.ContainsFunc(decoders, func(d *ast.FuncDecl) bool { return len(c.calls(d.Body, match)) > 0 })
	}
	return has(isExecute) && !has(isDecode)
}

// withCallees returns main, then the same-package functions main calls
// directly, function literals included, each once, in source order.
func (c *checker) withCallees(main *ast.FuncDecl) []*ast.FuncDecl {
	found := []*ast.FuncDecl{main}
	for _, call := range c.calls(main.Body, anyCall) {
		fn, ok := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
		if d := c.decls[fn]; ok && d != nil && !slices.Contains(found, d) {
			found = append(found, d)
		}
	}
	return found
}

// calls returns the calls in n that match, function literals included, in
// source order.
func (c *checker) calls(n ast.Node, match func(*types.Info, *ast.CallExpr) bool) []*ast.CallExpr {
	var found []*ast.CallExpr
	ast.Inspect(n, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && match(c.pass.TypesInfo, call) {
			found = append(found, call)
		}
		return true
	})
	return found
}

func anyCall(*types.Info, *ast.CallExpr) bool { return true }

func isOSExit(info *types.Info, call *ast.CallExpr) bool {
	return objident.PkgFunc(info, call, "os") == "Exit"
}

// isExit reports whether call ends the process: os.Exit, syscall.Exit,
// log.Fatal*, (*log.Logger).Fatal* or cobra.CheckErr.
func isExit(info *types.Info, call *ast.CallExpr) bool {
	if isOSExit(info, call) || objident.PkgFunc(info, call, "syscall") == "Exit" {
		return true
	}
	if objident.PkgFunc(info, call, cobraident.Path) == "CheckErr" || isFatal(objident.PkgFunc(info, call, "log")) {
		return true
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || !isFatal(fn.Name()) {
		return false
	}
	recv := fn.Signature().Recv()
	return recv != nil && typeident.IsOrPtr(recv.Type(), "log", "Logger")
}

func isFatal(name string) bool {
	return name == "Fatal" || name == "Fatalf" || name == "Fatalln"
}

// isExecute reports whether call is Execute, ExecuteC or ExecuteContext on a
// cobra command.
func isExecute(info *types.Info, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return false
	}
	switch fn.Name() {
	case "Execute", "ExecuteC", "ExecuteContext":
		recv := fn.Signature().Recv()
		return recv != nil && cobraident.IsCommand(recv.Type())
	}
	return false
}

// isDecode reports whether call is errors.Is, errors.As or errors.AsType.
func isDecode(info *types.Info, call *ast.CallExpr) bool {
	switch objident.PkgFunc(info, call, "errors") {
	case "Is", "As", "AsType":
		return true
	}
	return false
}
