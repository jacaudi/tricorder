package enumgroup

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/objident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an iota enum declared in more than one const block.
var Analyzer = &analysis.Analyzer{
	Name: "enumgroup",
	Doc: `reports an iota enum declared in more than one const block

A package-level const declaration with a constant whose value uses iota, itself
or by repeating the previous line's expression, and whose type is a named
integer type T (an alias of one counts; a type from another package does too),
when an earlier declaration of the package has such a constant of T →
one diagnostic per later declaration and type, at its const keyword, asking for
the enum to live in one grouped block. Order is file order, then position.
Constants declared inside a function, in test files and in generated files are
not read; a constant with an explicit value, or of an untyped or predeclared
type, is not an iota constant of a named type. A type on the first entry of a
block is staticcheck SA9004's, so it is not reported here.

Known false positive: an enum split on purpose, such as one block per build
tag or platform file; suppress it with //nolint:tricorder // enumgroup: <why>.

(go-standards §4.2)`,
	URL: rulesurl.TR("enumgroup"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	declared := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, false) {
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, tn := range iotaTypes(pass.TypesInfo, gd) {
				if declared[tn] {
					pass.Reportf(gd.TokPos, "constants of %s are declared in more than one iota block; keep the enum in one grouped const block (go-standards §4.2)", tn.Name())
				}
				declared[tn] = true
			}
		}
	}
	return nil, nil
}

// iotaTypes returns the named integer types of gd's iota constants, each
// once, in the order the constants declare them.
func iotaTypes(info *types.Info, gd *ast.GenDecl) []*types.TypeName {
	var found []*types.TypeName
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		// A spec with no values repeats the previous one, type included.
		if !ok || !mentionsIota(info, vs.Values) {
			continue
		}
		for _, name := range vs.Names {
			if tn := integerType(info.Defs[name]); tn != nil && !slices.Contains(found, tn) {
				found = append(found, tn)
			}
		}
	}
	return found
}

// mentionsIota reports whether any of values uses the predeclared iota.
func mentionsIota(info *types.Info, values []ast.Expr) bool {
	found := false
	for _, v := range values {
		ast.Inspect(v, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && objident.Predeclared(info, id, "iota") {
				found = true
			}
			return true
		})
	}
	return found
}

// integerType returns the name of the named integer type of the constant obj,
// or nil when obj is not a constant of one.
func integerType(obj types.Object) *types.TypeName {
	c, ok := obj.(*types.Const)
	if !ok {
		return nil
	}
	named, ok := types.Unalias(c.Type()).(*types.Named)
	if !ok {
		return nil
	}
	if basic, ok := named.Underlying().(*types.Basic); ok && basic.Info()&types.IsInteger != 0 {
		return named.Obj()
	}
	return nil
}
