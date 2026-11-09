package modcheck

import (
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/testident"
)

// candidate is a type that may implement an interface (D240): a named,
// non-generic, non-interface, non-alias type at any scope.
type candidate struct {
	pkg   *packages.Package
	obj   *types.TypeName
	named *types.Named
	test  bool // declared in a _test.go file
}

// indexFacts builds, in one pass over the module, what Implementations and
// References would otherwise recompute for every interface.
func (m *Module) indexFacts() {
	m.refs = map[string]map[string]string{}
	for _, pkg := range m.Pkgs {
		for id, obj := range pkg.TypesInfo.Uses {
			tn, ok := obj.(*types.TypeName)
			if !ok {
				continue
			}
			decl := m.Key(tn.Pos())
			if m.refs[decl] == nil {
				m.refs[decl] = map[string]string{}
			}
			// One site is one position, however many variants type-check it.
			m.refs[decl][m.Key(id.Pos())] = pkg.PkgPath
		}
	}
	for pkg, obj := range m.Defs() {
		tn, ok := obj.(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		named, ok := tn.Type().(*types.Named) // a type parameter is not a Named
		if !ok || named.TypeParams().Len() > 0 {
			continue
		}
		if _, isIface := named.Underlying().(*types.Interface); isIface {
			continue
		}
		m.cands = append(m.cands, candidate{pkg, tn, named, scope.IsTestFilename(m.filename(tn.Pos()))})
	}
}

// filename returns the file pos is in, as written on disk: //line directives
// are ignored.
func (m *Module) filename(pos token.Pos) string {
	return m.Fset.PositionFor(pos, false).Filename
}

// Implementations returns the module's implementations of iface (D236,
// D240), test-like ones included, in declaration order: the named,
// non-generic, non-interface, non-alias types, at any scope, whose method
// set (or whose pointer's) satisfies the interface. A struct that embeds the
// interface is one. A type is judged in its own type universe: one declared
// in a non-test file is taken from the plain package and checked against
// iface; one declared in a _test.go file is taken from its test variant and
// checked against the interface of the same path and name in that variant's
// import closure, because a package and its test variant type-check the same
// source twice and share no types.Object.
//
// iface should come from Defs. It returns nil for a type that is not an
// interface.
func (m *Module) Implementations(iface *types.TypeName) []*types.TypeName {
	it, ok := iface.Type().Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	var impls []*types.TypeName
	for _, c := range m.cands {
		target := it
		if c.test {
			target = m.seenFrom(c.pkg.Types, iface, it)
		}
		if types.Implements(c.named, target) || types.Implements(types.NewPointer(c.named), target) {
			impls = append(impls, c.obj)
		}
	}
	return impls
}

// seenFrom returns the interface iface names as pkg sees it: the type of the
// same path and name in pkg's import closure, or def when the closure lacks
// it.
func (m *Module) seenFrom(pkg *types.Package, iface *types.TypeName, def *types.Interface) *types.Interface {
	if iface.Pkg() == nil {
		return def
	}
	tp, ok := m.closure(pkg)[iface.Pkg().Path()]
	if !ok {
		return def
	}
	tn, ok := tp.Scope().Lookup(iface.Name()).(*types.TypeName)
	if !ok {
		return def
	}
	if it, ok := tn.Type().Underlying().(*types.Interface); ok {
		return it
	}
	return def
}

// closure maps package path to the *types.Package pkg sees: pkg itself and
// everything it imports, transitively.
func (m *Module) closure(pkg *types.Package) map[string]*types.Package {
	if c, ok := m.closures[pkg]; ok {
		return c
	}
	c := map[string]*types.Package{}
	var walk func(*types.Package)
	walk = func(p *types.Package) {
		if _, ok := c[p.Path()]; ok {
			return
		}
		c[p.Path()] = p
		for _, imp := range p.Imports() {
			walk(imp)
		}
	}
	walk(pkg)
	m.closures[pkg] = c
	return c
}

// References returns how many times iface is used, by the path of the
// package that uses it (an external test package has its own path, p_test).
// The declaration is not a use. A use is one source position, so the same
// code seen in a package and in its test variant counts once.
func (m *Module) References(iface *types.TypeName) map[string]int {
	counts := map[string]int{}
	for _, path := range m.refs[m.Key(iface.Pos())] {
		counts[path]++
	}
	return counts
}

// TestLike reports whether obj is declared where D240 counts a test double:
// in a _test.go file, in a generated file, or in a package whose name ends in
// test.
func (m *Module) TestLike(obj types.Object) bool {
	file := m.filename(obj.Pos())
	return scope.IsTestFilename(file) || m.generated[file] || testident.IsDoublePackage(obj.Pkg().Name())
}

// SingleImpl returns iface's one implementation when D240 reports the
// interface: exactly one implementation, not test-like (production code then
// takes a type from outside the module, which the interface abstracts), and
// not declared in another package that imports iface's package, directly or
// transitively, over the plain packages' imports (the interface breaks an
// import cycle). An implementation in iface's own package is never skipped by
// the cycle clause. Otherwise it returns nil, false.
func (m *Module) SingleImpl(iface *types.TypeName) (*types.TypeName, bool) {
	impls := m.Implementations(iface)
	if len(impls) != 1 {
		return nil, false
	}
	impl := impls[0]
	if m.TestLike(impl) || m.imports(impl.Pkg().Path(), iface.Pkg().Path()) {
		return nil, false
	}
	return impl, true
}

// imports reports whether the plain package at from imports the package at
// to, directly or through other packages of the module or its dependencies.
func (m *Module) imports(from, to string) bool {
	start := m.plain[from]
	if start == nil {
		return false
	}
	seen := map[string]bool{from: true}
	var walk func(*packages.Package) bool
	walk = func(p *packages.Package) bool {
		for _, imp := range p.Imports {
			if imp.PkgPath == to {
				return true
			}
			if !seen[imp.PkgPath] {
				seen[imp.PkgPath] = true
				if walk(imp) {
					return true
				}
			}
		}
		return false
	}
	return walk(start)
}
