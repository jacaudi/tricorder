package modcheck_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// TestChildren lists, for each kind of type, the types that occur directly
// inside it.
func TestChildren(t *testing.T) {
	const src = `package p

type G[T any] struct{}
type Al = []int

var (
	basic int
	ptr   *int
	slc   []string
	arr   [2]bool
	ch    chan byte
	mp    map[string]float64
	fn    func(a int, b string) (bool, error)
	st    struct{ A int; b string }
	ifc   interface{ M(int) }
	named G[uint]
	al    Al
)

func F[T interface{ ~int | ~string }](x T) {}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{}).Check("p", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sig, ok := pkg.Scope().Lookup("F").Type().(*types.Signature)
	if !ok {
		t.Fatal("F is not a function")
	}
	constraint, ok := sig.TypeParams().At(0).Constraint().Underlying().(*types.Interface)
	if !ok {
		t.Fatal("the constraint of F's T is not an interface")
	}
	union := constraint.EmbeddedType(0)

	tests := []struct {
		name string
		typ  types.Type
		want []string
	}{
		{"a_basic_type_has_none", pkg.Scope().Lookup("basic").Type(), nil},
		{"pointer", pkg.Scope().Lookup("ptr").Type(), []string{"int"}},
		{"slice", pkg.Scope().Lookup("slc").Type(), []string{"string"}},
		{"array", pkg.Scope().Lookup("arr").Type(), []string{"bool"}},
		{"channel", pkg.Scope().Lookup("ch").Type(), []string{"byte"}},
		{"map_key_then_element", pkg.Scope().Lookup("mp").Type(), []string{"string", "float64"}},
		{"signature_parameters_then_results", pkg.Scope().Lookup("fn").Type(), []string{"int", "string", "bool", "error"}},
		{"signature_constraints_then_parameters", sig, []string{"interface{~int | ~string}", "T"}},
		{"struct_fields", pkg.Scope().Lookup("st").Type(), []string{"int", "string"}},
		{"interface_methods", pkg.Scope().Lookup("ifc").Type(), []string{"func(int)"}},
		{"interface_embedded_types", constraint, []string{"~int | ~string"}},
		{"union_terms", union, []string{"int", "string"}},
		{"named_type_arguments_only", pkg.Scope().Lookup("named").Type(), []string{"uint"}},
		{"an_alias_is_its_target", pkg.Scope().Lookup("al").Type(), []string{"[]int"}},
	}
	qualifier := func(*types.Package) string { return "" }
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, c := range modcheck.Children(tt.typ) {
				got = append(got, types.TypeString(c, qualifier))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("Children(%s) = %q, want %q", tt.typ, got, tt.want)
			}
		})
	}
}
