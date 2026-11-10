package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
	cache, skill := t.TempDir(), filepath.Join(t.TempDir(), "use-modern-go")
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

// TestCopyNewestIsDeterministic is what lets `task skills:sync` leave a committed copy of the
// same plugin version unchanged: a second run writes the same bytes.
func TestCopyNewestIsDeterministic(t *testing.T) {
	cache, skill := t.TempDir(), filepath.Join(t.TempDir(), "use-modern-go")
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

// sum is the sha256 of text as PROVENANCE.md records it.
func sum(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

// names lists the entries of dir.
func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	return got
}

func TestCopyNewestRecordsEachCopiedFilesDigest(t *testing.T) {
	cache, skill := t.TempDir(), filepath.Join(t.TempDir(), "use-modern-go")
	installPlugin(t, cache, "1.1.1", map[string]string{"SKILL.md": "skill text", "scripts/VERSION": "v0.1.1\n"})
	if err := copyNewest(cache, skill); err != nil {
		t.Fatal(err)
	}
	prov := read(t, filepath.Join(skill, "PROVENANCE.md"))
	for _, want := range []string{"  - `SKILL.md` " + sum("skill text") + "\n", "  - `scripts/VERSION` " + sum("v0.1.1\n") + "\n"} {
		if !strings.Contains(prov, want) {
			t.Errorf("PROVENANCE.md lacks the line %q:\n%s", want, prov)
		}
	}
	if strings.Contains(prov, "checked") {
		t.Errorf("PROVENANCE.md asserts a check nobody made on this run:\n%s", prov)
	}
}

// TestCopyNewestLeavesTheCommittedCopyWhenItFails is the point of building the new tree
// beside the old one: a copy that fails half way must not leave a half-replaced skill.
func TestCopyNewestLeavesTheCommittedCopyWhenItFails(t *testing.T) {
	tests := []struct {
		name     string
		upstream map[string]string
	}{
		// Upstream ships a file where go generate writes one: copying the references we keep
		// onto it fails after the upstream files are already copied.
		{"a_file_collides_with_a_kept_reference", map[string]string{"SKILL.md": "new", "scripts/VERSION": "v0.2.0\n", "references/guidelines.md": "upstream"}},
		// The plugin gained a NOTICE file: PROVENANCE.md would be wrong without it.
		{"upstream_ships_a_notice", map[string]string{"SKILL.md": "new", "scripts/VERSION": "v0.2.0\n", "NOTICE": "notice"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache, parent := t.TempDir(), t.TempDir()
			skill := filepath.Join(parent, "use-modern-go")
			installPlugin(t, cache, "1.1.1", tt.upstream)
			committed := map[string]string{"SKILL.md": "committed", "scripts/VERSION": "v0.1.1\n", "LICENSE": "license", "references/guidelines.md": "generated", "PROVENANCE.md": "committed provenance"}
			writeFiles(t, skill, committed)

			if err := copyNewest(cache, skill); err == nil {
				t.Fatal("copyNewest succeeded, want an error")
			}
			for name, want := range committed {
				if got := read(t, filepath.Join(skill, filepath.FromSlash(name))); got != want {
					t.Errorf("%s = %q after the failure, want the committed %q", name, got, want)
				}
			}
			if got := names(t, parent); !slices.Equal(got, []string{"use-modern-go"}) {
				t.Errorf("%s holds %q after the failure, want only the skill: the temporary tree must not be left behind", parent, got)
			}
		})
	}
}

func TestCopyNewestTakesUpstreamsLicense(t *testing.T) {
	cache, skill := t.TempDir(), filepath.Join(t.TempDir(), "use-modern-go")
	installPlugin(t, cache, "1.1.1", map[string]string{"SKILL.md": "s", "scripts/VERSION": "v0.1.1\n", "LICENSE": "upstream license"})
	writeFiles(t, skill, map[string]string{"LICENSE": "our license"})
	if err := copyNewest(cache, skill); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(skill, "LICENSE")); got != "upstream license" {
		t.Errorf("LICENSE = %q, want upstream's: a verbatim file is never overridden by ours", got)
	}
	if prov := read(t, filepath.Join(skill, "PROVENANCE.md")); !strings.Contains(prov, "  - `LICENSE` "+sum("upstream license")+"\n") {
		t.Errorf("PROVENANCE.md does not list the copied LICENSE with its digest:\n%s", prov)
	}
}
