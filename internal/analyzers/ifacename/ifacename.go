package ifacename

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/optionident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a one-method interface whose name does not end in er or or.
var Analyzer = &analysis.Analyzer{
	Name: "ifacename",
	Doc: `reports a one-method interface whose name does not end in er or or

A named interface type declaration, top-level or local, generic or not, whose
interface has exactly one method and nothing else (no embedded interface, no
type term, no union) and whose name does not end in er or or → one diagnostic
at the type name. The suffix is case-sensitive: an upper-case ER or OR ends an
initialism or an all-capitals name, not an agent noun, so HTTPHandlER and XOR
are reported, and IDGenerator is not. An alias of an interface literal
(type A = interface{ M() }) is a named declaration and is checked; an alias or
defined type of another named interface is judged where that interface is
declared. An interface written inline in a signature, field, variable or
constraint is not named; none is checked. Test files are checked; generated
files are not.

An option interface (optionident.IsOption: one unexported method taking a
pointer to a struct, Uber's type Option interface{ apply(*options) }) is not
checked: its unexported method seals the set of options, and no agent noun is
built from it.

The message names the method, not a suggested name: Close plus er is not
Closer, so an agent noun built from the method is the author's to choose.

Known false positives (D153): role nouns in the standard library's style (fs.FS,
rand.Source, a Clock) and a one-method interface for a sealed set (a Node with a
node method); suppress with //nolint:tricorder // ifacename: <why>.

(Effective Go: interface names)`,
	URL: rulesurl.TR("ifacename"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			iface, ok := spec.Type.(*ast.InterfaceType)
			// An embedded element, a type term and a union have no name: a
			// lone element without one is not a method.
			if !ok || len(iface.Methods.List) != 1 || len(iface.Methods.List[0].Names) != 1 {
				return true
			}
			if optionident.IsOption(pass.Pkg, pass.TypesInfo.Defs[spec.Name].Type()) {
				return true // Uber's Option interface seals its set with an unexported method
			}
			if name := spec.Name.Name; !strings.HasSuffix(name, "er") && !strings.HasSuffix(name, "or") {
				pass.Reportf(spec.Name.Pos(), "one-method interface %s is not named with -er; name it with an agent noun built from its method %s (Effective Go: interface names)",
					name, iface.Methods.List[0].Names[0].Name)
			}
			return true
		})
	}
	return nil, nil
}
