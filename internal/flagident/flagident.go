package flagident

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/typeident"
)

const pflagPath = "github.com/spf13/pflag"

// Definer returns the name and shorthand arguments of call when call defines
// a pflag flag. A definer is a pflag.FlagSet method, or a package-level pflag
// function, whose parameters include one named name and one named usage:
// StringVarP and Bool are definers, Lookup and MarkDeprecated are not.
// shorthand is nil when the definer has no shorthand parameter.
func Definer(pass *analysis.Pass, call *ast.CallExpr) (name, shorthand ast.Expr, ok bool) {
	fn, isFunc := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !isFunc || fn.Pkg() == nil || fn.Pkg().Path() != pflagPath {
		return nil, nil, false
	}
	sig := fn.Signature()
	if recv := sig.Recv(); recv != nil && !typeident.IsOrPtr(recv.Type(), pflagPath, "FlagSet") {
		return nil, nil, false
	}
	params := sig.Params()
	if params.Len() != len(call.Args) {
		return nil, nil, false
	}
	hasUsage := false
	for i := range params.Len() {
		switch params.At(i).Name() {
		case "name":
			name = call.Args[i]
		case "shorthand":
			shorthand = call.Args[i]
		case "usage":
			hasUsage = true
		}
	}
	if name == nil || !hasUsage {
		return nil, nil, false
	}
	return name, shorthand, true
}
