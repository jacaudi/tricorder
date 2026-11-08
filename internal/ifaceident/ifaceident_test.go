package ifaceident

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

// reportMatches reports, at every function declaration in the testdata,
// whether Foreign and Local hold for it.
var reportMatches = &analysis.Analyzer{
	Name: "reportmatches",
	Doc:  "reports what ifaceident.Foreign and ifaceident.Local find",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				foreign, local := "not foreign", "not local"
				if Foreign(pass.Pkg, obj) {
					foreign = "foreign"
				}
				if Local(pass.Pkg, obj) {
					local = "local"
				}
				pass.Reportf(fn.Name.Pos(), "%s, %s", foreign, local)
			}
		}
		return nil, nil
	},
}

func TestMatches(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "a"), reportMatches, "./...")
}

// reportFixed reports, at every function declaration and every method of a
// named interface in the testdata, whether Fixed holds for it.
var reportFixed = &analysis.Analyzer{
	Name: "reportfixed",
	Doc:  "reports what ifaceident.Fixed finds",
	Run: func(pass *analysis.Pass) (any, error) {
		for _, f := range pass.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				var name *ast.Ident
				switch n := n.(type) {
				case *ast.FuncDecl:
					name = n.Name
				case *ast.Field:
					if _, ok := n.Type.(*ast.FuncType); !ok || len(n.Names) != 1 {
						return true
					}
					name = n.Names[0]
				default:
					return true
				}
				obj, ok := pass.TypesInfo.Defs[name].(*types.Func)
				if !ok {
					return true
				}
				msg := "not fixed"
				if Fixed(pass.Pkg, obj) {
					msg = "fixed"
				}
				pass.Reportf(name.Pos(), "%s", msg)
				return true
			})
		}
		return nil, nil
	},
}

func TestFixed(t *testing.T) {
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "fixed"), reportFixed, "./...")
}

func TestDeclared(t *testing.T) {
	const src = `package p

func F() {
	type local interface{ L() }
}

func (T) M() {}

type I interface {
	A()
	fmt.Stringer
	B() int
}

type S struct{ Field func() }

type T = interface{ Alias() }

var _ = func() {}

func G[X any]() {}
`
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for name := range Declared(f) {
		got = append(got, name.Name)
	}
	if want := []string{"F", "L", "M", "A", "B", "Alias", "G"}; !slices.Equal(got, want) {
		t.Errorf("Declared names = %v, want %v", got, want)
	}

	got = nil
	for name := range Declared(f) {
		got = append(got, name.Name)
		if len(got) == 3 {
			break
		}
	}
	if want := []string{"F", "L", "M"}; !slices.Equal(got, want) {
		t.Errorf("Declared names after break = %v, want %v", got, want)
	}

	// An interface's method after the break must not be yielded.
	got = nil
	for name := range Declared(f) {
		got = append(got, name.Name)
		if name.Name == "A" {
			break
		}
	}
	if want := []string{"F", "L", "M", "A"}; !slices.Equal(got, want) {
		t.Errorf("Declared names after break at A = %v, want %v", got, want)
	}
}
