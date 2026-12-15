package ctorname

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/nameident"
	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a constructor whose name repeats the package name.
var Analyzer = &analysis.Analyzer{
	Name: "ctorname",
	Doc: `reports a New function whose name repeats the package name

An exported top-level function, not a method, whose name (nameident.Words) is
New, then a run of words that spell the package name, then the rest → one
diagnostic at the function name. The run is compared joined and ignoring case,
so tabwriter.NewTabWriter, ipv4.NewIPv4Conn and oauth2.NewOAuth2Client are
reported and log.NewLogger, widget.NewWidgets and widget.NewMyWidget are not.
The package name is compared without underscores. The advice is New followed by
the rest (widget.NewWidgetWithName → widget.NewWithName), without the
underscores that opened it, and New when the rest is empty. The message cites
Effective Go when the package exports exactly one type and it is named after
the package, ignoring case (ring.NewRing, with type Ring: the sole type's
constructor is New), and Google style otherwise.

A function is not reported when the advised name would collide: it is declared
in the package, is the name of a file's import, or is declared in a nested
scope that could hide it (objident.Collides), since the rename would not
compile or would change what a call means.

package main and test files are skipped; generated files are skipped too.

Known false positive (D153): a function that does not construct a value of the
package's type but whose name starts with New and the package name, and a
one-letter package name, which nameident.Words can split inside a word (package
i, NewIPv4Conn: advice NewPv4Conn); suppress with
//nolint:tricorder // ctorname: <why>.

(Effective Go: package names; Google style: repetitive with package)`,
	URL: rulesurl.TR("ctorname"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	target := strings.Join(nameident.Words(pass.Pkg.Name()), "")
	egN6 := soleTypeNamedAfterPackage(pass.Pkg, target)
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			rest, ok := restAfterPackage(fn.Name.Name, target)
			if !ok || objident.Collides(pass.Pkg, pass.TypesInfo.Defs[fn.Name], "New"+rest) {
				continue
			}
			if rest == "" && egN6 {
				pass.Reportf(fn.Name.Pos(), "constructor %s repeats the package name; call it New (Effective Go: package names)", fn.Name.Name)
			} else {
				pass.Reportf(fn.Name.Pos(), "%s repeats the package name; call it New%s (Google style: repetitive with package)", fn.Name.Name, rest)
			}
		}
	}
	return nil, nil
}

// restAfterPackage returns the text of name after New and the run of words
// that spell target, with any underscores that open it removed, and whether
// name has that form. The run is compared joined, ignoring case, so a package
// name such as ipv4, which nameident.Words splits into I and Pv4, is found.
func restAfterPackage(name, target string) (string, bool) {
	words := nameident.Words(name)
	if words[0] != "New" {
		return "", false
	}
	end := len("New")
	var run strings.Builder
	for _, w := range words[1:] {
		end += strings.Index(name[end:], w) + len(w)
		run.WriteString(w)
		if strings.EqualFold(run.String(), target) {
			return strings.TrimLeft(name[end:], "_"), true
		}
	}
	return "", false
}

// soleTypeNamedAfterPackage reports whether pkg exports exactly one type and
// its name is target, the package name without its underscores, ignoring case:
// the shape Effective Go gives the constructor name New for.
func soleTypeNamedAfterPackage(pkg *types.Package, target string) bool {
	var sole string
	n := 0
	for _, name := range pkg.Scope().Names() {
		if _, ok := pkg.Scope().Lookup(name).(*types.TypeName); ok && token.IsExported(name) {
			sole = name
			n++
		}
	}
	return n == 1 && strings.EqualFold(sole, target)
}
