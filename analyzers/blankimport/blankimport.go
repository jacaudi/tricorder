package blankimport

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

const (
	// embedPath is the one blank import a library may need: go:embed requires it.
	embedPath = `"embed"`
	// embedDirective starts a //go:embed directive; go requires a space or tab after it.
	embedDirective = "//go:embed"
)

// Analyzer reports a commented blank import in a non-test file of a package
// other than main.
var Analyzer = &analysis.Analyzer{
	Name: "blankimport",
	Doc: `reports a commented blank import in a library package

A blank import (_ "path") that has a doc comment or a line comment, in a
non-test file of a package other than main → one diagnostic at the import
spec. A comment above an ungrouped import declaration counts as the spec's
doc comment; a comment above a parenthesised group does not. The exception is
_ "embed" in a file with a //go:embed directive. An uncommented blank import
is revive blank-imports' and is not reported. Generated files are skipped.
Test files are not read.

(Google style: blank imports)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-blankimport",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		if f.Name.Name == "main" {
			continue
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				imp, ok := spec.(*ast.ImportSpec)
				if !ok || !isBlank(imp) || !commented(gd, imp) {
					continue
				}
				if imp.Path.Value == embedPath && hasEmbedDirective(f) {
					continue
				}
				pass.Reportf(imp.Pos(), "blank import of %s in a library package; move it to package main or a test (Google style: blank imports)", imp.Path.Value)
			}
		}
	}
	return nil, nil
}

// isBlank reports whether imp is _ "path".
func isBlank(imp *ast.ImportSpec) bool {
	return imp.Name != nil && imp.Name.Name == "_"
}

// commented reports whether imp carries a doc or line comment. The parser
// leaves a comment above an ungrouped import declaration on the declaration,
// so for one spec without parentheses that comment is the spec's doc.
func commented(gd *ast.GenDecl, imp *ast.ImportSpec) bool {
	return imp.Doc != nil || imp.Comment != nil || (!gd.Lparen.IsValid() && gd.Doc != nil)
}

// hasEmbedDirective reports whether f has a //go:embed directive.
func hasEmbedDirective(f *ast.File) bool {
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if rest, ok := strings.CutPrefix(c.Text, embedDirective); ok && (strings.HasPrefix(rest, " ") || strings.HasPrefix(rest, "\t")) {
				return true
			}
		}
	}
	return false
}
