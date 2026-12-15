package fieldiface

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/rulesurl"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports an exported struct field typed by an unexported interface.
var Analyzer = &analysis.Analyzer{
	Name: "fieldiface",
	Doc: `reports an exported field of an exported struct type whose type is an unexported interface of the same package

A named, exported field of an exported struct type, fields of nested anonymous
struct types included, whose type is an unexported interface declared in the
package, seen through parentheses, *, [], [n], map values, chan and generic
instantiation (the generic type itself, not its type arguments) → export the
interface: another package cannot name it and go doc cannot show it. An
unexported alias of another package's interface (type writer = io.Writer) is
reported too; there, name that interface in the field instead. error, any, type
parameters, embedded fields, unexported fields, unexported structs and package
main are not reported; generated and _test.go files are skipped. Known false
positive (D153): a deliberately sealed or reflection-special interface (go-tpm
tpm2 handle); suppress with //nolint:tricorder // fieldiface: <why>. Known
misses: an unexported interface inside a func-typed field's signature (Hook
func(jar)), and an exported package-level var of an unexported interface type.
Also missed: an unexported interface used as a type argument (List[jar],
atomic.Pointer[jar]), an anonymous struct behind a wrapper
([]struct{ Jar jar }), and exported fields of an unexported struct that other
packages reach through an alias, a defined type or embedding

(go-standards §12 carve-out, §1)`,
	URL: rulesurl.TR("fieldiface"),
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil // nothing can import package main, so "exported" says nothing there
	}
	for _, f := range scope.Files(pass, false) {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.TYPE {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if st, ok := ts.Type.(*ast.StructType); ok && ts.Name.IsExported() {
					checkStruct(pass, ts.Name.Name, st)
				}
			}
		}
	}
	return nil, nil
}

func checkStruct(pass *analysis.Pass, owner string, st *ast.StructType) {
	for _, field := range st.Fields.List {
		for _, name := range field.Names { // an embedded field has no names
			if !name.IsExported() {
				continue
			}
			if inner, ok := field.Type.(*ast.StructType); ok {
				checkStruct(pass, owner+"."+name.Name, inner)
				continue
			}
			if tn := unexportedIface(pass, field.Type); tn != nil {
				pass.Reportf(name.Pos(), "exported field %s.%s has unexported interface type %s; export the interface (go-standards §12 carve-out, §1)", owner, name.Name, tn.Name())
			}
		}
	}
}

// unexportedIface returns the package's own unexported interface that expr
// names, looking through parentheses, *, [], [n], map values, chan and
// instantiation, as iface unexported does for parameters.
func unexportedIface(pass *analysis.Pass, expr ast.Expr) *types.TypeName {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		case *ast.StarExpr:
			expr = e.X
		case *ast.ArrayType:
			expr = e.Elt
		case *ast.MapType:
			expr = e.Value
		case *ast.ChanType:
			expr = e.Value
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.Ident:
			tn, ok := pass.TypesInfo.Uses[e].(*types.TypeName)
			if !ok || e.IsExported() || tn.Pkg() != pass.Pkg {
				return nil // exported, or predeclared (error, any)
			}
			if _, ok := tn.Type().(*types.TypeParam); ok {
				return nil
			}
			if !types.IsInterface(tn.Type()) {
				return nil
			}
			return tn
		default:
			return nil // a selector names another package's exported type; func types are not looked into
		}
	}
}
