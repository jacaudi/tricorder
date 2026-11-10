package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// installPlugin writes one version of the modern-go-guidelines plugin's use-modern-go
// skill under cache, laid out as Claude Code's plugin cache lays it out.
func installPlugin(t *testing.T, cache, version string, files map[string]string) {
	t.Helper()
	writeFiles(t, filepath.Join(cache, version, "skills", "use-modern-go"), files)
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		mode := os.FileMode(0o600)
		if strings.HasSuffix(name, ".sh") {
			mode = 0o700
		}
		if err := os.WriteFile(p, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestCopyNewestCopiesTheNewestPlugin(t *testing.T) {
	cache, skill := t.TempDir(), filepath.Join(t.TempDir(), "use-modern-go")
	installPlugin(t, cache, "1.9.0", map[string]string{"SKILL.md": "old", "scripts/VERSION": "v0.1.0\n", "scripts/run-tool.sh": "echo old\n"})
	installPlugin(t, cache, "1.10.0", map[string]string{"SKILL.md": "new", "scripts/VERSION": "v0.2.0\n", "scripts/run-tool.sh": "echo hi\n"})
	installPlugin(t, cache, "not-a-version", map[string]string{"SKILL.md": "junk"})

	if err := copyNewest(cache, skill); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"SKILL.md": "new", "scripts/run-tool.sh": "echo hi\n", "scripts/VERSION": "v0.2.0\n"} {
		if got := read(t, filepath.Join(skill, filepath.FromSlash(name))); got != want {
			t.Errorf("%s = %q, want %q (1.10.0 is newer than 1.9.0)", name, got, want)
		}
	}
	info, err := os.Stat(filepath.Join(skill, "scripts", "run-tool.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o100 == 0 {
		t.Errorf("run-tool.sh mode = %v, want it executable as upstream's is", info.Mode())
	}
	prov := read(t, filepath.Join(skill, "PROVENANCE.md"))
	for _, want := range []string{"Plugin version: 1.10.0", "`scripts/VERSION`): v0.2.0", "`SKILL.md`", "`scripts/run-tool.sh`", "Apache-2.0"} {
		if !strings.Contains(prov, want) {
			t.Errorf("PROVENANCE.md lacks %q:\n%s", want, prov)
		}
	}
}

func TestCopyNewestReplacesStaleFilesAndKeepsTheRest(t *testing.T) {
	cache, skill := t.TempDir(), t.TempDir()
	installPlugin(t, cache, "1.1.1", map[string]string{"SKILL.md": "new", "scripts/VERSION": "v0.1.1\n"})
	writeFiles(t, skill, map[string]string{"SKILL.md": "stale", "scripts/gone.sh": "x", "LICENSE": "license text", "references/guidelines.md": "generated"})

	if err := copyNewest(cache, skill); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(skill, "SKILL.md")); got != "new" {
		t.Errorf("SKILL.md = %q, want %q", got, "new")
	}
	if _, err := os.Stat(filepath.Join(skill, "scripts", "gone.sh")); err == nil {
		t.Error("scripts/gone.sh survived; upstream no longer ships it")
	}
	for name, want := range map[string]string{"LICENSE": "license text", "references/guidelines.md": "generated"} {
		if got := read(t, filepath.Join(skill, filepath.FromSlash(name))); got != want {
			t.Errorf("%s = %q, want it kept as %q", name, got, want)
		}
	}
}

// TestCopyNewestIsDeterministic is what lets go generate leave a committed copy of the
// same plugin version unchanged: a second run writes the same bytes.
func TestCopyNewestIsDeterministic(t *testing.T) {
	cache, skill := t.TempDir(), t.TempDir()
	installPlugin(t, cache, "1.1.1", map[string]string{"SKILL.md": "s", "scripts/VERSION": "v0.1.1\n"})
	if err := copyNewest(cache, skill); err != nil {
		t.Fatal(err)
	}
	first := read(t, filepath.Join(skill, "PROVENANCE.md"))
	if err := copyNewest(cache, skill); err != nil {
		t.Fatal(err)
	}
	if second := read(t, filepath.Join(skill, "PROVENANCE.md")); second != first {
		t.Errorf("PROVENANCE.md differs between two runs:\n%s\nthen\n%s", first, second)
	}
}

func TestCopyNewestFailsWithoutAPlugin(t *testing.T) {
	cache := t.TempDir()
	installPlugin(t, cache, "not-a-version", map[string]string{"SKILL.md": "junk"})
	skill := filepath.Join(t.TempDir(), "use-modern-go")
	if err := copyNewest(cache, skill); err == nil || !strings.Contains(err.Error(), "no use-modern-go skill") { //nolint:tricorder // errstrcmp: what the message names is the contract under test
		t.Fatalf("copyNewest error = %v, want one saying no use-modern-go skill is installed", err)
	}
	if _, err := os.Stat(skill); err == nil {
		t.Errorf("%s was created although nothing was copied", skill)
	}
}
