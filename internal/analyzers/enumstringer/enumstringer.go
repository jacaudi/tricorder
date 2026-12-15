package enumstringer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/enumident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports integer types declared as a sequential iota enum that do
// not implement fmt.Stringer.
var Analyzer = &analysis.Analyzer{
	Name: "enumstringer",
	Doc: `reports an iota enum type without a String method

Sequential iota enum type without String()

(go-standards §4.2)`,
	URL: rulesurl.TR("enumstringer"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	reported := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			tn := enumident.EnumType(pass, gd)
			if tn == nil || reported[tn] || hasString(tn) {
				continue
			}
			reported[tn] = true
			pass.Reportf(tn.Pos(), "enum type %s has no String method; implement fmt.Stringer (go-standards §4.2)", tn.Name())
		}
	}
	return nil, nil
}

// hasString reports whether the type's value method set has String() string.
func hasString(tn *types.TypeName) bool {
	sel := types.NewMethodSet(tn.Type()).Lookup(tn.Pkg(), "String")
	if sel == nil {
		return false
	}
	sig, ok := sel.Type().(*types.Signature)
	if !ok || sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	return types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}
