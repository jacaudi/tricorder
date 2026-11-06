package typealias

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/exprident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a type alias that is not a migration aid.
var Analyzer = &analysis.Analyzer{
	Name: "typealias",
	Doc: `reports a type alias of a predeclared type, a type literal other than a pointer, or a type of this package

Type alias, generic or not, local ones included, of a predeclared interface
(any, error, comparable → use it directly), of another interface, literal or
declared in this package (→ a defined interface type), of another predeclared
type or an unnamed type literal other than a pointer (→ a defined type), or of
another type declared in this package (→ use it, or mark the alias //
Deprecated:); skipped when the alias's doc comment (the spec's, or its
declaration's when the spec has none) contains Deprecated:; aliases of other
packages' types (the migration and re-export shape, dot imports included) and
pointer literals (a defined pointer type loses the pointee's methods) are not
reported; _test.go files included. Known false positive: a literal aliased so
that values of a []struct{…}-typed parameter take the short name (diyddns
internal/client/enroll/oidc_test.go:71); suppress with //nolint:tricorder //
typealias: <why>

(Google style: type aliases)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-typealias",
	Run: run,
}

// The message formats, one per kind of right-hand side: %[1]s is the alias
// name with its type parameters, %[2]s the right-hand side.
const (
	predeclaredInterface = "type %[1]s = %[2]s is an alias of a predeclared interface and adds nothing; use %[2]s directly (Google style: type aliases)"
	anInterface          = "type %[1]s = %[2]s is an alias; declare the interface as a defined type, type %[1]s %[2]s (Google style: type aliases)"
	predeclared          = "type %[1]s = %[2]s is an alias, so %[1]s gives no type safety over %[2]s; declare a defined type, type %[1]s %[2]s, which then needs explicit conversions where a %[2]s is passed and is a different type to type switches, %%T and reflection (Google style: type aliases)"
	literal              = "type %[1]s = %[2]s is an alias; declare a defined type, type %[1]s %[2]s, for which %[2]s values still assign, but []%[1]s, map elements and func signatures become distinct types, as do type switches, %%T and reflection (Google style: type aliases)"
	local                = "type %[1]s = %[2]s aliases a type of this package; use %[2]s, or mark the alias // Deprecated: when it serves a migration (Google style: type aliases)"
)

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			gd, ok := n.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				return true
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || !ts.Assign.IsValid() || strings.Contains(doc(gd, ts).Text(), "Deprecated:") {
					continue
				}
				if format := message(pass, ts.Type); format != "" {
					pass.Reportf(ts.Name.Pos(), format, name(ts), exprident.Print(ts.Type))
				}
			}
			return true
		})
	}
	return nil, nil
}

// message returns the message format for an alias of rhs, or "" when the
// alias is not reported: rhs is a pointer literal, or names a type of
// another package (through a dot import too).
func message(pass *analysis.Pass, rhs ast.Expr) string {
	switch ast.Unparen(rhs).(type) {
	case *ast.StarExpr:
		return ""
	case *ast.InterfaceType:
		return anInterface
	case *ast.ArrayType, *ast.ChanType, *ast.FuncType, *ast.MapType, *ast.StructType:
		return literal
	}
	obj := typeName(pass.TypesInfo, rhs)
	switch {
	case obj == nil, obj.Pkg() != nil && obj.Pkg() != pass.Pkg:
		return ""
	case obj.Parent() == types.Universe && types.IsInterface(obj.Type()): // any, error, comparable
		return predeclaredInterface
	case obj.Parent() == types.Universe:
		return predeclared
	case isInterface(obj.Type()):
		return anInterface
	}
	return local
}

// typeName returns the type name rhs denotes, the generic type of an
// instantiation included, or nil when rhs is qualified by a package name.
func typeName(info *types.Info, rhs ast.Expr) *types.TypeName {
	e := ast.Unparen(rhs)
	switch x := e.(type) {
	case *ast.IndexExpr:
		e = x.X
	case *ast.IndexListExpr:
		e = x.X
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return nil
	}
	obj, _ := info.Uses[id].(*types.TypeName)
	return obj
}

// isInterface reports whether t is an interface type, looking through
// aliases. A type parameter, whose underlying type is its constraint, is not
// one.
func isInterface(t types.Type) bool {
	if _, ok := types.Unalias(t).(*types.TypeParam); ok {
		return false
	}
	return types.IsInterface(t)
}

// doc returns ts's doc comment as go/doc reads it: the spec's own, or its
// declaration's when the spec has none (go/doc/reader.go readType).
func doc(gd *ast.GenDecl, ts *ast.TypeSpec) *ast.CommentGroup {
	if ts.Doc != nil {
		return ts.Doc
	}
	return gd.Doc
}

// name returns ts's alias name with its type parameter list as written, as
// in Set[T comparable].
func name(ts *ast.TypeSpec) string {
	if ts.TypeParams == nil {
		return ts.Name.Name
	}
	params := make([]string, 0, len(ts.TypeParams.List))
	for _, field := range ts.TypeParams.List {
		names := make([]string, 0, len(field.Names))
		for _, id := range field.Names {
			names = append(names, id.Name)
		}
		params = append(params, strings.Join(names, ", ")+" "+types.ExprString(field.Type))
	}
	return ts.Name.Name + "[" + strings.Join(params, ", ") + "]"
}
