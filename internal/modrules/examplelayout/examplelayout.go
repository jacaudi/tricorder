package examplelayout

import (
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// New returns the examplelayout rule.
func New() modcheck.Rule {
	return modcheck.Rule{
		Name: "examplelayout",
		Doc: `reports an example under examples/ that is not package main in the main module with a README

Personal Go standards §2: "Larger runnable programs live in examples/<name>/ as
package main inside the main module — no nested go.mod"; §11.4: each example
"Has a short README explaining what it demonstrates." (D24.)

Reported, for the examples/ directory at the module root:
  - the go.mod of every nested module in it (examples/ itself included), at
    its first line: go build, go test and go vet ./... skip a nested module,
    so its code escapes every check; a module nested in that one is not
    reported, and the go command's own skips apply (testdata/ and directories
    starting with . or _ are not walked);
  - a package directly in examples/<name>/ that is not package main, and one
    whose directory has no README.md, at the package clause of its doc.go
    (else of its first non-generated file).

Not reported: a package deeper than examples/<name>/ (a helper of an
example), a package in examples/ itself, and a directory with no Go package.

A go.mod finding cannot be suppressed: //tricorder:ignore lives in Go files,
and D24 is the owner's decision. Suppress the others with
//tricorder:ignore examplelayout // <why>.`,
		Run: run,
	}
}

func run(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	for p := range m.Plain() {
		rel := m.RelPath(p.PkgPath)
		name, ok := strings.CutPrefix(rel, "examples/")
		if !ok || strings.Contains(name, "/") {
			continue
		}
		pos, ok := m.Clause(p)
		if !ok {
			continue
		}
		if p.Name != "main" {
			findings = append(findings, modcheck.Finding{
				Pos:     pos,
				Message: "example " + rel + " is not package main; an example is a runnable program (go-standards §2, §11.4)",
			})
		}
		// The exact name: os.Stat would accept readme.md on a case-insensitive file system.
		entries, err := os.ReadDir(filepath.Join(m.Root, rel))
		if err != nil || !slices.ContainsFunc(entries, func(e fs.DirEntry) bool { return e.Name() == "README.md" }) {
			findings = append(findings, modcheck.Finding{
				Pos:     pos,
				Message: "example " + rel + " has no README.md; add a short one saying what it demonstrates (go-standards §11.4)",
			})
		}
	}
	return append(findings, nestedModules(m)...)
}

// nestedModules reports the go.mod of every nested module in the module's
// examples/ directory, the outermost only.
func nestedModules(m *modcheck.Module) []modcheck.Finding {
	var findings []modcheck.Finding
	root := filepath.Join(m.Root, "examples")
	// The walk enters only directories Load's go list has read (it stops at a
	// nested module), so an error is examples/ missing or a race with a change
	// to the tree, and ends the walk with what it found.
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error { //nolint:errcheck // see the comment above
		switch {
		case err != nil:
			return err
		case !d.IsDir():
			return nil
		case d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_"):
			return filepath.SkipDir
		}
		gomod := filepath.Join(path, "go.mod")
		if fi, err := os.Stat(gomod); err == nil && !fi.IsDir() {
			findings = append(findings, modcheck.Finding{
				Pos: token.Position{Filename: gomod, Line: 1, Column: 1},
				Message: filepath.ToSlash(strings.TrimPrefix(gomod, m.Root+string(filepath.Separator))) +
					" makes a nested module, which go build, go test and go vet ./... skip; " +
					"delete it to keep the example in the main module (go-standards §2, §11.4)",
			})
			return filepath.SkipDir
		}
		return nil
	})
	return findings
}
