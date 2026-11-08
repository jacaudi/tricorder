package namerepeat

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/nameident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a method name that repeats its receiver type and a basic-typed name that repeats its type.
var Analyzer = &analysis.Analyzer{
	Name: "namerepeat",
	Doc: `reports a method name that repeats its receiver type and a variable name that repeats its basic type

A method whose name holds, as a run of adjacent words, all the words of its
receiver's base type name (nameident.Words, joined and compared ignoring case,
so (c *Config) WriteConfigTo and (c *Config) configWrite are reported and
(s *ServerConfig) ConfigServer is not) → one diagnostic at the method name. The
base type name is the one written in the receiver, without pointer, parentheses
and type arguments; for an alias both its own name and the name of the type it
stands for count. A method that satisfies an imported interface
(ifaceident.Foreign) or is Error() string, which the predeclared error interface
fixes, is skipped, since its name is fixed there. Parameters and
results of functions are not judged against the receiver.

A variable, constant, parameter or named result whose type is a predeclared
basic type, and whose name has two or more words, the last one the type's name
or short form (string: String or Str; int and the sized ints: Int; float32 and
float64: Float; bool, byte, rune, the other basic types: the type's own name,
such as Uint8) → one diagnostic at the name. An alias for a predeclared type
counts as that type, and an untyped constant has its default type. A type
parameter, a defined type such as type Name string, a pointer, a slice and any
other type are not judged, and neither is a struct field. The name is not
reported when the name without its last word is already declared in the same
scope or an enclosing one, the universe and imports included (limit next to
limitStr), in a scope nested in it that comes after the name (for _, idStr :=
range xs { id := ... }), or, for a package-level name, in any scope of the
package, a file's imports included; or when it is a keyword. The rename the
message asks for would otherwise collide, shadow or be shadowed. A stem declared
only in an earlier, unrelated scope does not count.
Test files are checked too; generated files are not.

Known false positives (D153): a method that implements a method of a same-package
interface and whose name repeats the type (ConfigWriter.WriteConfig on Config),
and a word that names the result type ((c *Config) TLSConfig() *tls.Config, as
std's tls.Conn.NetConn does); suppress with //nolint:tricorder // namerepeat: <why>.

(Google best practices: avoid repetition; Google style: repetitive with type)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-namerepeat",
	Run: run,
}

// shortForm returns the abbreviation a name may end with instead of the
// predeclared basic type's name, or "" when the type has none.
func shortForm(typeName string) string {
	switch typeName {
	case "string":
		return "str"
	case "int", "int8", "int16", "int32", "int64":
		return "int"
	case "float32", "float64":
		return "float"
	}
	return ""
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv != nil {
					checkMethod(pass, n)
				}
			case *ast.Ident:
				checkVar(pass, n)
			}
			return true
		})
	}
	return nil, nil
}

// checkMethod reports fn when its name repeats its receiver type.
func checkMethod(pass *analysis.Pass, fn *ast.FuncDecl) {
	obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok || ifaceident.Foreign(pass.Pkg, obj) || isErrorMethod(obj) {
		return
	}
	words := nameident.Words(fn.Name.Name)
	for _, typeName := range receiverNames(obj.Signature().Recv().Type()) {
		if hasRun(words, typeName) {
			pass.Reportf(fn.Name.Pos(), "method %s repeats its receiver type %s; drop it from the name (Google best practices: avoid repetition)", fn.Name.Name, typeName)
			return
		}
	}
}

// isErrorMethod reports whether fn has the name and signature of the
// predeclared error interface's method, which ifaceident.Foreign cannot see
// because no package declares error.
func isErrorMethod(fn *types.Func) bool {
	want, _, _ := types.LookupFieldOrMethod(types.Universe.Lookup("error").Type(), false, nil, "Error")
	return fn.Name() == want.Name() && types.Identical(fn.Type(), want.Type())
}

// receiverNames returns the name of the receiver type t, T or *T, as written,
// then, when that is an alias, the name of the defined type it stands for. An
// alias may stand for a pointer (type P = *T).
func receiverNames(t types.Type) []string {
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	var names []string
	if alias, ok := t.(*types.Alias); ok {
		names = append(names, alias.Obj().Name())
		t = types.Unalias(alias)
		if ptr, ok := t.(*types.Pointer); ok {
			t = ptr.Elem()
		}
	}
	if named, ok := types.Unalias(t).(*types.Named); ok {
		names = append(names, named.Obj().Name())
	}
	return names
}

// hasRun reports whether a run of adjacent words, joined, equals typeName's
// words joined, ignoring case. Joining first keeps a type such as IPv4Addr,
// which splits into I, Pv4 and Addr, comparable.
func hasRun(words []string, typeName string) bool {
	want := strings.Join(nameident.Words(typeName), "")
	for i := range words {
		for j := i + 1; j <= len(words); j++ {
			if strings.EqualFold(strings.Join(words[i:j], ""), want) {
				return true
			}
		}
	}
	return false
}

// checkVar reports id when it declares a variable, constant or parameter of a
// predeclared basic type that its name repeats.
func checkVar(pass *analysis.Pass, id *ast.Ident) {
	obj := pass.TypesInfo.Defs[id]
	var typ types.Type
	switch obj := obj.(type) {
	case *types.Var:
		if obj.IsField() {
			return
		}
		typ = obj.Type()
	case *types.Const:
		typ = types.Default(obj.Type())
	default:
		return
	}
	basic, ok := types.Unalias(typ).(*types.Basic)
	if !ok || types.Universe.Lookup(basic.Name()) == nil {
		return
	}
	words := nameident.Words(id.Name)
	if len(words) < 2 {
		return
	}
	last := words[len(words)-1]
	if !strings.EqualFold(last, basic.Name()) && !strings.EqualFold(last, shortForm(basic.Name())) {
		return
	}
	stem := strings.TrimRight(id.Name[:strings.LastIndex(id.Name, last)], "_")
	if token.IsKeyword(stem) {
		return
	}
	if collides(pass.Pkg, obj, stem, id.Pos()) {
		return
	}
	pass.Reportf(id.Pos(), "%s repeats its type %s; drop the suffix (Google style: repetitive with type)", id.Name, basic.Name())
}

// collides reports whether renaming obj to stem would collide: stem is
// declared in obj's scope or an enclosing one (the universe and the file's
// imports included), or in a scope nested in obj's scope, where the new name
// would hide or be hidden by it. For a local only the nested scopes that end
// after pos count, so a stem in an earlier unrelated scope does not. For a
// package-level object every nested scope counts, the file scopes, and with
// them each file's imports, among them.
func collides(pkg *types.Package, obj types.Object, stem string, pos token.Pos) bool {
	sc := obj.Parent()
	if _, found := sc.LookupParent(stem, token.NoPos); found != nil {
		return true
	}
	if sc == pkg.Scope() {
		pos = token.NoPos
	}
	return declaredBelow(sc, stem, pos)
}

// declaredBelow reports whether name is declared in a scope nested in sc that
// ends after pos.
func declaredBelow(sc *types.Scope, name string, pos token.Pos) bool {
	for child := range sc.Children() {
		if child.End() > pos && (child.Lookup(name) != nil || declaredBelow(child, name, pos)) {
			return true
		}
	}
	return false
}
