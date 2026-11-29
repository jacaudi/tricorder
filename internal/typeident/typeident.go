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

// ReceiverBase returns the receiver base type of a receiver of type t, as
// its generic origin, and the alias t is spelled through, if any. t is T, *T,
// or an alias of either (type P = *T); a pointer is stripped once. The base is
// nil when that leaves no named type.
func ReceiverBase(t types.Type) (*types.Named, *types.Alias) {
	ptr, stripped := t.(*types.Pointer)
	if stripped {
		t = ptr.Elem()
	}
	alias, _ := t.(*types.Alias)
	t = types.Unalias(t)
	if ptr, ok := t.(*types.Pointer); ok && !stripped {
		t = types.Unalias(ptr.Elem())
	}
	named, ok := t.(*types.Named)
	if !ok {
		return nil, alias
	}
	return named.Origin(), alias
}

// IsContext reports whether t, after unaliasing, is context.Context. A
// defined type over it is not.
func IsContext(t types.Type) bool { return Is(t, "context", "Context") }

// IsError reports whether t is the predeclared error type, or an alias of it.
// A named type whose underlying type is error, and a concrete type that
// implements error, are not.
func IsError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

// ImplementsError reports whether t or *t implements the predeclared error
// interface.
func ImplementsError(t types.Type) bool {
	errType, ok := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	if !ok {
		return false
	}
	return types.Implements(t, errType) || types.Implements(types.NewPointer(t), errType)
}

// MakeKind returns "slice", "map" or "chan" when t's underlying type is one,
// which make builds, and "" otherwise. A type parameter's underlying type is
// its constraint interface, so it is not one.
func MakeKind(t types.Type) string {
	switch t.Underlying().(type) {
	case *types.Slice:
		return "slice"
	case *types.Map:
		return "map"
	case *types.Chan:
		return "chan"
	}
	return ""
}

// Nillable reports whether t's underlying type is a pointer, map, slice,
// channel or function: a concrete type with a nil value. Interfaces and type
// parameters are not.
func Nillable(t types.Type) bool {
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Map, *types.Slice, *types.Chan, *types.Signature:
		return true
	}
	return false
}
