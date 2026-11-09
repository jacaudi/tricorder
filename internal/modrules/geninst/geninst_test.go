package geninst_test

import (
	"fmt"
	"go/token"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules/geninst"
)

// report runs geninst over the fixture module under testdata.
func report(t *testing.T, fixture string) (*modcheck.Module, []modcheck.Finding) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", fixture), nil)
	if err != nil {
		t.Fatalf("Load(%s): %v", fixture, err)
	}
	findings, err := modcheck.Report(m, []modcheck.Rule{geninst.New()}, nil)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	return m, findings
}

// at renders a position as file:line:col, the file relative to the module's
// working directory.
func at(t *testing.T, m *modcheck.Module, pos token.Position) string {
	t.Helper()
	rel, err := filepath.Rel(m.WorkDir, pos.Filename)
	if err != nil {
		t.Fatalf("relative path of %s: %v", pos.Filename, err)
	}
	return fmt.Sprintf("%s:%d:%d", filepath.ToSlash(rel), pos.Line, pos.Column)
}

// message is design §5.4's message as an anchored regexp. what is "func last",
// "type Box" or "method S.mapOne"; list is the type-argument list as the
// message prints it, and both places of the message print the same text.
func message(what, list string) string {
	return fmt.Sprintf(`^generic %[1]s is instantiated only with %[2]s in the module; `+
		`write it for %[2]s and add type parameters when a second type appears \(Google style: generics\)$`,
		regexp.QuoteMeta(what), regexp.QuoteMeta(list))
}

type want struct {
	name    string
	pos     string // file:line:col of the declaration's name
	message string // anchored regexp
}

// check compares the findings with the table, both ways: a finding no row
// names is a defect, so every declaration the fixture leaves out of the table
// is a case that must not report.
func check(t *testing.T, fixture string, tests []want) {
	t.Helper()
	m, findings := report(t, fixture)
	got := map[string]modcheck.Finding{}
	for _, f := range findings {
		got[at(t, m, f.Pos)] = f
	}
	for _, tt := range tests {
		f, ok := got[tt.pos]
		if !ok {
			t.Errorf("missing finding at %s (%s)", tt.pos, tt.name)
			continue
		}
		delete(got, tt.pos)
		if f.Rule != "geninst" {
			t.Errorf("finding %s has rule %q, want geninst", tt.pos, f.Rule)
		}
		if !regexp.MustCompile(tt.message).MatchString(f.Message) {
			t.Errorf("finding %s (%s) message = %q, want it to match %s", tt.pos, tt.name, f.Message, tt.message)
		}
		if len(f.Related) != 0 {
			t.Errorf("finding %s has %d related locations, want none", tt.pos, len(f.Related))
		}
	}
	for pos, f := range got {
		t.Errorf("unexpected finding %s: %s", pos, f.Message)
	}
}

// TestReportsAGenericWithOneInstantiation lists every finding of the module
// fixture. Every other generic of it is a case that must not report: twice
// (two lists); inner, mixed, the viaX functions and wrapper (instantiated
// through another generic's type parameter, in each type shape); holder, zero
// (no instantiation); viaTest (a test file adds a second list); viaGen (so does
// a generated file); SameName (two types named alike in packages named alike
// are two lists); duo and swapFn (own type parameters in another order or
// shape are instantiations with other types); viaRec and holderRec (a
// recursive local type holding holderRec's type parameter); inTest and inXTest
// (declared in test files); and lib's exported Exported and Set (importable
// package).
func TestReportsAGenericWithOneInstantiation(t *testing.T) {
	const one = "internal/one/one.go"
	check(t, "module", []want{
		{"a_type_with_methods_and_a_renamed_receiver_parameter", one + ":9:6", message("type Box", "int")},
		{"a_recursive_function_inferred", one + ":24:6", message("func Walk", "string")},
		{"two_type_arguments_are_one_list", one + ":33:6", message("func Pair", "[int, string]")},
		{"inferred_and_explicit_are_one_list", one + ":38:6", message("func both", "int")},
		{"instantiated_from_a_generic_but_instantiated_once_itself", one + ":56:6", message("func outer", "int")},
		{"instantiated_through_an_alias", one + ":95:6", message("type cell", "int")},
		{"a_recursive_generic_type", one + ":130:6", message("type node", "int")},
		{"own_type_parameters_in_order_are_the_identity", one + ":183:6", message("type idPair", "[int, string]")},
		{"a_recursive_call_in_order_is_the_identity", one + ":193:6", message("func idFn", "[int, string]")},
		{"a_line_directive_moves_the_printed_position", "internal/linedir/moved.go:100:6", message("func moved", "int")},
		{"a_predeclared_type_argument", one + ":135:6", message("func viaErr", "error")},
		{"the_same_list_from_two_packages_and_a_test_file", one + ":100:6", message("func Shared", "int")},
		{"an_argument_of_the_declaring_package_is_unqualified", one + ":108:6", message("func ownArg", "Thing")},
		{"unqualified_from_the_test_variant_too", one + ":114:6", message("func ownTest", "Thing")},
		{"an_argument_of_another_package_is_qualified_by_its_name", one + ":117:6", message("func Qual", "*two.Item")},
		{"instantiated_from_the_external_test_package", "internal/xt/xt.go:5:6", message("func Gen", "int")},
		{"an_unexported_function_in_an_importable_package", "lib/lib.go:7:6", message("func unexported", "int")},
		{"an_unexported_type_in_an_importable_package", "lib/lib.go:11:6", message("type set", "int")},
		{"an_exported_function_in_package_main", "cmd/app/main.go:5:6", message("func Exported", "int")},
	})
}

// TestReportsAGenericMethod is the generic-method fixture: its own module,
// declaring go 1.27, where a method may have type parameters. Not reported:
// Box.Twice (two lists), Box.Inner (only from Box.Outer's type parameter),
// Box.Unused (none), Pair (see the Pair.With row), the method declared in a test
// file, and lib's exported methods, whatever their receiver.
func TestReportsAGenericMethod(t *testing.T) {
	const gm = "internal/gm/gm.go"
	check(t, "methods", []want{
		{"a_generic_type_with_generic_methods", gm + ":4:6", message("type Box", "int")},
		{"a_method_inferred", gm + ":7:17", message("method Box.Map", "string")},
		{"a_pointer_receiver_is_named_by_its_base_type", gm + ":10:18", message("method Box.PtrMap", "int")},
		{"a_recursive_method", gm + ":13:17", message("method Box.Rec", "int")},
		{"instantiated_from_a_method_but_instantiated_once_itself", gm + ":20:17", message("method Box.Outer", "int")},
		{"a_method_whose_result_names_the_receivers_generic_type", gm + ":32:21", message("method Pair.With", "bool")},
		{"a_method_declared_through_an_alias", gm + ":51:10", message("method S.AM", "int")},
		{"a_pointer_receiver_declared_through_an_alias", gm + ":53:11", message("method S.PM", "string")},
		{"a_method_declared_through_an_alias_of_a_pointer_type", gm + ":63:10", message("method S.PP", "bool")},
		{"an_unexported_method_of_an_exported_type", "lib/lib.go:16:13", message("method Open.mapOne", "int")},
	})
}
