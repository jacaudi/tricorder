package persistflag

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/flagident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/varident"
)

// Analyzer reports flags defined on a command's persistent flag set other
// than json, verbose, config and log-format.
var Analyzer = &analysis.Analyzer{
	Name: "persistflag",
	Doc: `reports a persistent cobra flag other than json, verbose, config and log-format

Persistent cobra flag other than json, verbose, config and log-format → define
it with cmd.Flags()

(go-standards §6, §7)`,
	URL: rulesurl.TR("persistflag"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			var body *ast.BlockStmt // the enclosing function's body; nil in a package-level initializer
			if fd, ok := decl.(*ast.FuncDecl); ok {
				body = fd.Body
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					check(pass, body, call)
				}
				return true
			})
		}
	}
	return nil, nil
}

func check(pass *analysis.Pass, body *ast.BlockStmt, call *ast.CallExpr) {
	name, _, ok := flagident.Definer(pass, call)
	if !ok {
		return
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || !isPersistent(pass, body, sel.X) {
		return
	}
	if s, ok := constident.String(pass.TypesInfo, name); ok && !isGlobalConcern(s) {
		pass.Reportf(name.Pos(), "persistent flag %q is not a global concern; define it with cmd.Flags() (go-standards §6)", s)
	}
}

// isGlobalConcern reports whether name is one of the flags go-standards §6
// allows on a persistent flag set (design D80).
func isGlobalConcern(name string) bool {
	switch name {
	case "json", "verbose", "config", "log-format":
		return true
	default:
		return false
	}
}

// isPersistent reports whether flagSet is a command's persistent flag set:
// a call to cobra.Command's PersistentFlags method, or a local variable
// whose only assignment in body is such a call. A flag set that arrives as a
// parameter, or sits in a field or a package-level variable, is not
// decidable here. body is nil in a package-level initializer, where only the
// direct call is decided (design D99).
func isPersistent(pass *analysis.Pass, body *ast.BlockStmt, flagSet ast.Expr) bool {
	if id, ok := ast.Unparen(flagSet).(*ast.Ident); ok {
		v, isVar := pass.TypesInfo.Uses[id].(*types.Var)
		if !isVar || body == nil {
			return false
		}
		flagSet = varident.SoleValue(pass.TypesInfo, body, v) // nil when v's value is not known
	}
	call, ok := ast.Unparen(flagSet).(*ast.CallExpr)
	if !ok {
		return false
	}
	// The method's own receiver is checked, so a call through a struct that
	// embeds a command counts: it is the embedded command's flag set.
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Name() != "PersistentFlags" {
		return false
	}
	recv := fn.Signature().Recv()
	return recv != nil && cobraident.IsCommand(recv.Type())
}
