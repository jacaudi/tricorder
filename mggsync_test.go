package tricorder

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeTree writes files, a map from slash path to content, under root.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatalf("create %s: %v", filepath.Dir(p), err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}
}

// installPlugin writes one version of the modern-go-guidelines plugin's use-modern-go
// skill under cache, laid out as Claude Code's plugin cache lays it out.
func installPlugin(t *testing.T, cache, version string, files map[string]string) {
	t.Helper()
	writeTree(t, filepath.Join(cache, version, "skills", "use-modern-go"), files)
}

// runMGGSync runs scripts/mgg-skill-sync.sh against a fake plugin cache and a skill
// directory, both under t.TempDir(), and returns its stderr.
func runMGGSync(t *testing.T, cache, out string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "sh", "scripts/mgg-skill-sync.sh")
	cmd.Env = append(os.Environ(), "MGG_CACHE="+cache, "MGG_SKILL_DIR="+out)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stderr.String(), err
}

func TestMGGSyncCopiesTheNewestPlugin(t *testing.T) {
	cache, out := t.TempDir(), filepath.Join(t.TempDir(), "use-modern-go")
	installPlugin(t, cache, "1.9.0", map[string]string{"SKILL.md": "old", "scripts/VERSION": "v0.1.0\n", "scripts/run-tool.sh": "echo old\n"})
	installPlugin(t, cache, "1.10.0", map[string]string{"SKILL.md": "new", "scripts/VERSION": "v0.2.0\n", "scripts/run-tool.sh": "echo hi\n"})

	if stderr, err := runMGGSync(t, cache, out); err != nil {
		t.Fatalf("sync: %v\n%s", err, stderr)
	}
	for name, want := range map[string]string{"SKILL.md": "new", "scripts/run-tool.sh": "echo hi\n"} {
		if got := readFile(t, filepath.Join(out, filepath.FromSlash(name))); got != want {
			t.Errorf("%s = %q, want %q (1.10.0 is newer than 1.9.0)", name, got, want)
		}
	}
	prov := readFile(t, filepath.Join(out, "PROVENANCE.md"))
	for _, want := range []string{"1.10.0", "v0.2.0", "Apache-2.0"} {
		if !strings.Contains(prov, want) {
			t.Errorf("PROVENANCE.md lacks %q:\n%s", want, prov)
		}
	}
}

func TestMGGSyncReplacesStaleFilesAndKeepsTheLicense(t *testing.T) {
	cache, out := t.TempDir(), t.TempDir()
	installPlugin(t, cache, "1.1.1", map[string]string{"SKILL.md": "new", "scripts/VERSION": "v0.1.1\n", "scripts/run-tool.sh": "echo hi\n"})
	writeTree(t, out, map[string]string{"SKILL.md": "stale", "scripts/gone.sh": "x", "LICENSE": "license text"})

	if stderr, err := runMGGSync(t, cache, out); err != nil {
		t.Fatalf("sync: %v\n%s", err, stderr)
	}
	if got := readFile(t, filepath.Join(out, "SKILL.md")); got != "new" {
		t.Errorf("SKILL.md = %q, want %q", got, "new")
	}
	if _, err := os.Stat(filepath.Join(out, "scripts", "gone.sh")); err == nil {
		t.Error("scripts/gone.sh survived the sync; upstream no longer ships it")
	}
	if got := readFile(t, filepath.Join(out, "LICENSE")); got != "license text" {
		t.Errorf("LICENSE = %q, want it kept", got)
	}
}

func TestMGGSyncFailsWithoutAPlugin(t *testing.T) {
	out := filepath.Join(t.TempDir(), "use-modern-go")
	stderr, err := runMGGSync(t, t.TempDir(), out)
	if err == nil {
		t.Fatal("sync succeeded with no plugin installed, want an error")
	}
	if !strings.Contains(stderr, "use-modern-go CLI not found") {
		t.Errorf("stderr = %q, want it to say the CLI was not found", stderr)
	}
	if _, err := os.Stat(out); err == nil {
		t.Errorf("%s was created although nothing was copied", out)
	}
}
