package localiface

import (
	"fmt"
	"go/types"
	"slices"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the localiface rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "localiface",
		Doc: `reports an exported interface that only its own package uses

Google style (interfaces): keep an interface unexported if it is only used
internally. Unexport it, and export it when another package needs to name it.

Reported at the interface's name when its own package references it at least
once, no other package of the module references it (production or test, the
package's own external _test package included), it appears nowhere in the
package's exported API, and singleimpl's condition does not hold. In an
importable package (no internal path element, not package main) the message
adds that unexporting breaks modules that name it.

The exported API is computed on types, conservatively: the signatures of
exported package-level functions; the types of exported variables; and, for
every package-level named or alias type, exported or not (an exported alias of
an unnamed struct included), the type of each of its exported fields and of
every embedded field, exported or not (so the type arguments of an unexported
generic embedded type are walked), the underlying type of a named type that is
neither a struct nor an interface (type Walkers []W), the signature of every
exported method in the method sets of the type and its pointer (promoted
methods included), the embedded types of an exported interface, and the
type-parameter constraints of exported generics. An unexported type counts
because a client reaches its exported fields and methods through an exported
constructor, variable or embedding. The interface is in the API when it occurs
anywhere inside one of those types: as a parameter, result, field, element,
key, type argument, embedded interface or constraint.

Not reported: generic interfaces, constraints (interfaces with type terms),
empty interfaces, interfaces declared in a _test.go file or a function body,
aliases of an interface, unexported interfaces, an interface that nothing
references (it is unused, not used only internally), an interface in the
exported API, and an interface that singleimpl reports (one implementation in
the module). The last exemption holds only while singleimpl is enabled, so a
repository that disables it still gets this rule on every interface.

Known false positives: an exported interface that other modules name; a
package's "used only internally" cannot see them. Suppress with
//tricorder:ignore localiface // <why>.

Known miss: an interface that appears only in an unexported type (its exported
method, its underlying type, or a type argument of an embedded field) that no
exported API reaches is not reported.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	for pkg, obj := range m.Defs() {
		iface, ok := obj.(*types.TypeName)
		if !ok || !m.ExportedInterface(iface) || !onlyOwnPackage(m, iface) || inAPI(pkg.Types, iface) {
			continue
		}
		// D242: singleimpl's condition takes the interface, while singleimpl
		// runs. The rule name is a literal because rule packages never import
		// one another.
		if _, single := m.SingleImpl(iface); single && m.Enabled("singleimpl") {
			continue
		}
		msg := fmt.Sprintf("exported interface %s is used only inside package %s; unexport it", iface.Name(), iface.Pkg().Name())
		if m.Importable(iface.Pkg()) {
			msg += " unless other modules use it: unexporting breaks modules that name it"
		}
		findings = append(findings, modcheck.Finding{
			Pos:     m.Fset.Position(iface.Pos()),
			Message: msg + " (Google style: interfaces)",
		})
	}
	return findings
}

// onlyOwnPackage reports whether iface's own package references it and no
// other package does. The package's in-package tests are its own package; its
// external _test package is another. References lists only packages with at
// least one reference.
func onlyOwnPackage(m *modcheck.Module, iface *types.TypeName) bool {
	refs := m.References(iface)
	return len(refs) == 1 && refs[iface.Pkg().Path()] > 0
}

// inAPI reports whether iface occurs in the exported API of pkg, the plain
// package that declares it (D241). Constants are not walked: a constant's type
// cannot mention an interface. iface's own declaration is not walked: naming
// itself in its own method does not expose it, as References ignores such a use.
func inAPI(pkg *types.Package, iface *types.TypeName) bool {
	f := finder{iface}
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		var exposed []types.Type
		switch obj := scope.Lookup(name).(type) {
		case *types.Func, *types.Var:
			if obj.Exported() {
				exposed = []types.Type{obj.Type()}
			}
		case *types.TypeName:
			if obj != iface {
				exposed = reachable(obj)
			}
		}
		if slices.ContainsFunc(exposed, f.in) {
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
// is entered here, because in does not enter a named type) and, for an exported
// generic or interface, its constraints and embedded types. Promoted fields of
// a type declared in this package need no walk of their own: it is itself a
// package-level type walked here. The method set already holds promoted
// methods.
func reachable(tn *types.TypeName) []types.Type {
	t := tn.Type()
	var out []types.Type
	if tn.Exported() {
		out = modcheck.Constraints(typeParams(t))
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

// finder looks for one interface inside types. The objects compared come from
// one package's type universe, the plain package's, so identity is enough
// (D236 keys exist for objects across test variants).
type finder struct{ target *types.TypeName }

// in reports whether the interface occurs anywhere inside t. A named type is
// not entered, only its type arguments: reachable walks the underlying type of
// each package-level type, and a type of another package cannot name this one.
// That is also why the walk ends on a recursive type.
func (f finder) in(t types.Type) bool {
	if n, ok := t.(*types.Named); ok && n.Obj() == f.target {
		return true
	}
	return slices.ContainsFunc(modcheck.Children(t), f.in)
}
