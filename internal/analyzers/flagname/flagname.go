package flagname

import (
	"go/ast"
	"regexp"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/flagident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports pflag flag definitions with a name that is not kebab-case
// or a shorthand of more than one ASCII character.
var Analyzer = &analysis.Analyzer{
	Name: "flagname",
	Doc: `reports a pflag flag whose name is not kebab-case or whose shorthand is longer than one ASCII character

(go-standards §6)`,
	URL: rulesurl.TR("flagname"),
	Run: run,
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, shorthand, ok := flagident.Definer(pass, call)
			if !ok {
				return true
			}
			if s, ok := constident.String(pass.TypesInfo, name); ok && !kebab.MatchString(s) {
				pass.Reportf(name.Pos(), "flag name %q is not kebab-case; use lower-case words joined by '-' (go-standards §6)", s)
			}
			// shorthand is nil for a definer without one. pflag compares the
			// byte length, so one non-ASCII rune panics too.
			if s, ok := constident.String(pass.TypesInfo, shorthand); ok && len(s) > 1 {
				pass.Reportf(shorthand.Pos(), "flag shorthand %q is more than one ASCII character; pflag panics on it at startup (go-standards §6)", s)
			}
			return true
		})
	}
	return nil, nil
}
