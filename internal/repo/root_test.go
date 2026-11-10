package repo

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// modulePath is the module whose repository these tests check.
const modulePath = "github.com/jacaudi/tricorder"

// moduleLine matches the module directive of a go.mod.
var moduleLine = regexp.MustCompile(`(?m)^module\s+(\S+)\s*$`)

// findRoot walks up from dir to the nearest directory whose go.mod declares
// modulePath. A go.mod of another module on the way, such as a testdata fixture's,
// is skipped.
func findRoot(dir string) (string, error) {
	for d := dir; ; d = filepath.Dir(d) {
		data, err := os.ReadFile(filepath.Join(d, "go.mod"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if m := moduleLine.FindSubmatch(data); len(m) == 2 && string(m[1]) == modulePath {
			return d, nil
		}
		if filepath.Dir(d) == d {
			return "", fmt.Errorf("no go.mod declaring module %s at or above %s", modulePath, dir)
		}
	}
}

// repoRoot returns the root of the repository the tests run in. A test's working
// directory is its package directory, so the other tests name files by their
// slash-separated path from this root, through repoPath and readFile.
func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("working directory: %v", err)
	}
	root, err := findRoot(wd)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// repoPath returns the file system path of rel, a slash-separated path from the repository root.
func repoPath(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(repoRoot(t), filepath.FromSlash(rel))
}

// readFile returns the text of rel, a slash-separated path from the repository root.
func readFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func TestFindRoot(t *testing.T) {
	const ours = "module github.com/jacaudi/tricorder\n\ngo 1.26.0\n"
	tests := []struct {
		name  string
		goMod map[string]string // directory (relative to the temp dir) -> go.mod text
		start string
		want  string // relative to the temp dir; "" means an error
	}{
		{"the_start_is_the_root", map[string]string{".": ours}, ".", "."},
		{"a_parent_is_the_root", map[string]string{".": ours}, "internal/repo", "."},
		{"a_nested_module_is_skipped", map[string]string{".": ours, "testdata/m": "module example.com/m\n"}, "testdata/m/p", "."},
		{"no_go_mod_at_all", nil, "a/b", ""},
		{"only_another_module", map[string]string{".": "module example.com/other\n"}, "a", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for rel, text := range tt.goMod {
				if err := os.MkdirAll(filepath.Join(dir, rel), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, rel, "go.mod"), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			start := filepath.Join(dir, tt.start)
			if err := os.MkdirAll(start, 0o750); err != nil {
				t.Fatal(err)
			}
			got, err := findRoot(start)
			if tt.want == "" {
				if err == nil {
					t.Errorf("findRoot(%s) = %q, want an error", tt.start, got)
				}
				return
			}
			if want := filepath.Join(dir, tt.want); err != nil || got != want {
				t.Errorf("findRoot(%s) = %q, %v; want %q", tt.start, got, err, want)
			}
		})
	}
}

// TestRepoRootIsThisRepository proves the helper the other tests read files through
// lands on the checkout: it holds RULES.md and the module's go.mod.
func TestRepoRootIsThisRepository(t *testing.T) {
	root := repoRoot(t)
	for _, name := range []string{"RULES.md", "go.mod", "doc.go"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Errorf("repo root %s: %v", root, err)
		}
	}
}
