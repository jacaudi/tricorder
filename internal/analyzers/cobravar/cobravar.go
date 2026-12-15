package cobravar

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports package-level variables of type cobra.Command or
// *cobra.Command.
var Analyzer = &analysis.Analyzer{
	Name: "cobravar",
	Doc: `reports a package-level cobra.Command variable

Package-level cobra.Command / *cobra.Command var → build it in a newXxxCmd()
constructor

(go-standards §6)`,
	URL: rulesurl.TR("cobravar"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					obj := pass.TypesInfo.Defs[name]
					if name.Name == "_" || obj == nil || !cobraident.IsCommand(obj.Type()) {
						continue
					}
					pass.Reportf(name.Pos(), "package-level cobra command var %s; build it in a newXxxCmd() constructor (go-standards §6)", name.Name)
				}
			}
		}
	}
	return nil, nil
}
