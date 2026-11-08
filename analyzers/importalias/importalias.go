package importalias

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/pathident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an import path renamed inconsistently across the files of a
// package, a collision rename without the pkg suffix, and a rename that
// avoids no collision.
var Analyzer = &analysis.Analyzer{
	Name: "importalias",
	Doc: `reports inconsistent and unneeded import aliases

Three reports, each at the import spec, over every file the pass sees (test
files of the package included, generated files not; an external _test package
is a separate pass). A default name, an alias equal to the package's own name
(revive redundant-import-alias reports it when the name is also the path's last
element), _ and . are not renames.
1. An import path renamed to two or more different aliases in the package: every
   spec of that path is reported, naming the other aliases and files, so the
   result does not depend on file order.
2. A rename allowed only because the package's name is declared as a local
   identifier in the file, whose alias does not end in pkg: call it urlpkg.
3. A rename that no allowance covers: drop the alias. A rename is allowed when
   (1) the package's name collides in the file with another import's local or
   package name, with a package-level declaration, or with a predeclared
   identifier the file uses (len, new), which the import would hide; (2) the package's name
   differs from the import path's last element (a /vN or .vN suffix does not
   count); (3) the name is declared as a local identifier in the file, in which
   case report 2 applies; (4) the same alias is used for the path in another
   file where (1) to (3) hold; (5) the package's name is util, utils, common,
   misc, helper, helpers, lib, model, types, client, api, shared or v<N>. The
   parameters and results of an interface method or func type are not local
   identifiers: they scope over no code. A spec gets at most one of reports 2
   and 3.

Known false positives (D153): a pkg-suffix rename (report 2) that says more than
the collision with a local name, such as sdklog or otellog beside a local log;
the style guide says "preferred", not "must". Suppress with
//nolint:tricorder // importalias: <why>.

Known limitation: with test files off (run.tests: false, go vet, a bare
single checker) a package-level declaration made only by an in-package _test.go
file is invisible to the non-test pass, so a rename it justifies is reported as
unneeded. golangci-lint keeps only the test variant, so the shipped
configuration does not reach it.

(Google style: import renaming)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-importalias",
	Run: run,
}

// renamed is one renamed import spec and the D215 facts about it.
type renamed struct {
	spec  *ast.ImportSpec
	file  *ast.File
	path  string // the imported package's path
	alias string
	name  string // the imported package's own name
	// collides, differs and local are D215 (1), (2) and (3).
	collides, differs, local bool
}

func run(pass *analysis.Pass) (any, error) {
	var all []*renamed
	byPath := map[string][]*renamed{}
	for _, f := range scope.Files(pass, true) {
		for _, r := range fileRenames(pass, f) {
			all = append(all, r)
			byPath[r.path] = append(byPath[r.path], r)
		}
	}
	for _, r := range all {
		group := byPath[r.path]
		reportInconsistent(pass, r, group)
		reportAlias(pass, r, group)
	}
	return nil, nil
}

// fileRenames returns the renamed imports of f, with their D215 facts.
func fileRenames(pass *analysis.Pass, f *ast.File) []*renamed {
	type binding struct {
		spec        *ast.ImportSpec
		path        string
		local, name string // the file-scope name and the package's own name
	}
	var bindings []binding
	for _, s := range f.Imports {
		// A blank or dot import binds no name, so it collides with nothing.
		if pn := pkgName(pass.TypesInfo, s); pn != nil && pn.Name() != "_" && pn.Name() != "." {
			bindings = append(bindings, binding{s, pn.Imported().Path(), pn.Name(), pn.Imported().Name()})
		}
	}
	declared := declaredNames(pass.TypesInfo, f)
	var out []*renamed
	for _, b := range bindings {
		if b.local == b.name { // the default name, or an alias equal to it
			continue
		}
		collides := pass.Pkg.Scope().Lookup(b.name) != nil ||
			usesPredeclared(pass.TypesInfo, f, b.name) ||
			slices.ContainsFunc(bindings, func(o binding) bool {
				return o.spec != b.spec && (o.local == b.name || o.name == b.name)
			})
		out = append(out, &renamed{
			spec:     b.spec,
			file:     f,
			path:     b.path,
			alias:    b.local,
			name:     b.name,
			collides: collides,
			differs:  !nameMatchesPath(b.name, b.path),
			local:    declared[b.name],
		})
	}
	return out
}

// usesPredeclared reports whether f uses the predeclared identifier name, which
// an import of that name would hide: dropping the alias would break the build.
func usesPredeclared(info *types.Info, f *ast.File, name string) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		found = found || ok && objident.Predeclared(info, id, name)
		return !found
	})
	return found
}

// pkgName returns the package name s binds, or nil when it binds none.
func pkgName(info *types.Info, s *ast.ImportSpec) *types.PkgName {
	var obj types.Object
	if s.Name != nil {
		obj = info.Defs[s.Name]
	} else {
		obj = info.Implicits[s]
	}
	pn, _ := obj.(*types.PkgName)
	return pn
}

// declaredNames returns the names f declares as variables, constants, types
// or type parameters anywhere in the file. A package-level function is not
// listed: it collides through the package scope. Struct fields, methods,
// labels and imports declare names no import can collide with, and neither do
// the parameters and results of a function type with no body (an interface
// method, a func type): they scope over no code.
func declaredNames(info *types.Info, f *ast.File) map[string]bool {
	names := map[string]bool{}
	bodied := map[*ast.FuncType]bool{}
	bodiless := map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			bodied[n.Type] = n.Body != nil
		case *ast.FuncLit:
			bodied[n.Type] = true
		case *ast.FuncType:
			if !bodied[n] {
				for _, id := range signatureNames(n) {
					bodiless[id] = true
				}
			}
		case *ast.Ident:
			if bodiless[n] {
				break
			}
			switch obj := info.Defs[n].(type) {
			case *types.Var:
				if !obj.IsField() {
					names[n.Name] = true
				}
			case *types.Const, *types.TypeName:
				names[n.Name] = true
			}
		case *ast.TypeSwitchStmt:
			// The symbolic variable of x := y.(type) has no Defs entry.
			if a, ok := n.Assign.(*ast.AssignStmt); ok && a.Tok == token.DEFINE {
				if id, ok := a.Lhs[0].(*ast.Ident); ok {
					names[id.Name] = true
				}
			}
		}
		return true
	})
	return names
}

// reportInconsistent reports r when its path is renamed differently
// elsewhere in the package. group holds every renamed spec of r's path.
func reportInconsistent(pass *analysis.Pass, r *renamed, group []*renamed) {
	others := map[string][]string{} // other alias -> the files using it
	for _, o := range group {
		if o.alias != r.alias {
			others[o.alias] = append(others[o.alias], filepath.Base(pass.Fset.Position(o.file.Pos()).Filename))
		}
	}
	if len(others) == 0 {
		return
	}
	parts := make([]string, 0, len(others))
	for _, alias := range slices.Sorted(maps.Keys(others)) {
		files := slices.Sorted(slices.Values(others[alias]))
		parts = append(parts, alias+" in "+strings.Join(files, ", "))
	}
	pass.Reportf(r.spec.Pos(), "%s is imported as %s here and %s; use one name (Google style: import renaming)",
		r.spec.Path.Value, r.alias, strings.Join(parts, " and "))
}

// reportAlias reports r's missing pkg suffix or its unneeded rename. group
// holds every renamed spec of r's path.
func reportAlias(pass *analysis.Pass, r *renamed, group []*renamed) {
	switch {
	case uninformative(r.name), r.collides, r.differs:
		// Allowed by D215 (5), (1) or (2).
	case r.local:
		if !strings.HasSuffix(r.alias, "pkg") {
			pass.Reportf(r.spec.Pos(), "alias %s avoids a local name; call it %spkg (Google style: import renaming)", r.alias, r.name)
		}
	case !slices.ContainsFunc(group, func(o *renamed) bool {
		// D215 (4): another file justifies the alias. r itself has no collision
		// or local name, and differs is a property of the path, so only collides
		// and local vary between files.
		return o.alias == r.alias && (o.collides || o.local)
	}):
		pass.Reportf(r.spec.Pos(), "import %s is renamed to %s without a collision; drop the alias (Go code review comments: imports)", r.spec.Path.Value, r.alias)
	}
}

// uninformative reports whether name is one D215 (5) allows renaming: one of
// twelve generic names, or v<N>.
func uninformative(name string) bool {
	switch name {
	case "util", "utils", "common", "misc", "helper", "helpers", "lib", "model", "types", "client", "api", "shared":
		return true
	}
	n, ok := strings.CutPrefix(name, "v")
	return ok && isDigits(n)
}

// nameMatchesPath reports whether name is the last element of path, ignoring a
// /vN major-version element (N >= 2, as in math/rand/v2) and a .vN suffix
// (gopkg.in/yaml.v3).
func nameMatchesPath(name, path string) bool {
	elems := strings.Split(path, "/")
	last := elems[len(elems)-1]
	if name == last {
		return true
	}
	if i := strings.LastIndex(last, ".v"); i > 0 && isDigits(last[i+2:]) {
		return name == last[:i]
	}
	if len(elems) > 1 && pathident.IsMajorVersion(last) {
		return name == elems[len(elems)-2]
	}
	return false
}

// isDigits reports whether s is one or more ASCII digits.
func isDigits(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
}

// signatureNames returns the parameter and result names of ft.
func signatureNames(ft *ast.FuncType) []*ast.Ident {
	var ids []*ast.Ident
	for _, fl := range []*ast.FieldList{ft.Params, ft.Results} {
		if fl == nil {
			continue
		}
		for _, field := range fl.List {
			ids = append(ids, field.Names...)
		}
	}
	return ids
}
