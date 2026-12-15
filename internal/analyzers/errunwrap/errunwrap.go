package errunwrap

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports a struct error type holding a cause without Unwrap.
var Analyzer = &analysis.Analyzer{
	Name: "errunwrap",
	Doc: `reports a struct error type that holds a cause but has no Unwrap, Is or As method

Struct error type (Error() string declared on T or *T) holding a cause in an
error, []error or error-implementing field, other than a T / *T link, without
an Unwrap() error, Unwrap() []error, Is(error) bool or As(any) bool method
(declared or promoted)

(Effective Go: errors)`,
	URL: rulesurl.TR("errunwrap"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					check(pass, ts)
				}
			}
		}
	}
	return nil, nil
}

// check reports the type ts declares when it declares Error() string on T or
// *T, holds a cause, and has no Unwrap, Is or As method that reaches it. Only
// package-level types can have methods, so local type declarations are not
// visited.
func check(pass *analysis.Pass, ts *ast.TypeSpec) {
	named, ok := pass.TypesInfo.Defs[ts.Name].Type().(*types.Named) // an alias is a *types.Alias
	if !ok || !declaresError(named) || reaches(pass.Pkg, named) {
		return
	}
	if field := cause(named); field != nil {
		pass.Reportf(ts.Name.Pos(), "error type %s holds a cause in field %s but has no Unwrap method; add Unwrap() error (or []error) so errors.Is and errors.As reach it (Effective Go: errors)", ts.Name.Name, field.Name())
	}
}

// declaresError reports whether T or *T declares a method Error() string; a
// promoted Error does not count.
func declaresError(named *types.Named) bool {
	for m := range named.Methods() {
		sig := m.Signature()
		returnsString := sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
		if m.Name() == "Error" && sig.Params().Len() == 0 && returnsString {
			return true
		}
	}
	return false
}

// reaches reports whether errors.Is and errors.As can reach T's cause: T or
// *T has, declared or promoted, an Unwrap, an Is(error) bool or an As(any)
// bool method, the three methods those functions call.
func reaches(pkg *types.Package, named *types.Named) bool {
	return unwraps(pkg, named) ||
		takes(pkg, named, "Is", types.Universe.Lookup("error").Type()) ||
		takes(pkg, named, "As", types.Universe.Lookup("any").Type())
}

// takes reports whether T or *T has a method, declared or promoted, with the
// exact signature name(param) bool.
func takes(pkg *types.Package, named *types.Named, name string, param types.Type) bool {
	obj, _, _ := types.LookupFieldOrMethod(named, true, pkg, name)
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Signature()
	return sig.Params().Len() == 1 && types.Identical(sig.Params().At(0).Type(), param) &&
		sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool])
}

// unwraps reports whether T or *T has a method, declared or promoted,
// Unwrap() error or Unwrap() []error: the two errors.Is and errors.As call.
func unwraps(pkg *types.Package, named *types.Named) bool {
	obj, _, _ := types.LookupFieldOrMethod(named, true, pkg, "Unwrap")
	fn, ok := obj.(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Signature()
	if sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	res := sig.Results().At(0).Type()
	return typeident.IsError(res) || errorSlice(res)
}

// cause returns the first field of T's struct, named or embedded, of type
// error, []error or a type implementing error, skipping fields of type T or
// *T (a link in a chain of T, not a cause). It returns nil for a non-struct T.
func cause(named *types.Named) *types.Var {
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	for field := range st.Fields() {
		t := field.Type()
		if self(t, named) {
			continue
		}
		if typeident.ImplementsError(t) || errorSlice(t) {
			return field
		}
	}
	return nil
}

// self reports whether t is T or *T, in any instantiation when T is generic.
func self(t types.Type, named *types.Named) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Origin() == named
}

// errorSlice reports whether t is []error.
func errorSlice(t types.Type) bool {
	s, ok := types.Unalias(t).(*types.Slice)
	return ok && typeident.IsError(s.Elem())
}
