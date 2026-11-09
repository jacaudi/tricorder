package modcheck_test

import (
	"go/types"
	"maps"
	"slices"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// typeNamed returns the type declared as name in the package at pkgPath.
func typeNamed(t *testing.T, m *modcheck.Module, pkgPath, name string) *types.TypeName {
	t.Helper()
	for _, obj := range m.Defs() {
		if tn, ok := obj.(*types.TypeName); ok && tn.Name() == name && tn.Pkg().Path() == pkgPath {
			return tn
		}
	}
	t.Fatalf("type %s.%s is not declared", pkgPath, name)
	return nil
}

// qualified names a type as package.Name, the form the tests compare.
func qualified(tn *types.TypeName) string { return tn.Pkg().Name() + "." + tn.Name() }

func names(tns []*types.TypeName) []string {
	var out []string
	for _, tn := range tns {
		out = append(out, qualified(tn))
	}
	return out
}

func TestImplementationsCountsEverySignatureShape(t *testing.T) {
	const s = "fixture/shapes/s"
	tests := []struct {
		name  string
		iface string
		want  []string
	}{
		{name: "named_vs_unnamed_parameters_and_results", iface: "Names", want: []string{"s.unnamed"}},
		{name: "interface_vs_any", iface: "Anys", want: []string{"s.anyImpl"}},
		{name: "byte_vs_uint8", iface: "Bytes", want: []string{"s.uint8Impl"}},
		{name: "promoted_method_with_named_results", iface: "Promoted", want: []string{"s.base", "s.wrapper"}},
	}
	m := load(t, "shapes")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := names(m.Implementations(typeNamed(t, m, s, tt.iface)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Implementations(%s) = %q, want %q", tt.iface, got, tt.want)
			}
		})
	}
}

func TestImplementationsAcrossTestVariants(t *testing.T) {
	const p = "fixture/variants/p"
	tests := []struct {
		name  string
		iface string
		pkg   string
		want  []string
	}{
		{
			// Sink's method mentions p.Item. The in-package fake is typed against
			// p [p.test], the external fake against p [p.test] too, so neither
			// implements the plain package's Sink by object identity.
			name:  "in_package_fake_and_external_test_fake",
			iface: "Sink",
			pkg:   p,
			want:  []string{"p.Real", "p.fake", "p_test.xfake"},
		},
		{
			// The external test package reaches r only through s (p_test -> s -> r)
			// and r imports p, so r is rebuilt against p [p.test]: its Taker is a
			// third object, two imports away, found only by a transitive closure.
			name:  "interface_in_a_package_rebuilt_for_the_external_test",
			iface: "Taker",
			pkg:   "fixture/variants/r",
			want:  []string{"p_test.xtaker"},
		},
		{name: "a_non_interface_has_no_implementations", iface: "Item", pkg: p, want: nil},
	}
	m := load(t, "variants")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := names(m.Implementations(typeNamed(t, m, tt.pkg, tt.iface)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Implementations(%s) = %q, want %q", tt.iface, got, tt.want)
			}
		})
	}
}

func TestSingleImpl(t *testing.T) {
	tests := []struct {
		name      string
		pkg       string
		wantImpl  string // "" when not reported
		wantCount int    // every implementation, test-like ones included
	}{
		{name: "zero_implementations", pkg: "zero", wantCount: 0},
		{name: "one_in_another_package", pkg: "one", wantImpl: "oneimpl.Adapter", wantCount: 1},
		{name: "one_in_the_interfaces_own_package", pkg: "ownpkg", wantImpl: "ownpkg.Adapter", wantCount: 1},
		{name: "two_production_types", pkg: "two", wantCount: 2},
		{name: "one_production_type_and_a_fake", pkg: "testfake", wantCount: 2},
		{name: "only_a_fake_in_a_test_file", pkg: "fakeonly", wantCount: 1},
		{name: "only_a_fake_in_the_external_test_package", pkg: "xtestonly", wantCount: 1},
		{name: "only_a_generated_mock", pkg: "generated", wantCount: 1},
		{name: "only_a_type_in_a_package_named_test", pkg: "doublepkg", wantCount: 1},
		{name: "implementation_imports_the_interface_package", pkg: "cycle", wantCount: 1},
		{name: "implementation_imports_it_transitively", pkg: "trans", wantCount: 1},
		{name: "a_generic_type_is_not_counted", pkg: "generic", wantImpl: "generic.Adapter", wantCount: 1},
		{name: "an_alias_is_not_a_second_implementation", pkg: "alias", wantImpl: "alias.Adapter", wantCount: 1},
		{name: "a_struct_embedding_the_interface_counts", pkg: "embed", wantImpl: "embed.Wrapper", wantCount: 1},
		{name: "a_function_local_type_counts", pkg: "local", wantImpl: "local.wrapper", wantCount: 1},
	}
	m := load(t, "single")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			iface := typeNamed(t, m, "fixture/single/"+tt.pkg, "Port")
			if got := len(m.Implementations(iface)); got != tt.wantCount {
				t.Errorf("len(Implementations) = %d, want %d: %q", got, tt.wantCount, names(m.Implementations(iface)))
			}
			impl, ok := m.SingleImpl(iface)
			if ok != (tt.wantImpl != "") {
				t.Fatalf("SingleImpl ok = %v, want %v", ok, tt.wantImpl != "")
			}
			if ok && qualified(impl) != tt.wantImpl {
				t.Errorf("SingleImpl = %s, want %s", qualified(impl), tt.wantImpl)
			}
			if !ok && impl != nil {
				t.Errorf("SingleImpl returned %s with ok false", qualified(impl))
			}
		})
	}
}

