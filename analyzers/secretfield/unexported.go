package secretfield

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// checkUnexportedSecret reports a struct type holding a Secret in an
// unexported field when its value method set lacks Format or LogValue: fmt
// and slog cannot reach the field's own redacting methods.
func checkUnexportedSecret(pass *analysis.Pass, tn *types.TypeName) {
	st, ok := tn.Type().Underlying().(*types.Struct)
	if !ok {
		return
	}
	var field *types.Var
	for f := range st.Fields() {
		if f.Exported() {
			continue
		}
		t := types.Unalias(f.Type())
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
		if isSecret(t) {
			field = f
			break
		}
	}
	if field == nil {
		return
	}
	mset := types.NewMethodSet(tn.Type())
	if hasFormat(mset, tn.Pkg()) && hasLogValue(mset, tn.Pkg()) {
		return
	}
	pass.Reportf(tn.Pos(), "struct %s holds a Secret in unexported field %s; fmt and slog bypass its redaction, so implement Format and LogValue on %s (go-standards §15.2)", tn.Name(), field.Name(), tn.Name())
}

// hasFormat reports whether mset has Format(fmt.State, rune).
func hasFormat(mset *types.MethodSet, pkg *types.Package) bool {
	sig := methodSig(mset, pkg, "Format")
	return sig != nil && sig.Params().Len() == 2 && sig.Results().Len() == 0 &&
		typeident.Is(sig.Params().At(0).Type(), "fmt", "State") &&
		types.Identical(sig.Params().At(1).Type(), types.Typ[types.Rune])
}

// hasLogValue reports whether mset has LogValue() slog.Value.
func hasLogValue(mset *types.MethodSet, pkg *types.Package) bool {
	sig := methodSig(mset, pkg, "LogValue")
	return sig != nil && sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
		typeident.Is(sig.Results().At(0).Type(), "log/slog", "Value")
}

// methodSig returns the signature of method name in mset, or nil.
func methodSig(mset *types.MethodSet, pkg *types.Package, name string) *types.Signature {
	sel := mset.Lookup(pkg, name)
	if sel == nil {
		return nil
	}
	sig, _ := sel.Type().(*types.Signature)
	return sig
}
