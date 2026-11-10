package localiface

import (
	"fmt"
	"go/types"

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
repository that disables it still gets this rule on every interface. ifaceowner
defers to this rule on the interfaces it reports, while this rule is enabled,
so an exported interface only an unexported function returns is reported once.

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
	for _, obj := range m.Defs() {
		iface, ok := obj.(*types.TypeName)
		if !ok || !m.ExportedInterface(iface) || !m.LocalOnly(iface) {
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
