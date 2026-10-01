package cobraout

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
)

// checkWrites reports, in every handler body, each use of os.Stdout or
// os.Stderr and each call to fmt.Print, fmt.Printf, fmt.Println, print or
// println. Function literals nested in a handler are part of it; functions
// the handler calls are not.
func checkWrites(pass *analysis.Pass, files []*ast.File) {
	for _, body := range cobraident.Handlers(pass, files) {
		fdReceivers := map[ast.Expr]bool{}
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if name := printCall(pass, n); name != "" {
					report(pass, n, name)
				}
				// os.Stdout.Fd() reads the descriptor for a TTY check; it writes nothing.
				if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Fd" {
					fdReceivers[ast.Unparen(sel.X)] = true
				}
			case *ast.SelectorExpr:
				if name := stdStream(pass, n); name != "" && !fdReceivers[n] {
					report(pass, n, name)
				}
			}
			return true
		})
	}
}

func report(pass *analysis.Pass, at ast.Node, name string) {
	pass.Reportf(at.Pos(), "command handler writes to %s; write to cmd.OutOrStdout() or cmd.ErrOrStderr(), not cmd.Print*, which goes to stderr (go-standards §6)", name)
}

// printCall returns the name of the function call invokes when it prints to
// a standard stream (fmt.Print, fmt.Printf, fmt.Println, print or println),
// and "" otherwise.
func printCall(pass *analysis.Pass, call *ast.CallExpr) string {
	switch fn := typeutil.Callee(pass.TypesInfo, call).(type) {
	case *types.Builtin:
		if fn.Name() == "print" || fn.Name() == "println" {
			return fn.Name()
		}
	case *types.Func:
		if fn.Pkg() == nil || fn.Pkg().Path() != "fmt" {
			return ""
		}
		switch fn.Name() {
		case "Print", "Printf", "Println":
			return "fmt." + fn.Name()
		}
	}
	return ""
}

// stdStream returns "os.Stdout" or "os.Stderr" when sel is that variable of
// package os, and "" otherwise.
func stdStream(pass *analysis.Pass, sel *ast.SelectorExpr) string {
	v, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Var)
	if !ok || v.Pkg() == nil || v.Pkg().Path() != "os" {
		return ""
	}
	switch v.Name() {
	case "Stdout", "Stderr":
		return "os." + v.Name()
	default:
		return ""
	}
}
