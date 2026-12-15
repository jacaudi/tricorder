package secretfield

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports Secret leaks through fmt and slog, and config fields that
// should be Secrets.
var Analyzer = &analysis.Analyzer{
	Name: "secretfield",
	Doc: `reports a Secret that bypasses redaction, and a secret-named plain config field

Secret in an unexported field of a struct without Format/LogValue; %p on a
string Secret; secret-named plain field in a config struct, one with a
mapstructure, env, envconfig or koanf tag

(go-standards §15.2)`,
	URL: rulesurl.TR("secretfield"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.Assign.IsValid() {
					continue
				}
				tn, ok := pass.TypesInfo.Defs[ts.Name].(*types.TypeName)
				if !ok {
					continue
				}
				checkUnexportedSecret(pass, tn)
				checkConfigFields(pass, tn)
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				checkPercentP(pass, call)
			}
			return true
		})
	}
	return nil, nil
}

// isSecret reports whether t is a named type called Secret whose underlying
// type is string or []byte.
func isSecret(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	return ok && named.Obj().Name() == typeident.SecretName && (isString(named) || isByteSlice(named))
}

// isString reports whether t's underlying type is string.
func isString(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Kind() == types.String
}

// isByteSlice reports whether t's underlying type is []byte.
func isByteSlice(t types.Type) bool {
	return types.Identical(t.Underlying(), types.NewSlice(types.Typ[types.Byte]))
}
