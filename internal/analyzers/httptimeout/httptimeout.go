package httptimeout

import (
	"go/ast"
	"go/constant"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

const message = "http.Client without a Timeout waits forever on a stalled server; set Timeout (go-standards §15.1)"

// Analyzer reports http.Client composite literals with no or a zero Timeout.
var Analyzer = &analysis.Analyzer{
	Name: "httptimeout",
	Doc: `reports an http.Client literal without a Timeout

(go-standards §15.1)`,
	URL: rulesurl.TR("httptimeout"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && typeident.IsOrPtr(pass.TypesInfo.TypeOf(lit), "net/http", "Client") {
				check(pass, lit)
			}
			return true
		})
	}
	return nil, nil
}

func check(pass *analysis.Pass, lit *ast.CompositeLit) {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return // positional literal: vet composites reports it; nothing to judge here
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "Timeout" {
			continue
		}
		if v := pass.TypesInfo.Types[kv.Value].Value; v != nil && constant.Sign(v) <= 0 {
			pass.Reportf(key.Pos(), message)
		}
		return
	}
	pass.Reportf(lit.Pos(), message)
}
