package optionstyle

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/scope"
	"github.com/jacaudi/tricorder/internal/typeident"
)

// Analyzer reports option constructors that break go-standards §5.1.
var Analyzer = &analysis.Analyzer{
	Name: "optionstyle",
	Doc:  "reports an option constructor not named With…, taking a pointer to a non-struct, or taking no value (go-standards §5.1)",
	URL:  "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-optionstyle",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || !fd.Name.IsExported() {
				continue
			}
			fn, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			if res := fn.Signature().Results(); res.Len() != 1 || !isOption(pass.Pkg, res.At(0).Type()) {
				continue
			}
			check(pass, fn)
		}
	}
	return nil, nil
}

// check reports option constructor fn. A parameter is reported at its name,
// or at its type when it has none: go/types positions an unnamed parameter
// there.
func check(pass *analysis.Pass, fn *types.Func) {
	name := fn.Name()
	switch {
	case startsWord(name, "With"):
	case startsWord(name, "Set"):
		pass.Reportf(fn.Pos(), "option %s implies mutation after construction; name it With%s (go-standards §5.1)", name, strings.TrimPrefix(name, "Set"))
	default:
		pass.Reportf(fn.Pos(), "option %s is not named With…; name it With%s (go-standards §5.1)", name, name)
	}
	params := fn.Signature().Params()
	if params.Len() == 0 {
		pass.Reportf(fn.Pos(), "option %s takes no value; take one, as in WithFailFast(enable bool) (Google Go style: variadic options)", name)
	}
	for v := range params.Variables() {
		if elem, ok := nonStructPointer(v.Type()); ok {
			pass.Reportf(v.Pos(), "option %s takes a pointer to %s; take the value (go-standards §5.1)", name, types.TypeString(elem, types.RelativeTo(pass.Pkg)))
		}
	}
}

// isOption reports whether t is an option type declared in pkg: a named type
// whose declared underlying type is func(*S) or func(*S) error, or an
// interface whose method set is one unexported method taking *S, where S's
// underlying type is a struct. A generic type is judged by its declaration,
// not by an instantiation.
func isOption(pkg *types.Package, t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.Obj().Pkg() != pkg {
		return false
	}
	switch u := named.Origin().Underlying().(type) {
	case *types.Signature:
		return takesStructPointer(u) && (u.Results().Len() == 0 || u.Results().Len() == 1 && typeident.IsError(u.Results().At(0).Type()))
	case *types.Interface:
		if u.NumMethods() != 1 {
			return false
		}
		m := u.Method(0)
		return !m.Exported() && takesStructPointer(m.Signature())
	}
	return false
}

// takesStructPointer reports whether sig has exactly one parameter, a pointer
// to a type whose underlying type is a struct.
func takesStructPointer(sig *types.Signature) bool {
	if sig.Params().Len() != 1 {
		return false
	}
	ptr, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Pointer)
	if !ok {
		return false
	}
	_, isStruct := ptr.Elem().Underlying().(*types.Struct)
	return isStruct
}

// nonStructPointer returns t's element type when t is a pointer to a type
// whose underlying type is not a struct.
func nonStructPointer(t types.Type) (types.Type, bool) {
	ptr, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil, false
	}
	if _, isStruct := ptr.Elem().Underlying().(*types.Struct); isStruct {
		return nil, false
	}
	return ptr.Elem(), true
}

// startsWord reports whether name is prefix followed by an upper-case ASCII
// letter or a digit, so Setup does not start with the word Set.
func startsWord(name, prefix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	return ok && rest != "" && ('A' <= rest[0] && rest[0] <= 'Z' || '0' <= rest[0] && rest[0] <= '9')
}
