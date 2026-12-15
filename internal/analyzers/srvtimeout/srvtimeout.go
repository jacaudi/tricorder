package srvtimeout

import (
	"go/ast"
	"go/constant"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports http.Server composite literals with a missing or
// non-positive timeout.
var Analyzer = &analysis.Analyzer{
	Name: "srvtimeout",
	Doc: `reports an http.Server literal that does not set all four timeouts, or sets one to zero or less

http.Server literal without all four timeouts, or with one set ≤ 0

(go-standards §13.1)`,
	URL: rulesurl.TR("srvtimeout"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && typeident.IsOrPtr(pass.TypesInfo.TypeOf(lit), "net/http", "Server") {
				check(pass, lit)
			}
			return true
		})
	}
	return nil, nil
}

// timeoutFields returns the http.Server timeouts every literal must set, in
// the order the missing ones are listed.
func timeoutFields() []string {
	return []string{"ReadHeaderTimeout", "ReadTimeout", "WriteTimeout", "IdleTimeout"}
}

func check(pass *analysis.Pass, lit *ast.CompositeLit) {
	set := map[string]bool{}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue // http.Server has unexported fields, so another package cannot write it positionally
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		set[key.Name] = true
		if !slices.Contains(timeoutFields(), key.Name) {
			continue
		}
		if v := pass.TypesInfo.Types[kv.Value].Value; v != nil && constant.Sign(v) <= 0 {
			pass.Reportf(key.Pos(), "%s <= 0 leaves it unset (0 falls back to ReadTimeout or no limit; negative disables it); set a positive duration (go-standards §13.1)", key.Name)
		}
	}
	var missing []string
	for _, name := range timeoutFields() {
		if !set[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		pass.Reportf(lit.Pos(), "http.Server without %s; set ReadHeaderTimeout, ReadTimeout, WriteTimeout and IdleTimeout (go-standards §13.1)", strings.Join(missing, ", "))
	}
}
