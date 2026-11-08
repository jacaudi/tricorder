package cmddoc

import (
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/docident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// fileArgs is the package path go/packages gives files named on the command
// line, which carries no command name.
const fileArgs = "command-line-arguments"

// Analyzer reports a package main doc comment whose first word is not the command name.
var Analyzer = &analysis.Analyzer{
	Name: "cmddoc",
	Doc: `reports a package main doc comment that does not start with the command name

A non-test, non-generated file of package main whose package clause carries a
doc comment, where the comment's first word is not the command name with its
first letter upper-cased → one diagnostic at the comment's first line. The
command name is the last element of the package's import path (diyddns-client →
Diyddns-client), as the go command names the binary: a trailing major-version
element (v2) is skipped for the one before it, and for files named on the
command line the package directory's name stands in for the path. A first word
is whatever precedes the first whitespace, less trailing punctuation ("Asm,
typically …"). Other packages and files with no doc are not read.

(Go doc comments: commands)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cmddoc",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range docident.PackageDocs(scope.Files(pass, false)) {
		if f.Name.Name != "main" {
			continue
		}
		words := strings.Fields(f.Doc.Text())
		if len(words) == 0 { // a comment of form feeds and the like: no word to check
			continue
		}
		want := commandName(pass.Pkg.Path(), filepath.Dir(pass.Fset.File(f.Package).Name()))
		if got := words[0]; strings.TrimRightFunc(got, unicode.IsPunct) != want {
			pass.Reportf(f.Doc.Pos(), "command doc starts with %q; begin it with the command name, %s (Go doc comments: commands)", got, want)
		}
	}
	return nil, nil
}

// commandName returns the doc's expected first word for the command in the
// package with import path pkgPath: the path's last element, or the one
// before a major-version element, as cmd/go's exeFromImportPath names the
// binary, with its first letter upper-cased. Files named on the command line
// have no path, so dir's base name stands in for it.
func commandName(pkgPath, dir string) string {
	if pkgPath == fileArgs {
		pkgPath = filepath.ToSlash(dir)
	}
	_, elem := path.Split(pkgPath)
	if elem != pkgPath && isVersionElement(elem) {
		_, elem = path.Split(path.Dir(pkgPath))
	}
	r, n := utf8.DecodeRuneInString(elem)
	return string(unicode.ToUpper(r)) + elem[n:]
}

// isVersionElement is cmd/go's test for a /vN major-version path element
// (N of 2 or more, no leading zero).
func isVersionElement(s string) bool {
	if len(s) < 2 || s[0] != 'v' || s[1] == '0' || s[1] == '1' && len(s) == 2 {
		return false
	}
	return strings.Trim(s[1:], "0123456789") == ""
}