func TestTestLike(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
		typ  string
		want bool
	}{
		{name: "production_type", pkg: "oneimpl", typ: "Adapter", want: false},
		{name: "type_in_a_test_file", pkg: "fakeonly", typ: "fake", want: true},
		{name: "type_in_the_external_test_package", pkg: "xtestonly_test", typ: "fake", want: true},
		{name: "type_in_a_generated_file", pkg: "generated", typ: "Mock", want: true},
		{name: "type_in_a_package_named_test", pkg: "doublepkg/porttest", typ: "Fake", want: true},
		{name: "a_generated_neighbour_does_not_taint_the_package", pkg: "generated", typ: "Port", want: false},
	}
	m := load(t, "single")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.TestLike(typeNamed(t, m, "fixture/single/"+tt.pkg, tt.typ)); got != tt.want {
				t.Errorf("TestLike(%s.%s) = %v, want %v", tt.pkg, tt.typ, got, tt.want)
			}
		})
	}
}

func TestReferencesCountsEachUseSiteOncePerPackage(t *testing.T) {
	m := load(t, "refs")
	got := m.References(typeNamed(t, m, "fixture/refs/a", "Walker"))
	// a.go uses Walker three times (a parameter, a variable, an embedding),
	// each seen in both a and a [a.test]; a_test.go once; the external test
	// package once, under its own path; package b twice. The declaration is
	// not a reference.
	want := map[string]int{
		"fixture/refs/a":      4,
		"fixture/refs/a_test": 1,
		"fixture/refs/b":      2,
	}
	if !maps.Equal(got, want) {
		t.Errorf("References = %v, want %v", got, want)
	}
}

func TestReferencesIgnoresTheDeclarationsOwnType(t *testing.T) {
	m := load(t, "refs")
	// Node names itself in its declaration and is used once, by Visit; Tree
	// only names itself, so nothing references it (D241: unused, not "used only
	// internally").
	if got, want := m.References(typeNamed(t, m, "fixture/refs/a", "Node")), (map[string]int{"fixture/refs/a": 1}); !maps.Equal(got, want) {
		t.Errorf("References(Node) = %v, want %v", got, want)
	}
	if got := m.References(typeNamed(t, m, "fixture/refs/a", "Tree")); len(got) != 0 {
		t.Errorf("References(Tree) = %v, want none", got)
	}
}

func TestInterfacesThatAreNotPackageLevelAreNotJudged(t *testing.T) {
	m := load(t, "single")
	const path = "fixture/single/localiface"
	var local *types.TypeName
	for _, obj := range m.Defs() {
		if tn, ok := obj.(*types.TypeName); ok && tn.Name() == "Port" && tn.Pkg().Path() == path && tn.Parent() != tn.Pkg().Scope() {
			local = tn
		}
	}
	if local == nil {
		t.Fatal("the function-local Port is not declared")
	}
	if got := m.Implementations(local); got != nil {
		t.Errorf("Implementations(local Port) = %q, want nil", names(got))
	}
	if impl, ok := m.SingleImpl(local); ok || impl != nil {
		t.Errorf("SingleImpl(local Port) = %v, %v, want nil, false", impl, ok)
	}
	if got := m.References(local); got != nil {
		t.Errorf("References(local Port) = %v, want nil", got)
	}
	// The package-level Port of the same name is still judged.
	pkgLevel := typeNamed(t, m, path, "Port")
	if impl, ok := m.SingleImpl(pkgLevel); !ok || qualified(impl) != "localiface.Adapter" {
		t.Errorf("SingleImpl(package-level Port) = %v, %v, want localiface.Adapter", impl, ok)
	}
}

func TestExportedInterface(t *testing.T) {
	tests := []struct {
		name string // the declaration's name
		why  string
		want bool
	}{
		{name: "Method", why: "an exported interface with a method", want: true},
		{name: "Embeds", why: "a method set through an embedded interface", want: true},
		{name: "secret", why: "unexported"},
		{name: "Alias", why: "an alias is not a named type"},
		{name: "Gen", why: "generic"},
		{name: "Constraint", why: "a type term makes it a constraint"},
		{name: "Union", why: "type terms and no method"},
		{name: "Empty", why: "no method"},
		{name: "Struct", why: "not an interface"},
		{name: "Func", why: "not an interface"},
		{name: "TestMethod", why: "declared in a _test.go file"},
		{name: "Adjusted", why: "a //line directive naming a _test.go file does not make it a test file", want: true},
		{name: "Local", why: "declared in a function"},
		{name: "Q", why: "a type parameter whose constraint has a method"},
	}
	m := load(t, "kinds")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tn := typeNamed(t, m, "fixture/kinds", tt.name)
			if got := m.ExportedInterface(tn); got != tt.want {
				t.Errorf("ExportedInterface(%s) = %v, want %v (%s)", tt.name, got, tt.want, tt.why)
			}
		})
	}
}

// InTestFile is judged on the file as written on disk: a //line directive that
// prints a non-test file as a test file (or the reverse) does not change it.
func TestInTestFile(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{name: "Method", want: false},
		{name: "TestMethod", want: true},
		{name: "Adjusted", want: false},
	}
	m := load(t, "kinds")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tn := typeNamed(t, m, "fixture/kinds", tt.name)
			if got := m.InTestFile(tn.Pos()); got != tt.want {
				t.Errorf("InTestFile(%s) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}
