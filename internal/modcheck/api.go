package modcheck

import (
	"go/types"
	"slices"
)

// LocalOnly reports whether localiface's whole condition holds for iface, an
// ExportedInterface: its own package references it at least once, no other
// package of the module does, it is not in the package's exported API
// (inExportedAPI), and singleimpl does not report it while singleimpl runs
// (D242). localiface reports exactly these interfaces; ifaceowner defers to it
// for them (D176), so neither rule copies the condition. The rule name is a
// literal because rule packages never import one another.
func (m *Module) LocalOnly(iface *types.TypeName) bool {
	// The package's in-package tests are its own package; its external _test
	// package is another. References lists only packages with at least one
	// reference.
	refs := m.References(iface)
	if len(refs) != 1 || refs[iface.Pkg().Path()] == 0 || inExportedAPI(iface) {
		return false
	}
	_, single := m.SingleImpl(iface)
	return !single || !m.Enabled("singleimpl")
}

// inExportedAPI reports whether iface occurs in the exported API of its own
// package, the plain package that declares it (D241). Constants are not
// walked: a constant's type cannot mention an interface. iface's own
// declaration is not walked: naming itself in its own method does not expose
// it, as References ignores such a use.
//
// The exported API is computed on types, conservatively: the signatures of
// exported package-level functions; the types of exported variables; and, for
// every package-level named or alias type, exported or not, the type of each
// of its exported fields and of every embedded field, the underlying type of a
// named type that is neither a struct nor an interface, the signature of every
// exported method in the method sets of the type and its pointer (promoted
// methods included), the embedded types of an exported interface, and the
// type-parameter constraints of exported generics. An unexported type counts
// because a client reaches its exported fields and methods through an
// exported constructor, variable or embedding. The interface is in the API
// when it occurs anywhere inside one of those types: as a parameter, result,
// field, element, key, type argument, embedded interface or constraint.
func inExportedAPI(iface *types.TypeName) bool {
	pkgScope := iface.Pkg().Scope()
	for _, name := range pkgScope.Names() {
		var exposed []types.Type
		switch obj := pkgScope.Lookup(name).(type) {
		case *types.Func, *types.Var:
			if obj.Exported() {
				exposed = []types.Type{obj.Type()}
			}
		case *types.TypeName:
			if obj != iface {
				exposed = reachable(obj)
			}
		}
		if slices.ContainsFunc(exposed, func(t types.Type) bool { return occursIn(iface, t) }) {
			return true
		}
	}
	return false
}

// reachable returns the types a client of the package reaches through the
// package-level type tn: its exported fields and every embedded field (a
// field promoted through an embedded generic type is reached through its type
// arguments), its exported methods, an underlying type that is neither a struct
// nor an interface (a defined func, slice, map, channel, array or pointer type
// is entered here, because occursIn does not enter a named type) and, for an
// exported generic or interface, its constraints and embedded types. Promoted
// fields of a type declared in this package need no walk of their own: it is
// itself a package-level type walked here. The method set already holds
// promoted methods.
func reachable(tn *types.TypeName) []types.Type {
	t := tn.Type()
	var out []types.Type
	if tn.Exported() {
		out = Constraints(typeParams(t))
		if it, ok := t.Underlying().(*types.Interface); ok {
			out = slices.AppendSeq(out, it.EmbeddedTypes())
		}
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for fld := range u.Fields() {
			if fld.Exported() || fld.Embedded() {
				out = append(out, fld.Type())
			}
		}
	case *types.Interface: // its embedded types are above, its methods below
	default:
		out = append(out, u)
	}
	// The method set of T lacks the pointer-receiver methods, and that of *T
	// lacks an interface's methods.
	for _, recv := range []types.Type{t, types.NewPointer(t)} {
		for sel := range types.NewMethodSet(recv).Methods() {
			if sel.Obj().Exported() {
				out = append(out, sel.Obj().Type())
			}
		}
	}
	return out
}

// typeParams returns the type parameters of a generic named type or alias.
func typeParams(t types.Type) *types.TypeParamList {
	switch t := t.(type) {
	case *types.Named:
		return t.TypeParams()
	case *types.Alias:
		return t.TypeParams()
	}
	return nil
}

// occursIn reports whether the interface occurs anywhere inside t. A named type
// is not entered, only its type arguments: reachable walks the underlying type
// of each package-level type, and a type of another package cannot name this
// one. That is also why the walk ends on a recursive type. The objects compared
// come from one package's type universe, the plain package's, so identity is
// enough (D236 keys exist for objects across test variants).
func occursIn(iface *types.TypeName, t types.Type) bool {
	if n, ok := t.(*types.Named); ok && n.Obj() == iface {
		return true
	}
	return slices.ContainsFunc(Children(t), func(c types.Type) bool { return occursIn(iface, c) })
}
