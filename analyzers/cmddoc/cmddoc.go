package cmddoc

import (
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/docident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a package main doc comment whose first word is not the command name.
var Analyzer = &analysis.Analyzer{
	Name: "cmddoc",
	Doc: `reports a package main doc comment that does not start with the command name

A non-test, non-generated file of package main whose package clause carries a
doc comment, where the comment's first word is not the command name with its
first letter upper-cased → one diagnostic at the comment's first line. The
command name is the base name of the package directory (diyddns-client →
Diyddns-client), as the go command names the binary: a trailing major-version
directory (v2) is skipped for the one above it. A first word is whatever
precedes the first whitespace. Other packages and files with no doc are not
read.

(Go doc comments: commands)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cmddoc",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range docident.PackageDocs(scope.Files(pass, false)) {
		if f.Name.Name != "main" {
			continue
		}
		want := commandName(filepath.Dir(pass.Fset.File(f.Package).Name()))
		if got := strings.Fields(f.Doc.Text())[0]; got != want {
			pass.Reportf(f.Doc.Pos(), "command doc starts with %q; begin it with the command name, %s (Go doc comments: commands)", got, want)
		}
	}
	return nil, nil
}

// commandName returns the doc's expected first word for the command in dir:
// the directory's base name, or the one above a major-version directory as
// cmd/go's exeFromImportPath does, with its first letter upper-cased.
func commandName(dir string) string {
	name := filepath.Base(dir)
	if isVersionElement(name) {
		name = filepath.Base(filepath.Dir(dir))
	}
	r, n := utf8.DecodeRuneInString(name)
	return string(unicode.ToUpper(r)) + name[n:]
}

// isVersionElement is cmd/go's test for a /vN major-version path element
// (N of 2 or more, no leading zero).
func isVersionElement(s string) bool {
	if len(s) < 2 || s[0] != 'v' || s[1] == '0' || s[1] == '1' && len(s) == 2 {
		return false
	}
	return strings.Trim(s[1:], "0123456789") == ""
}
