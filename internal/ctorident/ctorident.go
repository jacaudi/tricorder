package ctorident

import (
	"go/ast"
	"go/types"
	"regexp"
)

// constructorName matches NewFoo, New2, New_x and lowercase newFoo; the bare
// name New is checked separately so that a function named new is not matched.
var constructorName = regexp.MustCompile(`^[Nn]ew[A-Z0-9_]`)

// Library reports whether fn, declared in pkg, is a library constructor
// (go-standards §13, §5.2): pkg is not a main package, and fn is a function
// named New or matching NewFoo, New2, New_x or newFoo, with no receiver, or a
// method named Build.
func Library(pkg *types.Package, fn *ast.FuncDecl) bool {
	if pkg.Name() == "main" {
		return false
	}
	if fn.Recv == nil {
		return fn.Name.Name == "New" || constructorName.MatchString(fn.Name.Name)
	}
	return fn.Name.Name == "Build"
}
