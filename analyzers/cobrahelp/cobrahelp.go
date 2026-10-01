package cobrahelp

import (
	"go/ast"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/cobraident"
	"github.com/jacaudi/tricorder/internal/constident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports cobra.Command literals whose Short is not a sentence-case
// line without a trailing period, and runnable commands without Long and
// Example.
var Analyzer = &analysis.Analyzer{
	Name: "cobrahelp",
	Doc:  "reports a cobra.Command whose Short ends with a period or starts lower-case, and a runnable command without Long and Example (go-standards §6.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-cobrahelp",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		ast.Inspect(f, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok && cobraident.IsCommand(pass.TypesInfo.TypeOf(lit)) {
				check(pass, lit)
			}
			return true
		})
	}
	return nil, nil
}

// check judges a command literal by its own keys. Fields assigned after the
// literal are not seen (design D102).
func check(pass *analysis.Pass, lit *ast.CompositeLit) {
	fields := map[string]ast.Expr{}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if key, ok := kv.Key.(*ast.Ident); ok {
			fields[key.Name] = kv.Value
		}
	}
	if short := fields["Short"]; short != nil {
		checkShort(pass, short)
	}
	if fields["Run"] == nil && fields["RunE"] == nil {
		return
	}
	if constident.IsTrue(pass.TypesInfo, fields["Hidden"]) {
		return
	}
	var missing []string
	for _, name := range []string{"Long", "Example"} {
		if unset(pass, fields[name]) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		pass.Reportf(lit.Pos(), "runnable command without %s; add them, agents read them (go-standards §6.2)", strings.Join(missing, " and "))
	}
}

// unset reports whether a help field is absent (value is nil) or the constant
// "". A value that is not constant is taken as set.
func unset(pass *analysis.Pass, value ast.Expr) bool {
	if value == nil {
		return true
	}
	s, ok := constident.String(pass.TypesInfo, value)
	return ok && s == ""
}

// checkShort reports a constant Short that ends with a period or starts with
// a lower-case letter.
func checkShort(pass *analysis.Pass, short ast.Expr) {
	s, ok := constident.String(pass.TypesInfo, short)
	if !ok {
		return
	}
	if strings.HasSuffix(s, ".") {
		pass.Reportf(short.Pos(), "Short ends with a period; drop it (go-standards §6.2)")
	}
	if first, _ := utf8.DecodeRuneInString(s); unicode.IsLower(first) {
		pass.Reportf(short.Pos(), "Short starts lower-case; use sentence case (go-standards §6.2)")
	}
}
