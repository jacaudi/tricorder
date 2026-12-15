package nolintdupl

import (
	"go/ast"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a //nolint:dupl that is not the twin pattern of
// go-standards §8.5.
var Analyzer = &analysis.Analyzer{
	Name: "nolintdupl",
	Doc: `reports a //nolint:dupl off the line before package, or whose reason names no twin file

A //nolint directive naming dupl (alone or in a list: //nolint:lll,dupl)
that is not on the line just before the package clause: dupl ignores
identifiers, so for twin files, its suppression covers the file, and
golangci-lint takes one there as file-wide. Or one there whose reason, the text after the
linter list, names no other .go file of the package (the twin; a file
another platform's build constraints select counts) and does
not say the shapes match by coincidence. A reason that names the twin
should also name the test that keeps the two in step; that is not
checked. A directive with a space after // is not one golangci-lint
honours, and is not checked. Generated files are skipped.

(go-standards §8.5)`,
	URL: rulesurl.TR("nolintdupl"),
	Run: run,
}

var (
	// directive is a //nolint directive: its linter list, then the reason.
	directive = regexp.MustCompile(`^//nolint:([\w,-]+)(.*)$`)
	// goFile is a file name a reason may give, such as allowlist.go.
	goFile = regexp.MustCompile(`[\w.-]+\.go\b`)
)

func run(pass *analysis.Pass) (any, error) {
	names := map[string]bool{}
	for _, f := range pass.Files {
		names[base(pass, f)] = true
	}
	for _, name := range pass.IgnoredFiles { // a platform twin: conn_darwin.go on linux
		names[filepath.Base(name)] = true
	}
	for _, f := range scope.Files(pass, true) {
		self := base(pass, f)
		pkgLine := pass.Fset.Position(f.Package).Line
		for _, group := range f.Comments {
			for _, c := range group.List {
				m := directive.FindStringSubmatch(c.Text)
				if len(m) != 3 || !slices.Contains(strings.Split(m[1], ","), "dupl") {
					continue
				}
				switch {
				case pass.Fset.Position(c.Slash).Line != pkgLine-1:
					pass.Reportf(c.Slash, "//nolint:dupl is not on the line before package; dupl ignores identifiers, so for twin files, its suppression covers the file: put it alone on the line before package (go-standards §8.5)")
				case !twin(m[2], self, names) && !strings.Contains(m[2], "by coincidence"):
					pass.Reportf(c.Slash, "//nolint:dupl's reason names no other Go file of this package and does not say the shapes match by coincidence; name the twin and the test that keeps the two in step (go-standards §8.5)")
				}
			}
		}
	}
	return nil, nil
}

// twin reports whether reason names a .go file of the package other than
// self.
func twin(reason, self string, names map[string]bool) bool {
	return slices.ContainsFunc(goFile.FindAllString(reason, -1), func(name string) bool {
		return name != self && names[name]
	})
}

// base returns the name of f's file, without its directory.
func base(pass *analysis.Pass, f *ast.File) string {
	return filepath.Base(pass.Fset.Position(f.Package).Filename)
}
