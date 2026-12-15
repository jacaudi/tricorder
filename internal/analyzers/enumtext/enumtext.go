package enumtext

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/enumident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports exported sequential iota enums that lack MarshalText or
// UnmarshalText.
var Analyzer = &analysis.Analyzer{
	Name: "enumtext",
	Doc: `reports an exported iota enum without MarshalText and UnmarshalText

Exported sequential iota enum outside package main without MarshalText /
UnmarshalText

(go-standards §4.2)`,
	URL: rulesurl.TR("enumtext"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil // nothing can import package main, so "exported" says nothing there
	}
	reported := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			tn := enumident.EnumType(pass, gd)
			if tn == nil || !tn.Exported() || reported[tn] {
				continue
			}
			reported[tn] = true
			if missing := missingMethods(tn); missing != "" {
				pass.Reportf(tn.Pos(), "iota enum %s lacks %s; implement encoding.TextMarshaler and TextUnmarshaler so every encoding carries the name (go-standards §4.2)", tn.Name(), missing)
			}
		}
	}
	return nil, nil
}

// missingMethods names the text methods tn lacks: MarshalText in its value
// method set and UnmarshalText in its pointer method set. It returns "" when
// both are present.
func missingMethods(tn *types.TypeName) string {
	marshal := hasMethod(types.NewMethodSet(tn.Type()), tn.Pkg(), "MarshalText", isMarshalText)
	unmarshal := hasMethod(types.NewMethodSet(types.NewPointer(tn.Type())), tn.Pkg(), "UnmarshalText", isUnmarshalText)
	switch {
	case !marshal && !unmarshal:
		return "MarshalText and UnmarshalText"
	case !marshal:
		return "MarshalText"
	case !unmarshal:
		return "UnmarshalText"
	default:
		return ""
	}
}

// hasMethod reports whether mset has a method name whose signature satisfies
// ok.
func hasMethod(mset *types.MethodSet, pkg *types.Package, name string, ok func(*types.Signature) bool) bool {
	sel := mset.Lookup(pkg, name)
	if sel == nil {
		return false
	}
	sig, isSig := sel.Type().(*types.Signature)
	return isSig && ok(sig)
}

// isMarshalText reports whether sig is func() ([]byte, error).
func isMarshalText(sig *types.Signature) bool {
	return sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
		isByteSlice(sig.Results().At(0).Type()) && typeident.IsError(sig.Results().At(1).Type())
}

// isUnmarshalText reports whether sig is func([]byte) error. A variadic
// UnmarshalText(...byte) has the same parameter type in go/types but does not
// implement encoding.TextUnmarshaler.
func isUnmarshalText(sig *types.Signature) bool {
	return sig.Params().Len() == 1 && !sig.Variadic() && sig.Results().Len() == 1 &&
		isByteSlice(sig.Params().At(0).Type()) && typeident.IsError(sig.Results().At(0).Type())
}

func isByteSlice(t types.Type) bool {
	return types.Identical(t, types.NewSlice(types.Typ[types.Byte]))
}
