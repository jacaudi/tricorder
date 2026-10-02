package cobraout

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/objident"
)

// checkWrites reports, in every handler body, each use of os.Stdout or
// os.Stderr and each call to fmt.Print, fmt.Printf, fmt.Println, print or
// println. Function literals nested in a handler are part of it; functions
// the handler calls are not.
func checkWrites(pass *analysis.Pass, files []*ast.File) {
	for _, body := range cobraident.Handlers(pass, files) {
		inspected := map[ast.Expr]bool{}
		ast.Inspect(body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if name := printCall(pass, n); name != "" {
					report(pass, n, name)
				}
				// os.Stdout.Fd() and os.Stdout.Stat() read the descriptor or the file
				// mode for a TTY or pipe check; they write nothing (design D104).
				if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && (sel.Sel.Name == "Fd" || sel.Sel.Name == "Stat") {
					inspected[ast.Unparen(sel.X)] = true
				}
			case *ast.SelectorExpr:
				if name := stdStream(pass, n); name != "" && !inspected[n] {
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
	switch {
	case objident.Builtin(pass.TypesInfo, call, "print"):
		return "print"
	case objident.Builtin(pass.TypesInfo, call, "println"):
		return "println"
	}
	switch name := objident.PkgFunc(pass.TypesInfo, call, "fmt"); name {
	case "Print", "Printf", "Println":
		return "fmt." + name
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
