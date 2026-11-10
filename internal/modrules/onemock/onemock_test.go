package onemock_test

import (
	"fmt"
	"go/token"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules/onemock"
)

// report runs onemock, alone, over the fixture module under testdata.
func report(t *testing.T, fixture string) (*modcheck.Module, []modcheck.Finding) {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", fixture), nil)
	if err != nil {
		t.Fatalf("Load(%s): %v", fixture, err)
	}
	findings, err := modcheck.Report(m, []modcheck.Rule{onemock.New()}, nil)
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

// The four libraries the mixed fixture imports, by import path.
const (
	golangMock = "github.com/golang/mock/gomock"
	uberMock   = "go.uber.org/mock/gomock"
	testify    = "github.com/stretchr/testify/mock"
	minimock   = "github.com/gojuno/minimock/v3"
)

// message is the finding's message as an anchored regexp: lib is this
// import's library and others the text after "also".
func message(lib, others string) string {
	return fmt.Sprintf(`^%s mixes mock libraries in the module \(also %s\); standardize on one \(go-standards §8\.4\)$`,
		regexp.QuoteMeta(lib), regexp.QuoteMeta(others))
}

// related is one related location: file:line:col and the library it imports.
type related struct{ pos, lib string }

type want struct {
	name    string
	pos     string // file:line:col of the import spec
	message string // anchored regexp
	related []related
}

// TestReportsEveryImportOfAMixedModule lists every finding of the mixed
// fixture, which imports four mock libraries: golang's gomock (a's lib.go and
// its in-package test), uber's gomock (that test, and twice in b), testify's
// mock (a's external test package) and minimock (a generated file in c). The
// generated import counts toward the libraries but is never reported, so
// c/gen.go has no finding. n imports testify/assert, which is not a mock library: it neither
// reports nor counts. Each finding relates the first import, in position
// order, of every other library, in library-path order: gomock's is the test
// file, which sorts before lib.go although the plain package is visited first.
func TestReportsEveryImportOfAMixedModule(t *testing.T) {
	tests := []want{
		{
			"a_plain_import_in_an_in_package_test", "a/a_test.go:4:2", message(golangMock, minimock+", "+testify+", "+uberMock),
			[]related{{"c/gen.go:6:8", minimock}, {"a/x_test.go:3:8", testify}, {"a/a_test.go:5:2", uberMock}},
		},
		{
			"an_aliased_import_in_the_same_test", "a/a_test.go:5:2", message(uberMock, minimock+", "+golangMock+", "+testify),
			[]related{{"c/gen.go:6:8", minimock}, {"a/a_test.go:4:2", golangMock}, {"a/x_test.go:3:8", testify}},
		},
		{
			"the_same_library_in_a_plain_file_sorts_after_the_test_file", "a/lib.go:4:8", message(golangMock, minimock+", "+testify+", "+uberMock),
			[]related{{"c/gen.go:6:8", minimock}, {"a/x_test.go:3:8", testify}, {"a/a_test.go:5:2", uberMock}},
		},
		{
			"an_import_in_an_external_test_package", "a/x_test.go:3:8", message(testify, minimock+", "+golangMock+", "+uberMock),
			[]related{{"c/gen.go:6:8", minimock}, {"a/a_test.go:4:2", golangMock}, {"a/a_test.go:5:2", uberMock}},
		},
		{
			"a_blank_import_of_the_same_library_as_the_next", "b/b.go:4:8", message(uberMock, minimock+", "+golangMock+", "+testify),
			[]related{{"c/gen.go:6:8", minimock}, {"a/a_test.go:4:2", golangMock}, {"a/x_test.go:3:8", testify}},
		},
		{
			"the_second_import_of_one_library_in_a_package", "b/b2.go:3:8", message(uberMock, minimock+", "+golangMock+", "+testify),
			[]related{{"c/gen.go:6:8", minimock}, {"a/a_test.go:4:2", golangMock}, {"a/x_test.go:3:8", testify}},
		},
	}
	m, findings := report(t, "mixed")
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
		if f.Rule != "onemock" {
			t.Errorf("finding %s has rule %q, want onemock", w.pos, f.Rule)
		}
		if !regexp.MustCompile(w.message).MatchString(f.Message) {
			t.Errorf("finding %s message = %q, want it to match %s", w.pos, f.Message, w.message)
		}
		if len(f.Related) != len(w.related) {
			t.Errorf("finding %s has %d related locations, want %d", w.pos, len(f.Related), len(w.related))
			continue
		}
		for j, wr := range w.related {
			rel := f.Related[j]
			if got := at(t, m, rel.Pos); got != wr.pos {
				t.Errorf("finding %s: related %d at %s, want %s", w.pos, j, got, wr.pos)
			}
			if want := "imports " + wr.lib; rel.Message != want {
				t.Errorf("finding %s: related %d message = %q, want %q", w.pos, j, rel.Message, want)
			}
		}
	}
}

// One mock library, imported in two packages next to a testify package that
// is not a mock library, is the standard's "standardize on one": no finding.
func TestOneLibraryIsNotReported(t *testing.T) {
	m, findings := report(t, "single")
	for _, f := range findings {
		t.Errorf("unexpected finding %s: %s", at(t, m, f.Pos), f.Message)
	}
}
