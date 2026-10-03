package typeident

import "go/types"

// SecretName is the name of go-standards §15.2's redacting type. Analyzers
// recognise that type by this name, in any package.
const SecretName = "Secret"

// Is reports whether t, after unaliasing, is the named type path.name.
func Is(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Pkg() != nil && obj.Pkg().Path() == path && obj.Name() == name
}

// IsOrPtr reports whether t is path.name or a pointer to it, looking
// through aliases on both sides of the pointer.
func IsOrPtr(t types.Type, path, name string) bool {
	if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return Is(t, path, name)
}

// IsError reports whether t is the predeclared error type, or an alias of it.
// A named type whose underlying type is error, and a concrete type that
// implements error, are not.
func IsError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}
