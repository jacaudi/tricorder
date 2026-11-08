package getter

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a function, method or interface method with a Get prefix.
var Analyzer = &analysis.Analyzer{
	Name: "getter",
	Doc: `reports a function, method or interface method named with a Get prefix

A function or method declaration, or a method of a named interface type
declaration, whose name is Get or get followed by an upper-case letter, a digit
or an underscore (GetName, get_x, Get2; not Get, Getter, Getaway or getaway) →
one diagnostic at the name. Function literals assigned to variables and fields
of function type are not declarations of functions, and an interface written
inline in a signature or field is not a named declaration; none is checked.
Test files are checked; generated files are not.

A method whose name and signature an interface fixes is skipped (ifaceident.Fixed):
one declared in an imported package (ifaceident.Foreign), which also fixes the
name of a same-package interface's method that repeats it, and, for a concrete
method, one declared in the package (ifaceident.Local), so the violation is
reported once, at the interface (D213). A method of an embedded interface is
reported where it is declared, not where it is embedded. A function or method
with an http.ResponseWriter or *http.Request parameter, or an alias for either,
is an HTTP GET handler and is skipped.

Known false positives (D153): a method of a generic type whose signature mentions
the type's parameters is not matched against a generic interface, so both are
reported, and a Get prefix that is the operation itself (a key-value store's
GetKey); suppress with //nolint:tricorder // getter: <why>.

(Effective Go: getters; Google style: getters)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-getter",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				check(pass, n.Name)
			case *ast.TypeSpec:
				if iface, ok := n.Type.(*ast.InterfaceType); ok {
					for _, m := range iface.Methods.List {
						// An embedded interface has no name here; its methods
						// are judged where it is declared.
						if len(m.Names) == 1 {
							check(pass, m.Names[0])
						}
					}
				}
			}
			return true
		})
	}
	return nil, nil
}

// check reports name when it declares a function or method with a Get prefix
// that nothing fixes.
func check(pass *analysis.Pass, name *ast.Ident) {
	if !hasGetPrefix(name.Name) {
		return
	}
	fn, ok := pass.TypesInfo.Defs[name].(*types.Func)
	if !ok || ifaceident.Fixed(pass.Pkg, fn) || takesHTTP(fn.Signature()) {
		return
	}
	pass.Reportf(name.Pos(), "%s has a Get prefix; name it after what it returns (Effective Go: getters; Google style: getters)", name.Name)
}

// hasGetPrefix reports whether name is Get or get followed by an upper-case
// letter, a digit or an underscore.
func hasGetPrefix(name string) bool {
	rest, ok := strings.CutPrefix(name, "Get")
	if !ok {
		rest, ok = strings.CutPrefix(name, "get")
	}
	if !ok {
		return false
	}
	// An empty rest decodes as utf8.RuneError, which none of the tests match.
	r, _ := utf8.DecodeRuneInString(rest)
	return unicode.IsUpper(r) || unicode.IsDigit(r) || r == '_'
}

// takesHTTP reports whether sig has a parameter of type http.ResponseWriter or
// *http.Request, or an alias for either.
func takesHTTP(sig *types.Signature) bool {
	for param := range sig.Params().Variables() {
		t := types.Unalias(param.Type())
		ptr, isPtr := t.(*types.Pointer)
		if isPtr {
			t = types.Unalias(ptr.Elem())
		}
		named, ok := t.(*types.Named)
		if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "net/http" {
			continue
		}
		switch named.Obj().Name() {
		case "ResponseWriter":
			if !isPtr {
				return true
			}
		case "Request":
			if isPtr {
				return true
			}
		}
	}
	return false
}
