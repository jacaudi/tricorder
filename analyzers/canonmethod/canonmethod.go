package canonmethod

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/canonident"
	"github.com/jacaudi/tricorder/internal/ifaceident"
	"github.com/jacaudi/tricorder/internal/scope"
)

// Analyzer reports a method with a canonical name and a non-canonical signature, and ToString.
var Analyzer = &analysis.Analyzer{
	Name: "canonmethod",
	Doc: `reports a method named Read, Write, Close, Flush or String with a non-canonical signature, and a method named ToString

A method declaration, or a method of a named interface type declaration, named
Read or Write whose signature is not func([]byte) (int, error), Close or Flush
whose signature is not func() error, or String whose signature is not
func() string → one diagnostic at the name. Types are compared with go/types:
[]byte is a slice of byte (an alias for it counts, a defined slice type does
not), error is the predeclared error, parameter and result names do not matter,
and a variadic parameter makes a different signature. A method named ToString
→ one diagnostic whatever its signature, which asks for String() string.

The message gives the signature as written, qualified relative to the package.
Functions, function literals and fields of function type are not methods, and
an interface written inline in a signature or field is not a named declaration;
none is checked. Test files are checked; generated files are not.

A method whose name and signature something else fixes is skipped, as for getter
(ifaceident.Fixed): an interface declared in an imported package
(ifaceident.Foreign); for a concrete method, an interface declared in the
package (ifaceident.Local), so the violation is reported once, at the interface
(D213); and a method of the same name and signature promoted from an embedded
field, which the method overrides. A generic interface fixes a signature when
its type parameters can be bound, each to one type, to the method's types. A
method of an embedded interface is reported where it is declared, not where it
is embedded. govet stdmethods checks other names.

Known false positive (D153): a std-style Close() or Flush() with no result in a
type that implements no interface (httptest.Server.Close, csv.Writer.Flush);
suppress with //nolint:tricorder // canonmethod: <why>.

(Effective Go: interface names)`,
	URL: "https://github.com/jacaudi/tricorder/blob/main/RULES.md#tr-canonmethod",
	Run: run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range scope.Files(pass, true) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Recv != nil {
					check(pass, n.Name)
				}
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

// check reports name, the name of a method, when it is canonical or ToString,
// its signature is not the canonical one, and nothing fixes it.
func check(pass *analysis.Pass, name *ast.Ident) {
	fn, ok := pass.TypesInfo.Defs[name].(*types.Func)
	if !ok {
		return
	}
	sig := fn.Signature()
	var use string // what the message asks for
	if name.Name == "ToString" {
		// ToString asks for the method String, so the name is part of the advice.
		use = "String" + strings.TrimPrefix(types.TypeString(canonident.Signature("String"), nil), "func")
	} else {
		want := canonident.Signature(name.Name)
		if want == nil || types.Identical(sig, want) {
			return
		}
		use = types.TypeString(want, nil)
	}
	if ifaceident.Fixed(pass.Pkg, fn) {
		return
	}
	pass.Reportf(name.Pos(), "%s has a canonical method name but signature %s; use the signature %s or another name (Effective Go: interface names)",
		name.Name, types.TypeString(sig, qualifier(pass.Pkg)), use)
}

// qualifier writes a type of the package pkg unqualified and a type of another
// package by its package name, as the type is written in source.
func qualifier(pkg *types.Package) types.Qualifier {
	return func(other *types.Package) string {
		if other == pkg {
			return ""
		}
		return other.Name()
	}
}
