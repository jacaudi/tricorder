package optionident

import (
	"go/types"

	"github.com/jacaudi/tricorder/internal/typeident"
)

// IsOption reports whether t is an option type declared in pkg: a named type
// whose declared underlying type is func(*S) or func(*S) error, or an
// interface whose method set is one unexported method taking *S, where S's
// underlying type is a struct. A generic type is judged by its declaration,
// not by an instantiation.
func IsOption(pkg *types.Package, t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() != pkg {
		return false
	}
	switch u := named.Origin().Underlying().(type) {
	case *types.Signature:
		return takesStructPointer(u) && (u.Results().Len() == 0 || u.Results().Len() == 1 && typeident.IsError(u.Results().At(0).Type()))
	case *types.Interface:
		if u.NumMethods() != 1 {
			return false
		}
		m := u.Method(0)
		return !m.Exported() && takesStructPointer(m.Signature())
	}
	return false
}

// takesStructPointer reports whether sig has exactly one parameter, a pointer
// to a type whose underlying type is a struct.
func takesStructPointer(sig *types.Signature) bool {
	if sig.Params().Len() != 1 {
		return false
	}
	ptr, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Pointer)
	if !ok {
		return false
	}
	_, isStruct := ptr.Elem().Underlying().(*types.Struct)
	return isStruct
}
