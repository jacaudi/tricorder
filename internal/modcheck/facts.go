package modcheck

import (
	"go/ast"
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
	spans := m.typeSpans()
	m.refs = map[string]map[string]string{}
	for _, pkg := range m.Pkgs {
		for id, obj := range pkg.TypesInfo.Uses {
			tn, ok := obj.(*types.TypeName)
			if !ok {
				continue
			}
			decl, site := m.Key(tn.Pos()), m.Fset.PositionFor(id.Pos(), false)
			// A type that names itself in its own declaration is not referenced
			// by that (D241: an interface no code references is unused).
			if s, ok := spans[decl]; ok && s.contains(site) {
				continue
			}
			if m.refs[decl] == nil {
				m.refs[decl] = map[string]string{}
			}
			// One site is one position, however many variants type-check it.
			m.refs[decl][site.String()] = pkg.PkgPath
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
		m.cands = append(m.cands, candidate{pkg, tn, named, m.InTestFile(tn.Pos())})
	}
}

// span is a range of one file, by unadjusted byte offset.
type span struct {
	file       string
	start, end int
}

func (s span) contains(pos token.Position) bool {
	return pos.Filename == s.file && pos.Offset >= s.start && pos.Offset < s.end
}

// typeSpans returns, by declaration key, the range of each package-level type
// declaration (its whole TypeSpec).
func (m *Module) typeSpans() map[string]span {
	spans := map[string]span{}
	for _, pkg := range m.Pkgs {
		for _, f := range pkg.Syntax {
			for _, d := range f.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, s := range gd.Specs {
					ts, ok := s.(*ast.TypeSpec)
					if !ok {
						continue
					}
					start, end := m.Fset.PositionFor(ts.Pos(), false), m.Fset.PositionFor(ts.End(), false)
					spans[m.Key(ts.Name.Pos())] = span{start.Filename, start.Offset, end.Offset}
				}
			}
		}
	}
	return spans
}

// packageLevel reports whether tn is declared at package level. The interface
// facts are judged for those only: a function-local interface shares its name
// with, and must not resolve to, a package-level one.
func packageLevel(tn *types.TypeName) bool {
	return tn.Pkg() != nil && tn.Parent() == tn.Pkg().Scope()
}

// ExportedInterface reports whether tn is one of the interfaces D240 and D241
// judge: a package-level, exported, non-alias, non-generic named type whose
// underlying type is an interface with methods and no type terms, declared in
// a non-test file. singleimpl and localiface both filter by it.
func (m *Module) ExportedInterface(tn *types.TypeName) bool {
	if tn.IsAlias() || !tn.Exported() || !packageLevel(tn) || m.InTestFile(tn.Pos()) {
		return false
	}
	// A type parameter is a *types.TypeParam, not a *types.Named. So is an
	// alias with GODEBUG=gotypesalias=1, but go 1.26 still honours =0, where an
	// alias of a named interface is its *types.Named: IsAlias above stops it.
	named, ok := tn.Type().(*types.Named)
	if !ok || named.TypeParams().Len() > 0 {
		return false
	}
	it, ok := named.Underlying().(*types.Interface)
	return ok && it.IsMethodSet() && it.NumMethods() > 0
}

// InTestFile reports whether the declaration at pos is in a _test.go file, by
// the name on disk: //line directives are ignored (D236). singleimpl, localiface
// and geninst judge only declarations in non-test files.
func (m *Module) InTestFile(pos token.Pos) bool {
	return scope.IsTestFilename(m.filename(pos))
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
// iface should come from Defs. A function-local interface is looked up by name
// in its package's scope, which would find a package-level one instead, so
// Implementations, SingleImpl and References return nil (false for SingleImpl)
// for an iface that is not package-level. Both rules also filter through
// ExportedInterface, which drops such an interface first. They also return nil
// for a type that is not an interface.
func (m *Module) Implementations(iface *types.TypeName) []*types.TypeName {
	if !packageLevel(iface) {
		return nil
	}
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
// code seen in a package and in its test variant counts once. A use inside the
// interface's own type declaration (a method returning the interface itself)
// is not a reference. It returns nil for an iface that is not package-level.
func (m *Module) References(iface *types.TypeName) map[string]int {
	if !packageLevel(iface) {
		return nil
	}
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
	return m.InTestFile(obj.Pos()) || m.generated[m.filename(obj.Pos())] || testident.IsDoublePackage(obj.Pkg().Name())
}

// SingleImpl returns iface's one implementation when D240 reports the
// interface: exactly one implementation, not test-like (production code then
// takes a type from outside the module, which the interface abstracts), and
// not declared in another package that imports iface's package, directly or
// transitively, over the plain packages' imports (the interface breaks an
// import cycle), and not in a package iface's package cannot import: package
// main, or one Go's internal rule closes to it (the advice to use the concrete
// type would be impossible to follow). An implementation in iface's own
// package is never skipped by the cycle or visibility clauses. Otherwise, and
// for an iface that is not package-level, it returns nil, false.
func (m *Module) SingleImpl(iface *types.TypeName) (*types.TypeName, bool) {
	impls := m.Implementations(iface)
	if len(impls) != 1 {
		return nil, false
	}
	impl := impls[0]
	if m.TestLike(impl) || m.imports(impl.Pkg().Path(), iface.Pkg().Path()) || !m.CanImport(iface.Pkg(), impl.Pkg()) {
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
