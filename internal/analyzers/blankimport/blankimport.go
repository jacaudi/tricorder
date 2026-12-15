package blankimport

import (
	"go/ast"
	"strconv"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/dirident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a commented blank import, or one revive skips, in a
// non-test file of a package other than main.
var Analyzer = &analysis.Analyzer{
	Name: "blankimport",
	Doc: `reports a commented blank import, or one revive skips, in a library package

A blank import (_ "path") that has a doc comment or a line comment of its own,
or that revive blank-imports skips because the previous import is a blank
import other than "embed" on the line directly above, in a non-test file of a
package other than main → one diagnostic at the import spec. The exceptions are _ "embed" in a file with a //go:embed directive and
_ "unsafe" in a file with a //go:linkname directive: moving either breaks the
build. A comment above an ungrouped import declaration is the declaration's
doc, not the spec's, and revive blank-imports reports that import and every
other uncommented one, so neither is reported here. Generated files are
skipped. Test files are not read.

(Google style: blank imports)`,
	URL: rulesurl.TR("blankimport"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		if f.Name.Name == "main" {
			continue
		}
		for i, imp := range f.Imports {
			if !isBlank(imp) || imp.Doc == nil && imp.Comment == nil && !reviveSkips(pass, f, i) {
				continue
			}
			if exempt(f, imp) {
				continue
			}
			pass.Reportf(imp.Pos(), "blank import of %s in a library package; move it to package main or a test (Google style: blank imports)", imp.Path.Value)
		}
	}
	return nil, nil
}

// isBlank reports whether imp is _ "path".
func isBlank(imp *ast.ImportSpec) bool {
	return imp.Name != nil && imp.Name.Name == "_"
}

// reviveSkips reports whether revive blank-imports skips f.Imports[i] as a
// later member of a group: the previous import is a blank import other than
// "embed" on the line directly above (revive v1.17.1 rule/blank_imports.go:
// 42-48). Revive then reports only the group's first, so each fix round would
// surface one more (C7).
func reviveSkips(pass *analysis.Pass, f *ast.File, i int) bool {
	if i == 0 {
		return false
	}
	prev := f.Imports[i-1]
	return isBlank(prev) && prev.Path.Value != `"embed"` && pass.Fset.Position(prev.Pos()).Line+1 == pass.Fset.Position(f.Imports[i].Pos()).Line
}

// exempt reports whether imp is a blank import its file cannot do without:
// "embed" for a //go:embed directive (a string or []byte variable needs it),
// "unsafe" for a //go:linkname directive. Moving either breaks the build.
func exempt(f *ast.File, imp *ast.ImportSpec) bool {
	path, err := strconv.Unquote(imp.Path.Value)
	if err != nil {
		return false
	}
	switch path {
	case "embed":
		return dirident.Go("embed", f.Comments...)
	case "unsafe":
		return dirident.Go("linkname", f.Comments...)
	}
	return false
}
