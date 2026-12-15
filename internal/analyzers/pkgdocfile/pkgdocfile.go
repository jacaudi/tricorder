package pkgdocfile

import (
	"path/filepath"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/docident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// docFile is the file a package doc comment belongs in.
const docFile = "doc.go"

// Analyzer reports a package doc comment in a file other than doc.go.
var Analyzer = &analysis.Analyzer{
	Name: "pkgdocfile",
	Doc: `reports a package doc comment in a file other than doc.go

A non-test file whose package clause carries a doc comment, where the file is
not named doc.go → one diagnostic per file, at the doc comment. package main is
included and a single-file package is not exempt (D157). Generated files are
skipped. Test files are not read: an external _test package's doc is not a
package doc. A directive-only comment group (//nolint:x above the package
clause) is not a doc comment.

(go-standards §11.2)`,
	URL: rulesurl.TR("pkgdocfile"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range docident.PackageDocs(scope.Files(pass, false)) {
		if name := filepath.Base(pass.Fset.File(f.Package).Name()); name != docFile {
			pass.Reportf(f.Doc.Pos(), "package doc is in %s; move it to %s (go-standards §11.2)", name, docFile)
		}
	}
	return nil, nil
}
