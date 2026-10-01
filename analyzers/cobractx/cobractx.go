package cobractx

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports context.Background and context.TODO calls in cobra
// command handlers.
var Analyzer = &analysis.Analyzer{
	Name: "cobractx",
	Doc:  "reports a cobra handler that calls context.Background or context.TODO instead of cmd.Context() (Google Go style: contexts)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobractx",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, body := range cobraident.Handlers(pass, scope.Files(pass, false)) {
		ast.Inspect(body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if name := rootContext(pass, call); name != "" {
				pass.Reportf(call.Pos(), "command handler calls context.%s(); use cmd.Context() (Google Go style: contexts)", name)
			}
			return true
		})
	}
	return nil, nil
}

// rootContext returns "Background" or "TODO" when call invokes that function
// of package context, and "" otherwise.
func rootContext(pass *analysis.Pass, call *ast.CallExpr) string {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != "context" {
		return ""
	}
	switch fn.Name() {
	case "Background", "TODO":
		return fn.Name()
	default:
		return ""
	}
}
