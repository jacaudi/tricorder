package modcheck

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// definition is one declared object and the package variant it was seen in.
type definition struct {
	pkg *packages.Package
	obj types.Object
}

// collectDefs lists every declared object once across variants, the first
// variant seen winning: packages are in ID order, so a declaration in a
// non-test file comes from the plain package and one in a _test.go file from
// its test variant. Objects are in position order within a package.
func (m *Module) collectDefs() []definition {
	var defs []definition
	seen := map[string]bool{}
	for _, pkg := range m.Pkgs {
		objs := make([]types.Object, 0, len(pkg.TypesInfo.Defs))
		for _, obj := range pkg.TypesInfo.Defs {
			if obj != nil { // the package clause's name has no object
				objs = append(objs, obj)
			}
		}
		slices.SortFunc(objs, func(a, b types.Object) int { return cmp.Compare(a.Pos(), b.Pos()) })
		for _, obj := range objs {
			if key := m.Key(obj.Pos()); !seen[key] {
				seen[key] = true
				defs = append(defs, definition{pkg, obj})
			}
		}
	}
	return defs
}

// Defs iterates each declared object of the module once (types, functions,
// variables, fields, parameters, at any scope), with the package variant it
// is taken from: the plain package for a declaration in a non-test file, the
// test variant for one in a _test.go file. The order is deterministic.
func (m *Module) Defs() iter.Seq2[*packages.Package, types.Object] {
	return func(yield func(*packages.Package, types.Object) bool) {
		for _, d := range m.defs {
			if !yield(d.pkg, d.obj) {
				return
			}
		}
	}
}

// Plain iterates the module's plain packages, without test variants and
// external test packages, in ID order.
func (m *Module) Plain() iter.Seq[*packages.Package] {
	return func(yield func(*packages.Package) bool) {
		for _, p := range m.Pkgs {
			if !variant(p) && !yield(p) {
				return
			}
		}
	}
}

// RelPath returns the import path of a module package relative to the module
// path, slash-separated; "" for the package at the module root.
func (m *Module) RelPath(pkgPath string) string {
	return strings.TrimPrefix(strings.TrimPrefix(pkgPath, m.Path), "/")
}

// Clause returns where a finding about the package p as a whole goes: the
// package clause of its doc.go, the file §11.2 puts the package doc in, else
// of its first non-generated file. ok is false when every file is generated.
func (m *Module) Clause(p *packages.Package) (pos token.Position, ok bool) {
	for _, f := range p.Syntax {
		name := m.Fset.File(f.FileStart).Name()
		if m.generated[name] {
			continue
		}
		if !ok || filepath.Base(name) == "doc.go" {
			pos, ok = m.Fset.Position(f.Package), true
		}
	}
	return pos, ok
}

// Key returns D236's identity of a declaration: its file:line:col from
// Fset.PositionFor(pos, false), so //line directives are ignored. A package
// and its test variant type-check the same source twice and give each
// declaration two types.Objects, but one Key.
func (m *Module) Key(pos token.Pos) string {
	return m.Fset.PositionFor(pos, false).String()
}

// Importable reports whether other modules can import pkg: its path has no
// internal element and it is not package main.
func (*Module) Importable(pkg *types.Package) bool {
	_, internal := internalParent(pkg.Path())
	return pkg.Name() != "main" && !internal
}

// CanImport reports whether the package from may import the package to: it is
// not package main, and Go's internal rule allows it. A package may use itself.
func (*Module) CanImport(from, to *types.Package) bool {
	if from.Path() == to.Path() {
		return true
	}
	if to.Name() == "main" {
		return false
	}
	parent, internal := internalParent(to.Path())
	return !internal || parent == "" || from.Path() == parent || strings.HasPrefix(from.Path(), parent+"/")
}

// internalParent returns the path whose subtree may import path under Go's
// internal rule: the parent of its last internal element, "" when that is the
// first. ok is false when path has no internal element. cmd/go's findInternal
// (cmd/go/internal/load/pkg.go) takes the last element as well.
func internalParent(path string) (parent string, ok bool) {
	elems := strings.Split(path, "/")
	for i, e := range slices.Backward(elems) {
		if e == "internal" {
			return strings.Join(elems[:i], "/"), true
		}
	}
	return "", false
}

// source returns the bytes of a file go/packages loaded, read once.
func (m *Module) source(name string) ([]byte, error) {
	if b, ok := m.src[name]; ok {
		return b, nil
	}
	b, err := os.ReadFile(name) //nolint:gosec // G304: name is a file go/packages loaded, never user input
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	m.src[name] = b
	return b, nil
}

// indexGeneratedLines records where each line of the generated file f prints:
// its position with //line directives applied. A generator that emits //line
// (goyacc, cgo) moves its code into other file names, and §4.1 puts no finding
// in generated code however it prints.
func (m *Module) indexGeneratedLines(f *ast.File) {
	tf := m.Fset.File(f.FileStart)
	for line := 1; line <= tf.LineCount(); line++ {
		p := tf.PositionFor(tf.LineStart(line), true)
		m.genLines[p.Filename+":"+strconv.Itoa(p.Line)] = true
	}
}

// inGenerated reports whether pos, as printed, is on a line of generated code.
func (m *Module) inGenerated(pos token.Position) bool {
	return m.genLines[pos.Filename+":"+strconv.Itoa(pos.Line)]
}
