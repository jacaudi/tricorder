package singleimpl

import (
	"fmt"
	"go/types"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the singleimpl rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "singleimpl",
		Doc: `reports an exported interface that has exactly one implementation in the module

Personal Go standards §12: no exported interface with a single implementation
in the module. Use the concrete type, and add the interface when a second
implementation appears.

The rule counts implementations across the whole module, test variants
included. An implementation is a named, non-generic, non-interface, non-alias
type at any scope whose method set, or its pointer's, satisfies the interface;
a struct that embeds the interface is one. Test-like types count: types
declared in a _test.go file or a generated file, and types in a package whose
name ends in "test" (the test-double package the testdouble rule advises). So
a production type plus a fake is two implementations, and is not reported.

Reported at the interface's name, with the implementation as a related
location. In an importable package (no internal path element, not package
main) the message adds that removing the interface breaks modules that name it.

Not reported: generic interfaces, constraints (interfaces with type terms),
empty interfaces, interfaces declared in a _test.go file or a function body,
aliases of an interface, unexported interfaces, and any interface with no
implementation, two or more implementations, a sole implementation that is
test-like (production code then takes a type from outside the module, which
the interface abstracts), or a sole implementation in another package that
imports the interface's package, directly or transitively (the interface
breaks an import cycle), or a sole implementation in a package the interface's
package cannot import: package main, or an internal package whose parent the
interface's package is not under (the concrete type cannot be named from the
interface's package). An implementation in the interface's own package is
never skipped by those last two clauses.

Not enforced: Google's "do not wrap RPC clients in new manual interfaces just
for the sake of abstraction or testing". A test-like sole implementation is
skipped, and intent is not visible.

Known false positives: an interface that is the product other modules
implement (Google Best Practices, interface ownership and visibility); one
in-module production implementation that production code also satisfies with
another module's type (finding those conversions needs an assignability walk
over every expression); a generic type that implements the interface is not
counted, so one non-generic plus one generic implementation reads as one;
Google's own "avoiding circular dependencies" example (plugin.Configurer
implemented by plugin.localConfig in the same package), whose cycle is
hypothetical and not visible in code. Suppress with
//tricorder:ignore singleimpl // <why>.

Known misses: a production type in a package whose name merely ends in test,
such as latest or fastest, is test-like; a generated production type that is
the sole implementation (an sqlc *Queries) is test-like, so its interface is
not reported; an implementor-side interface whose only production type sits
beside it, plus a generated mock (Go Code Review Comments' "DO NOT DO IT"
case), is not reported because the mock counts; an interface kept in a
standalone package of its own is judged by that package's imports, not its
consumers', so the visible-cycle skip can miss it. The implementation is named as
declared: a function-local type in another package reads as pkg.name, which no
code can refer to, so move it to package level before using the name.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	for _, obj := range m.Defs() {
		iface, ok := obj.(*types.TypeName)
		if !ok || !m.ExportedInterface(iface) {
			continue
		}
		// SingleImpl is D240's whole condition; it is false for a type that is
		// not package-level, so a function-local interface is never reported.
		impl, ok := m.SingleImpl(iface)
		if !ok {
			continue
		}
		name := impl.Name()
		if impl.Pkg().Path() != iface.Pkg().Path() {
			name = impl.Pkg().Name() + "." + name
		}
		msg := fmt.Sprintf("exported interface %s has one implementation in the module, %s; "+
			"use the concrete type and add the interface when a second implementation appears", iface.Name(), name)
		if m.Importable(iface.Pkg()) {
			msg += ", unless other modules use it: removing it is a breaking change for modules that name it"
		}
		findings = append(findings, modcheck.Finding{
			Pos:     m.Fset.Position(iface.Pos()),
			Message: msg + " (personal Go standards §12)",
			Related: []modcheck.Related{{Pos: m.Fset.Position(impl.Pos()), Message: "implementation " + name}},
		})
	}
	return findings
}
