package cmdlayout

import (
	"go/ast"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/pathident"
)

// New returns the cmdlayout rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "cmdlayout",
		Doc: `reports a released binary's main package that is not at cmd/<binary>/ with func main in main.go

Personal Go standards §2: "cmd/<binary>/ # main.go entry points, one dir per
binary"; §6: "Root command lives in cmd/<binary>/main.go."

A released binary is a non-test package main whose import path, the module
path included, has no examples, tools, hack or internal element: the
exemption the versionvars analyzer uses. Reported once per package, at the
package clause of its doc.go (else of its first non-generated file), when the
package's directory is not directly below a directory named cmd (at any depth,
so docs/snippets/cmd/server/ passes), or else when it has no main.go that
declares func main.

Known false positives: §2 allows a justified variation, such as a module whose
only binary sits at its root. Suppress with
//tricorder:ignore cmdlayout // <why>.

Known misses: a module path with an exempt element exempts every main package
of the module.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	for p := range m.Plain() {
		if p.Name != "main" || pathident.Unreleased(p.PkgPath) {
			continue
		}
		var msg string
		elems := strings.Split(p.PkgPath, "/")
		switch {
		case len(elems) < 2 || elems[len(elems)-2] != "cmd":
			msg = " is not at cmd/<binary>/; move it to cmd/<binary>/main.go (go-standards §2, §6)"
		case !mainInMainGo(m, p):
			msg = " has no main.go that declares func main; declare func main in main.go (go-standards §6)"
		default:
			continue
		}
		if pos, ok := m.Clause(p); ok {
			findings = append(findings, modcheck.Finding{Pos: pos, Message: "main package " + p.PkgPath + msg})
		}
	}
	return findings
}

// mainInMainGo reports whether a file of p named main.go declares func main.
func mainInMainGo(m *modcheck.Module, p *packages.Package) bool {
	return slices.ContainsFunc(p.Syntax, func(f *ast.File) bool {
		return filepath.Base(m.Fset.File(f.FileStart).Name()) == "main.go" &&
			slices.ContainsFunc(f.Decls, func(d ast.Decl) bool {
				fd, ok := d.(*ast.FuncDecl)
				return ok && fd.Recv == nil && fd.Name.Name == "main"
			})
	})
}
