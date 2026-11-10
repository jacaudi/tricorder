package ifaceowner

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/packages"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the ifaceowner rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "ifaceowner",
		Doc: `reports an exported interface declared beside its implementations that its package only returns

Personal Go standards §12: "Define interfaces at the consumer site, not
alongside the implementation." Go Code Review Comments: "Interfaces generally
belong in the package that uses values of the interface type, not the package
that implements those values."

Reported at the interface's name when every implementation in the module that
is not test-like is declared in the interface's own package, there is at least
one, and the package's non-test files never use the interface as the type of a
parameter, a struct field or a variable (anywhere inside that type: an element,
a type argument, a function-typed parameter) or embed it in an interface: only
as a result type, or not at all. Implementations are those of
singleimpl, and test-like ones (a _test.go file, a generated file, a package
whose name ends in "test") are not counted: a consumer's fake does not make
the interface the consumer's. An interface that no code references is
reported too, and so is one another package of the module takes as a
parameter: that package is the consumer, and the interface belongs there.

Not a use: a compile-time assertion, a blank var of the interface type (var _ I
= (*T)(nil)); a conversion, a composite literal or a type assertion in a
body; and any use in the package's own test files, because production code
decides where the interface lives. An interface whose own method takes it
(Join(n Node)) is used by every implementation, whose method takes it too.

Not reported: generic interfaces, constraints (interfaces with type terms),
empty interfaces, interfaces declared in a _test.go file or a function body,
aliases of an interface, unexported interfaces, an interface with no
implementation that is not test-like, one implemented in another package of
the module, one that singleimpl reports (exactly one implementation in the
module), and one that localiface reports (referenced inside its own package
only, outside its exported API: an exported interface that only an unexported
function returns is one). The last two exemptions hold only while singleimpl
and localiface are enabled, so a repository that disables one still gets this
rule on those interfaces and every interface gets one finding.

Not enforced: Google style's own exceptions for a project interface as a
result, which §12 marks with //nolint:ireturn: the command, chaining, factory
and strategy patterns, and encapsulation. Intent is not visible.

Known false positives: an interface that is the product other modules consume
(an io.Reader-style interface the package returns and its clients name); a
returned interface that is the pattern §12 allows (command, factory, strategy);
a producer that stores a factory of the interface (a func() I field or
variable): the factory's result is only a result, so the interface counts as
only returned; and a type that satisfies a small interface by coincidence of
method names. Suppress with //tricorder:ignore ifaceowner // <why>.

Known misses: a package that uses the interface only in one of its own test
files and in no other way is judged by its production files alone, as
intended.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	for pkg, obj := range m.Defs() {
		iface, ok := obj.(*types.TypeName)
		if !ok || !m.ExportedInterface(iface) || !onlyOwnImplementations(m, iface) || usedAsInput(pkg, iface) {
			continue
		}
		// D242: singleimpl's condition takes the interface, while singleimpl
		// runs. The rule name is a literal because rule packages never import
		// one another.
		if _, single := m.SingleImpl(iface); single && m.Enabled("singleimpl") {
			continue
		}
		// D176: so does localiface's, while localiface runs, one line per
		// interface.
		if m.Enabled("localiface") && m.LocalOnly(iface) {
			continue
		}
		findings = append(findings, modcheck.Finding{
			Pos: m.Fset.Position(iface.Pos()),
			Message: fmt.Sprintf("interface %s is declared beside its implementations and only returned; "+
				"define it in the consuming package and return the concrete type (go-standards §12)", iface.Name()),
		})
	}
	return findings
}

// onlyOwnImplementations reports whether iface has at least one implementation
// that is not test-like and every such implementation is in iface's package.
func onlyOwnImplementations(m *modcheck.Module, iface *types.TypeName) bool {
	var own bool
	for _, impl := range m.Implementations(iface) {
		if m.TestLike(impl) {
			continue
		}
		if impl.Pkg().Path() != iface.Pkg().Path() {
			return false
		}
		own = true
	}
	return own
}

// usedAsInput reports whether the non-test files of pkg, the plain package
// that declares iface, use it as the type of a parameter, a field or a
// variable, anywhere inside that type.
func usedAsInput(pkg *packages.Package, iface *types.TypeName) bool {
	var used bool
	for _, f := range pkg.Syntax {
		ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				used = used || pkg.TypesInfo.Uses[id] == iface && isInput(stack)
			}
			return !used
		})
	}
	return used
}

// isInput reports whether an identifier with these ancestors is part of the type
// of a parameter, a field or a non-blank variable: the nearest field or value
// spec decides, a result field of a function type being the one way to only
// return the interface. An identifier in no field or value spec (a conversion,
// a composite literal or a type assertion in a body) is not a use.
func isInput(stack []ast.Node) bool {
	for i, n := range slices.Backward(stack) {
		switch n := n.(type) {
		case *ast.Field:
			if i < 2 {
				return true
			}
			ft, ok := stack[i-2].(*ast.FuncType)
			return !ok || ft.Results != stack[i-1]
		case *ast.ValueSpec:
			return slices.ContainsFunc(n.Names, func(id *ast.Ident) bool { return id.Name != "_" })
		}
	}
	return false
}
