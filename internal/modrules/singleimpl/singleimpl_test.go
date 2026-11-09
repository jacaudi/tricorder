package singleimpl_test

import (
	"fmt"
	"go/token"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules/singleimpl"
)

// report runs singleimpl, alone, over the fixture module under testdata.
func report(t *testing.T, fixture string) (*modcheck.Module, []modcheck.Finding) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", fixture), nil)
	if err != nil {
		t.Fatalf("Load(%s): %v", fixture, err)
	}
	findings, err := modcheck.Report(m, []modcheck.Rule{singleimpl.New()}, nil)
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

// The two messages of design §5.1, in full. They differ by the breaking-change
// clause an importable package adds.
const (
	messageHead   = `^exported interface Port has one implementation in the module, %s; use the concrete type and add the interface when a second implementation appears`
	messageHidden = messageHead + ` \(personal Go standards §12\)$`
	messageLib    = messageHead + `, unless other modules use it: removing it is a breaking change for modules that name it \(personal Go standards §12\)$`
)

type want struct {
	name       string // for the failure message
	pos        string // file:line:col of the interface's name
	message    string // anchored regexp
	relPos     string // the implementation's declaration
	relMessage string // anchored regexp
}

// TestReportsOneImplementation lists every finding the fixture module must
// produce. Every other package of it is a case that must not report; each is
// named by its directory.
func TestReportsOneImplementation(t *testing.T) {
	// Not reported: withfake (a production type and a fake), fakeonly,
	// xfakeonly (a fake in the external test package), doublepkg (a type in
	// a package named porttest), generated (a generated mock), cycle (the
	// implementation imports the interface's package), generic, constraint,
	// testport (the interface is in a _test.go file), zero, two, unexported,
	// local (an interface declared in a function), genport (the interface is
	// in a generated file), ignored (a //tricorder:ignore directive),
	// deepport (the implementation is in an internal package the interface's
	// package cannot import) and mainport (the implementation is in package
	// main).
	tests := []want{
		{
			name: "alias",
			pos:  "alias/alias.go:5:6", message: fmt.Sprintf(messageLib, `Adapter`),
			relPos: "alias/alias.go:11:6", relMessage: `^implementation Adapter$`,
		},
		{
			name: "a_struct_that_embeds_the_interface",
			pos:  "embed/embed.go:5:6", message: fmt.Sprintf(messageLib, `Wrapper`),
			relPos: "embed/embed.go:8:6", relMessage: `^implementation Wrapper$`,
		},
		{
			name: "an_internal_package_gets_the_short_message",
			pos:  "internal/hidden/hidden.go:5:6", message: fmt.Sprintf(messageHidden, `hiddenimpl\.Adapter`),
			relPos: "internal/hiddenimpl/hiddenimpl.go:5:6", relMessage: `^implementation hiddenimpl\.Adapter$`,
		},
		{
			name: "a_line_directive_moves_the_printed_position",
			pos:  "linedir/moved.go:100:6", message: fmt.Sprintf(messageLib, `Adapter`),
			relPos: "linedir/moved.go:103:6", relMessage: `^implementation Adapter$`,
		},
		{
			name: "the_message_follows_the_interfaces_package_not_the_implementations",
			pos:  "mixed/mixed.go:6:6", message: fmt.Sprintf(messageLib, `impl\.Adapter`),
			relPos: "mixed/internal/impl/impl.go:5:6", relMessage: `^implementation impl\.Adapter$`,
		},
		{
			name: "an_internal_package_under_a_parent_the_interface_sits_below_can_be_imported",
			pos:  "nested/port/port.go:6:6", message: fmt.Sprintf(messageLib, `impl\.Adapter`),
			relPos: "nested/internal/impl/impl.go:5:6", relMessage: `^implementation impl\.Adapter$`,
		},
		{
			name: "an_importable_package_names_the_breaking_change",
			pos:  "one/one.go:5:6", message: fmt.Sprintf(messageLib, `oneimpl\.Adapter`),
			relPos: "oneimpl/oneimpl.go:5:6", relMessage: `^implementation oneimpl\.Adapter$`,
		},
		{
			name: "the_implementation_in_the_interfaces_own_package",
			pos:  "ownpkg/ownpkg.go:5:6", message: fmt.Sprintf(messageLib, `Adapter`),
			relPos: "ownpkg/ownpkg.go:8:6", relMessage: `^implementation Adapter$`,
		},
		{
			name: "same_package_name_in_two_paths_is_still_qualified",
			pos:  "samename/a/a.go:6:6", message: fmt.Sprintf(messageLib, `x\.Adapter`),
			relPos: "samename/b/b.go:5:6", relMessage: `^implementation x\.Adapter$`,
		},
	}
	m, findings := report(t, "module")
	for i := range max(len(tests), len(findings)) {
		if i >= len(findings) {
			t.Errorf("missing finding %d: %s", i, tests[i].pos)
			continue
		}
		f := findings[i]
		if i >= len(tests) {
			t.Errorf("unexpected finding %s: %s", at(t, m, f.Pos), f.Message)
			continue
		}
		w := tests[i]
		if got := at(t, m, f.Pos); got != w.pos {
			t.Errorf("finding %d at %s, want %s (%s)", i, got, w.pos, w.name)
		}
		if f.Rule != "singleimpl" {
			t.Errorf("finding %s has rule %q, want singleimpl", w.pos, f.Rule)
		}
		if !regexp.MustCompile(w.message).MatchString(f.Message) {
			t.Errorf("finding %s message = %q, want it to match %s", w.pos, f.Message, w.message)
		}
		if len(f.Related) != 1 {
			t.Errorf("finding %s has %d related locations, want 1", w.pos, len(f.Related))
			continue
		}
		rel := f.Related[0]
		if got := at(t, m, rel.Pos); got != w.relPos {
			t.Errorf("finding %s: related location at %s, want %s", w.pos, got, w.relPos)
		}
		if !regexp.MustCompile(w.relMessage).MatchString(rel.Message) {
			t.Errorf("finding %s: related message = %q, want it to match %s", w.pos, rel.Message, w.relMessage)
		}
	}
}

// An empty interface is satisfied by every type, so the module's one type is
// its one implementation; only the method-set guard keeps it out.
func TestEmptyInterfaceIsNotReported(t *testing.T) {
	m, findings := report(t, "empty")
	for _, f := range findings {
		t.Errorf("unexpected finding %s: %s", at(t, m, f.Pos), f.Message)
	}
}
