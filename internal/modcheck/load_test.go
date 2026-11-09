package modcheck_test

import (
	"go/types"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// load loads the fixture module under testdata, failing the test on error.
func load(t *testing.T, fixture string, tags ...string) *modcheck.Module {
	t.Helper()
	m, err := modcheck.Load(t.Context(), filepath.Join("testdata", fixture), tags)
	if err != nil {
		t.Fatalf("Load(%s): %v", fixture, err)
	}
	return m
}

// pkgIDs returns the IDs of the module's analysed packages.
func pkgIDs(m *modcheck.Module) []string {
	ids := make([]string, 0, len(m.Pkgs))
	for _, p := range m.Pkgs {
		ids = append(ids, p.ID)
	}
	return ids
}

func samePath(t *testing.T, got, want string) {
	t.Helper()
	g, err := filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", got, err)
	}
	w, err := filepath.EvalSymlinks(want)
	if err != nil {
		t.Fatalf("EvalSymlinks(%s): %v", want, err)
	}
	if g != w {
		t.Errorf("path = %s, want %s", got, want)
	}
}

func TestLoadAnalysesTheMainModuleWithTestVariants(t *testing.T) {
	m := load(t, "variants")

	if m.Path != "fixture/variants" {
		t.Errorf("Path = %q, want fixture/variants", m.Path)
	}
	root, err := filepath.Abs(filepath.Join("testdata", "variants"))
	if err != nil {
		t.Fatal(err)
	}
	samePath(t, m.Root, root)
	samePath(t, m.WorkDir, root)

	ids := pkgIDs(m)
	if !slices.IsSorted(ids) {
		t.Errorf("Pkgs are not in ID order, so a plain package may follow its variants: %q", ids)
	}
	for _, want := range []string{
		"fixture/variants/p",
		"fixture/variants/p [fixture/variants/p.test]",
		"fixture/variants/p_test [fixture/variants/p.test]",
		"fixture/variants/r",
	} {
		if !slices.Contains(ids, want) {
			t.Errorf("package %q not loaded; have %q", want, ids)
		}
	}
	for _, p := range m.Pkgs {
		if strings.HasSuffix(p.ID, ".test") {
			t.Errorf("generated test main %q is analysed", p.ID)
		}
		if p.Module == nil || p.Module.Path != m.Path {
			t.Errorf("package %q is outside the main module", p.ID)
		}
	}
}

func TestLoadFromASubdirectoryKeepsBothDirectories(t *testing.T) {
	sub := filepath.Join("testdata", "directives", "d")
	m, err := modcheck.Load(t.Context(), sub, nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	root, _ := filepath.Abs(filepath.Join("testdata", "directives"))
	work, _ := filepath.Abs(sub)
	samePath(t, m.Root, root)
	samePath(t, m.WorkDir, work)
	if len(m.Pkgs) == 0 {
		t.Error("no packages: the whole module must load from a subdirectory")
	}
}

func TestLoadAppliesBuildTags(t *testing.T) {
	tests := []struct {
		name string
		tags []string
		want bool
	}{
		{name: "without_the_tag", tags: nil, want: false},
		{name: "with_the_tag", tags: []string{"special"}, want: true},
		{name: "another_tag", tags: []string{"other"}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := load(t, "tags", tt.tags...)
			if got := declared(m, "Special"); got != tt.want {
				t.Errorf("Special declared = %v, want %v", got, tt.want)
			}
			if !declared(m, "Always") {
				t.Error("Always is missing")
			}
		})
	}
}

// declared reports whether the module declares a type named name.
func declared(m *modcheck.Module, name string) bool {
	for _, obj := range m.Defs() {
		if _, ok := obj.(*types.TypeName); ok && obj.Name() == name {
			return true
		}
	}
	return false
}

