package enumident

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// EnumType returns the enum's type name when gd is a sequential iota group
// (first value exactly iota or iota + <int literal>) of at least two
// constants of one package-local named integer type. Otherwise nil.
func EnumType(pass *analysis.Pass, gd *ast.GenDecl) *types.TypeName {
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
