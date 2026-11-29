package pkgname

import (
	"cmp"
	"fmt"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/packages"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the pkgname rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "pkgname",
		Doc: `reports a package of the module whose importers declare variables with its name

Google style (best practices, shadowing): "when picking a name for your
package, avoid names that are likely to require import renaming or cause
shadowing of otherwise good variable names at the client side"; (decisions,
package names): "usercount is a better package name than count". revive's
package-naming checks a fixed list of names; this rule takes the names from
the module's own code (D206).

Reported once per package that is not package main, at the package clause of
its doc.go (else of its first non-generated file), when a package of the
module that imports it (a test variant or an external test package included)
declares a variable with its name: a local, a parameter, a named result, a
range variable or a type-switch guard, in any of its files. Struct fields do
not count; a package-level variable cannot share an import's name. Each
declaration is a related location, and the message counts them.

Known false positives: a name the module's clients rarely use, which one
declaration is weak evidence of. Suppress with
//tricorder:ignore pkgname // <why>.

Known misses: importers in other modules; a declaration in a file the build
configuration excludes.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	libs := map[string]*packages.Package{} // the module's importable packages, by path
	for p := range m.Plain() {
		if p.Name != "main" {
			libs[p.PkgPath] = p
		}
	}
	sites := shadowing(m, libs)

	var findings []modcheck.Finding
	for _, path := range slices.Sorted(maps.Keys(sites)) {
		related := sites[path]
		slices.SortFunc(related, func(a, b modcheck.Related) int {
			return cmp.Or(cmp.Compare(a.Pos.Filename, b.Pos.Filename), cmp.Compare(a.Pos.Line, b.Pos.Line), cmp.Compare(a.Pos.Column, b.Pos.Column))
		})
		pos, ok := m.Clause(libs[path])
		if !ok {
			continue
		}
		count := fmt.Sprintf("%d declarations", len(related))
		if len(related) == 1 {
			count = "1 declaration"
		}
		findings = append(findings, modcheck.Finding{
			Pos: pos,
			Message: fmt.Sprintf("package %s has the name its importers give variables (%s); "+
				"rename it so that its clients can keep the name (Google style: package names, shadowing)", libs[path].Name, count),
			Related: related,
		})
	}
	return findings
}

// shadowing returns, by the path of the package of libs it shadows, every
// variable whose name is that of a package of libs its package imports.
func shadowing(m *modcheck.Module, libs map[string]*packages.Package) map[string][]modcheck.Related {
	sites := map[string][]modcheck.Related{}
	seen := map[string]bool{}
	add := func(pkg *packages.Package, obj types.Object) {
		v, ok := obj.(*types.Var)
		if !ok || v.IsField() || seen[m.Key(v.Pos())] {
			return
		}
		for path := range pkg.Imports {
			if lib, ok := libs[path]; ok && lib.Name == v.Name() {
				seen[m.Key(v.Pos())] = true
				sites[path] = append(sites[path], modcheck.Related{Pos: m.Fset.Position(v.Pos()), Message: "variable " + v.Name()})
			}
		}
	}
	for pkg, obj := range m.Defs() {
		add(pkg, obj)
	}
	// A type-switch guard is an implicit object, one per clause; the other
	// implicit variables are unnamed parameters.
	for _, pkg := range m.Pkgs {
		for _, obj := range pkg.TypesInfo.Implicits {
			add(pkg, obj)
		}
	}
	return sites
}
