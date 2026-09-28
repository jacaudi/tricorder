package enumstringer

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports integer types declared as a sequential iota enum that do
// not implement fmt.Stringer.
var Analyzer = &analysis.Analyzer{
	Name: "enumstringer",
	Doc:  "reports an iota enum type without a String method (go-standards §4.2)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-enumstringer",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	reported := map[*types.TypeName]bool{}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			tn := enumType(pass, gd)
			if tn == nil || reported[tn] || hasString(tn) {
				continue
			}
			reported[tn] = true
			pass.Reportf(tn.Pos(), "enum type %s has no String method; implement fmt.Stringer (go-standards §4.2)", tn.Name())
		}
	}
	return nil, nil
}

// enumType returns the enum's type name when gd is a sequential iota group
// (first value exactly iota or iota + <int literal>) of at least two
// constants of one package-local named integer type. Otherwise nil.
func enumType(pass *analysis.Pass, gd *ast.GenDecl) *types.TypeName {
	if len(gd.Specs) == 0 {
		return nil
	}
	first, ok := gd.Specs[0].(*ast.ValueSpec)
	if !ok || len(first.Names) == 0 || len(first.Values) == 0 || !isSequentialIota(pass, first.Values[0]) {
		return nil
	}
	named := localIntegerType(pass, first.Names[0])
	if named == nil || countOfType(pass, gd, named) < 2 {
		return nil
	}
	return named.Obj()
}

// localIntegerType returns the named integer type of the constant declared by
// name, when that type is declared in the package under analysis.
func localIntegerType(pass *analysis.Pass, name *ast.Ident) *types.Named {
	c, ok := pass.TypesInfo.Defs[name].(*types.Const)
	if !ok {
		return nil
	}
	named, ok := types.Unalias(c.Type()).(*types.Named)
	if !ok || named.Obj().Pkg() != pass.Pkg {
		return nil
	}
	basic, ok := named.Underlying().(*types.Basic)
	if !ok || basic.Info()&types.IsInteger == 0 {
		return nil
	}
	return named
}

// countOfType counts the constants in gd whose type is named.
func countOfType(pass *analysis.Pass, gd *ast.GenDecl, named *types.Named) int {
	count := 0
	for _, spec := range gd.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		for _, name := range vs.Names {
			if obj := pass.TypesInfo.Defs[name]; obj != nil && types.Identical(obj.Type(), named) {
				count++
			}
		}
	}
	return count
}

// isSequentialIota reports whether e is exactly iota or iota + <int literal>.
func isSequentialIota(pass *analysis.Pass, e ast.Expr) bool {
	if isIota(pass, e) {
		return true
	}
	bin, ok := e.(*ast.BinaryExpr)
	if !ok || bin.Op != token.ADD || !isIota(pass, bin.X) {
		return false
	}
	lit, ok := bin.Y.(*ast.BasicLit)
	return ok && lit.Kind == token.INT
}

func isIota(pass *analysis.Pass, e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[id] == types.Universe.Lookup("iota")
}

// hasString reports whether the type's value method set has String() string.
func hasString(tn *types.TypeName) bool {
	sel := types.NewMethodSet(tn.Type()).Lookup(tn.Pkg(), "String")
	if sel == nil {
		return false
	}
	sig, ok := sel.Type().(*types.Signature)
	if !ok || sig.Params().Len() != 0 || sig.Results().Len() != 1 {
		return false
	}
	return types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}
