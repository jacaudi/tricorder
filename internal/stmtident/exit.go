package stmtident

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/testident"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// exitKind names n when it is an exit: a return, or a panic call,
// runtime.Goexit or a call that stops a test.
func exitKind(info *types.Info, n ast.Node) (string, bool) {
	switch n := n.(type) {
	case *ast.ReturnStmt:
		return "return", true
	case *ast.CallExpr:
		// Goexit, and a test stop through it, run only the deferred calls. A
		// process exit (os.Exit, log.Fatal) runs none, so a defer would not help.
		if testident.Stops(info, n) || objident.PkgFunc(info, n, "runtime") == "Goexit" {
			return exprident.Print(n.Fun), true
		}
		return "panic", objident.Builtin(info, n, "panic")
	}
	return "", false
}

// Unlabel returns stmt without its labels.
func Unlabel(stmt ast.Stmt) ast.Stmt {
	for {
		ls, ok := stmt.(*ast.LabeledStmt)
		if !ok {
			return stmt
		}
		stmt = ls.Stmt
	}
}

// ProcessExit reports whether call ends the process: os.Exit, syscall.Exit,
// log.Fatal* or (*log.Logger).Fatal*. No deferred call runs, so exitKind does
// not name it.
func ProcessExit(info *types.Info, call *ast.CallExpr) bool {
	if objident.PkgFunc(info, call, "os") == "Exit" || objident.PkgFunc(info, call, "syscall") == "Exit" || isFatal(objident.PkgFunc(info, call, "log")) {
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
