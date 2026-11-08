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

func TestLocalMethods(t *testing.T) {
	const src = `package p

type A interface{ Do(n int) }

type B interface {
	A
	Other()
}

type G[T any] interface{ Do(v T) }

type C interface{ Do(s string) }

type S struct{}

func (S) Do(n int) {}

func (S) Lone() {}

func Do(n int) {}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := pkg.Scope().Lookup("S").Type().(*types.Named)
	do, okDo := pkg.Scope().Lookup("Do").(*types.Func)
	if !ok || !okDo {
		t.Fatal("S is not a named type or Do is not a function")
	}
	tests := []struct {
		fn   *types.Func
		want int
	}{
		// A's Do, B's (the embedded A's, so the same one) and G's, not C's.
		{s.Method(0), 3},
		{s.Method(1), 0},
		// A function is never fixed by an interface.
		{do, 0},
	}
	for _, tt := range tests {
		got := 0
		for range LocalMethods(pkg, tt.fn) {
			got++
		}
		if got != tt.want {
			t.Errorf("LocalMethods(%s) yielded %d methods, want %d", tt.fn.FullName(), got, tt.want)
		}
	}
	// Stopping early stops the walk.
	n := 0
	for range LocalMethods(pkg, s.Method(0)) {
		n++
		break
	}
	if n != 1 {
		t.Errorf("LocalMethods yielded %d methods before break, want 1", n)
	}
}