func TestLoadFailures(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		want string
	}{
		{
			name: "a_type_error_is_path_line_col_message",
			dir:  filepath.Join("testdata", "typeerr"),
			// Every error, once (bad_test.go gives each a second, variant copy), in order.
			want: `^.*typeerr/bad\.go:3:13: cannot use "s" \(untyped string constant\) as int value in variable declaration\n` +
				`.*typeerr/worse\.go:3:16: cannot use 1 \(untyped int constant\) as string value in variable declaration$`,
		},
		{
			name: "a_directory_outside_any_module",
			dir:  t.TempDir(),
			want: `^not inside a Go module$`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := modcheck.Load(t.Context(), tt.dir, nil)
			if err == nil {
				t.Fatalf("Load = %v, nil; want an error", m)
			}
			if !regexp.MustCompile(tt.want).MatchString(err.Error()) {
				t.Errorf("Load error = %q, want it to match %s", err, tt.want)
			}
		})
	}
}

// packageNamed returns the loaded package with the given ID.
func packageNamed(t *testing.T, m *modcheck.Module, id string) *packages.Package {
	t.Helper()
	for _, p := range m.Pkgs {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("package %q not loaded; have %q", id, pkgIDs(m))
	return nil
}

func TestLoadHonoursGoWorkAndKeepsToTheWorkingDirectorysModule(t *testing.T) {
	tests := []struct {
		name    string
		dir     string
		path    string
		want    string
		notWant string
	}{
		{name: "root_module", dir: "workspace", path: "fixture/ws", want: "fixture/ws/a", notWant: "fixture/ws/inner/b"},
		{name: "nested_module", dir: filepath.Join("workspace", "inner"), path: "fixture/ws/inner", want: "fixture/ws/inner/b", notWant: "fixture/ws/a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := load(t, tt.dir)
			if m.Path != tt.path {
				t.Errorf("Path = %q, want %q", m.Path, tt.path)
			}
			ids := pkgIDs(m)
			if !slices.Contains(ids, tt.want) || slices.Contains(ids, tt.notWant) {
				t.Errorf("packages = %q, want %q and not %q", ids, tt.want, tt.notWant)
			}
		})
	}
}

func TestKeyIsOneAcrossTestVariants(t *testing.T) {
	m := load(t, "variants")
	plain := packageNamed(t, m, "fixture/variants/p").Types.Scope().Lookup("Sink")
	variant := packageNamed(t, m, "fixture/variants/p [fixture/variants/p.test]").Types.Scope().Lookup("Sink")
	other := packageNamed(t, m, "fixture/variants/p").Types.Scope().Lookup("Item")

	if plain == variant {
		t.Fatal("p and p [p.test] share a types.Object; the premise of D236 does not hold")
	}
	if got, want := m.Key(variant.Pos()), m.Key(plain.Pos()); got != want {
		t.Errorf("Key differs across variants: %q vs %q", got, want)
	}
	if m.Key(plain.Pos()) == m.Key(other.Pos()) {
		t.Errorf("Key is the same for two declarations: %q", m.Key(plain.Pos()))
	}
	if !regexp.MustCompile(`^.*/variants/p/p\.go:\d+:\d+$`).MatchString(m.Key(plain.Pos())) {
		t.Errorf("Key = %q, want file:line:col", m.Key(plain.Pos()))
	}
}

func TestImportable(t *testing.T) {
	tests := []struct {
		name string
		path string
		pkg  string
		want bool
	}{
		{name: "plain_package", path: "m/a", pkg: "a", want: true},
		{name: "internal_element", path: "m/internal/a", pkg: "a", want: false},
		{name: "internal_last_element", path: "m/a/internal", pkg: "internal", want: false},
		{name: "internal_first_element", path: "internal/a", pkg: "a", want: false},
		{name: "internal_is_a_substring_only", path: "m/internalx/a", pkg: "a", want: true},
		{name: "package_main", path: "m/cmd/tool", pkg: "main", want: false},
		{name: "package_main_at_the_root", path: "m", pkg: "main", want: false},
	}
	m := load(t, "variants")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := m.Importable(types.NewPackage(tt.path, tt.pkg)); got != tt.want {
				t.Errorf("Importable(%s, %s) = %v, want %v", tt.path, tt.pkg, got, tt.want)
			}
		})
	}
}

