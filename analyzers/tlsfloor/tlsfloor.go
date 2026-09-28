package tlsfloor

import (
	"crypto/tls"
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

const message = "tls.Config allows TLS below 1.3; set MinVersion: tls.VersionTLS13, or justify a downgrade with //nolint:tricorder // tlsfloor: <why> (go-standards §15.1)"

// Analyzer reports tls.Config literals whose MinVersion is missing or a
// constant below TLS 1.3.
var Analyzer = &analysis.Analyzer{
	Name: "tlsfloor",
	Doc:  "reports a tls.Config whose MinVersion is missing or below TLS 1.3 (go-standards §15.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-tlsfloor",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && isNamed(pass.TypesInfo.TypeOf(lit), "crypto/tls", "Config") {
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
			return // positional literal: vet composites reports it
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "MinVersion" {
			continue
		}
		v := pass.TypesInfo.Types[kv.Value].Value
		if v == nil {
			return // not a constant: cannot judge statically
		}
		if n, ok := constant.Uint64Val(v); ok && n < tls.VersionTLS13 {
			pass.Reportf(key.Pos(), message)
		}
		return
	}
	pass.Reportf(lit.Pos(), message)
}

// isNamed reports whether t, or the type t points to, is path.name. An elided
// literal inside []*T{...} has type *T.
func isNamed(t types.Type, path, name string) bool {
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}
