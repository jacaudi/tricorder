package modcheck

import (
	"go/types"
	"iter"
	"slices"
)

// Children returns the types that occur directly inside t, so a rule can walk
// a type without a switch of its own: the element of a pointer, slice, array
// or channel; the key and element of a map; the constraints, parameters and
// results of a signature; the fields of a struct; the methods and embedded
// types of an interface; the terms of a union; the type arguments of a named
// type (its underlying type is not entered, so a walk of a recursive type
// ends); the target of an alias. A basic type or a type parameter has none.
func Children(t types.Type) []types.Type {
	switch t := t.(type) {
	case *types.Alias:
		return []types.Type{types.Unalias(t)}
	case *types.Named:
		return slices.Collect(t.TypeArgs().Types())
	case *types.Map:
		return []types.Type{t.Key(), t.Elem()}
	case interface{ Elem() types.Type }: // pointer, slice, array and channel
		return []types.Type{t.Elem()}
	case *types.Signature:
		return slices.Concat(Constraints(t.TypeParams()), vars(t.Params().Variables()), vars(t.Results().Variables()))
	case *types.Struct:
		return vars(t.Fields())
	case *types.Interface:
		out := slices.Collect(t.EmbeddedTypes())
		for m := range t.ExplicitMethods() {
			out = append(out, m.Type())
		}
		return out
	case *types.Union:
		var out []types.Type
		for term := range t.Terms() {
			out = append(out, term.Type())
		}
		return out
	}
	return nil
}

// Constraints returns the constraint of each type parameter.
func Constraints(tps *types.TypeParamList) []types.Type {
	var out []types.Type
	for tp := range tps.TypeParams() {
		out = append(out, tp.Constraint())
	}
	return out
}

// vars returns the type of each variable.
func vars(vs iter.Seq[*types.Var]) []types.Type {
	var out []types.Type
	for v := range vs {
		out = append(out, v.Type())
	}
	return out
}