func TestDefsYieldsEachDeclarationOnceFromTheFirstVariant(t *testing.T) {
	m := load(t, "variants")
	type seen struct {
		n  int
		id string
	}
	got := map[string]*seen{}
	for pkg, obj := range m.Defs() {
		if _, ok := obj.(*types.TypeName); !ok {
			continue
		}
		s := got[obj.Name()]
		if s == nil {
			s = &seen{}
			got[obj.Name()] = s
		}
		s.n++
		s.id = pkg.ID
	}
	tests := []struct {
		name   string
		wantID string
	}{
		{name: "Sink", wantID: "fixture/variants/p"},
		{name: "Real", wantID: "fixture/variants/p"},
		{name: "fake", wantID: "fixture/variants/p [fixture/variants/p.test]"},
		{name: "xfake", wantID: "fixture/variants/p_test [fixture/variants/p.test]"},
		{name: "Taker", wantID: "fixture/variants/r"},
	}
	for _, tt := range tests {
		s := got[tt.name]
		switch {
		case s == nil:
			t.Errorf("%s is never yielded", tt.name)
		case s.n != 1:
			t.Errorf("%s yielded %d times, want once", tt.name, s.n)
		case s.id != tt.wantID:
			t.Errorf("%s yielded from %q, want %q", tt.name, s.id, tt.wantID)
		}
	}
}

func TestCanImport(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		toPkg    string
		want     bool
	}{
		{name: "plain_package", from: "m/a", to: "m/b", toPkg: "b", want: true},
		{name: "package_main_cannot_be_imported", from: "m/a", to: "m/cmd/tool", toPkg: "main", want: false},
		{name: "a_package_uses_itself", from: "m/cmd/tool", to: "m/cmd/tool", toPkg: "main", want: true},
		{name: "internal_of_the_importers_own_parent", from: "m/a", to: "m/internal/b", toPkg: "b", want: true},
		{name: "internal_below_the_importers_package", from: "m/a", to: "m/a/internal/b", toPkg: "b", want: true},
		{name: "internal_below_a_package_the_importer_is_under", from: "m/a/x", to: "m/a/internal/b", toPkg: "b", want: true},
		{name: "internal_of_a_sibling_branch", from: "m/internal/core", to: "m/cmd/tool/internal/adapter", toPkg: "adapter", want: false},
		{name: "internal_of_a_prefix_that_is_not_an_element", from: "m/ab", to: "m/a/internal/b", toPkg: "b", want: false},
		{name: "the_last_internal_element_decides", from: "m/a/internal/x", to: "m/a/internal/y/internal/b", toPkg: "b", want: false},
		{name: "internal_as_the_last_element", from: "m/a", to: "m/a/internal", toPkg: "internal", want: true},
		{name: "internal_as_the_last_element_of_a_sibling", from: "m/b", to: "m/a/internal", toPkg: "internal", want: false},
		{name: "internal_as_the_first_element", from: "m/a", to: "internal/b", toPkg: "b", want: true},
		{name: "internal_is_a_substring_only", from: "m/a", to: "m/internalx/b", toPkg: "b", want: true},
	}
	m := load(t, "variants")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to := types.NewPackage(tt.from, "from"), types.NewPackage(tt.to, tt.toPkg)
			if got := m.CanImport(from, to); got != tt.want {
				t.Errorf("CanImport(%s, %s) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}

// A module with no package at all is a failure, not an empty module that every
// rule reports clean and the command exits 0 on.
func TestLoadFailsWhenTheModuleHasNoPackage(t *testing.T) {
	want := regexp.MustCompile(`^no packages of module .*/nopkgs/go\.mod matched; run it in a module that has Go packages$`)
	if _, err := modcheck.Load(t.Context(), filepath.Join("testdata", "nopkgs"), nil); err == nil || !want.MatchString(err.Error()) {
		t.Errorf("Load = %v, want a no-packages-matched error naming the module's go.mod", err)
	}
}
