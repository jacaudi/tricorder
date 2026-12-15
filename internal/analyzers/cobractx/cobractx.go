package cobractx

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports context.Background and context.TODO calls in cobra
// command handlers.
var Analyzer = &analysis.Analyzer{
	Name: "cobractx",
	Doc: `reports a cobra handler that calls context.Background or context.TODO instead of cmd.Context()

(Google Go best practices: complex command-line interfaces)`,
	URL: rulesurl.TR("cobractx"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, body := range cobraident.Handlers(pass, scope.Files(pass, false)) {
		ast.Inspect(body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if name := rootContext(pass, call); name != "" {
				pass.Reportf(call.Pos(), "command handler calls context.%s(); use cmd.Context(), or context.WithoutCancel(cmd.Context()) for work that must outlive cancellation (Google Go best practices: complex command-line interfaces)", name)
			}
			return true
		})
	}
	return nil, nil
}

// rootContext returns "Background" or "TODO" when call invokes that function
// of package context, and "" otherwise.
func rootContext(pass *analysis.Pass, call *ast.CallExpr) string {
	switch name := objident.PkgFunc(pass.TypesInfo, call, "context"); name {
	case "Background", "TODO":
		return name
	default:
		return ""
	}
}
