package optionstyle

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/optionident"
	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports option constructors that break go-standards §5.1.
var Analyzer = &analysis.Analyzer{
	Name: "optionstyle",
	Doc: `reports an option constructor not named With…, taking a pointer to a non-struct, or taking no value

(go-standards §5.1)`,
	URL: rulesurl.TR("optionstyle"),
	Run: run,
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
			if res := fn.Signature().Results(); res.Len() != 1 || !optionident.IsOption(pass.Pkg, res.At(0).Type()) {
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
