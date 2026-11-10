package repo

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/skills"
	"github.com/jacaudi/tricorder/internal/skillserver"
)

// skillsDir holds one directory per Agent Skill (https://agentskills.io/specification).
const skillsDir = "internal/skills"

// skillReferences are the generated copies under internal/skills/*/references/ and the
// file each one copies. Their sources stay canonical; TestSkillReferencesAreCurrent
// keeps the copies equal to them.
var skillReferences = []struct{ src, dst string }{
	{"RULES.md", "internal/skills/tricorder-lint/references/RULES.md"},
	{"docs/standards/go-standards.md", "internal/skills/go-standards/references/go-standards.md"},
	{"docs/standards/modern-go-guidelines.md", "internal/skills/go-standards/references/modern-go-guidelines.md"},
	{"docs/standards/12-factor-go-mapping.md", "internal/skills/go-standards/references/12-factor-go-mapping.md"},
}

// TestSkillReferencesAreCurrent makes the standards and RULES.md the one place
// that text is written: each internal/skills/*/references file is a byte-for-byte copy.
// After a source changes, run `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`
// and commit the copies.
func TestSkillReferencesAreCurrent(t *testing.T) {
	var stale []string
	for _, ref := range skillReferences {
		if !copyIsCurrent(t, ref.src, ref.dst) {
			stale = append(stale, ref.dst)
		}
	}
	if len(stale) > 0 {
		t.Fatalf("%s: stale or missing; run `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`, review the diff and commit it", strings.Join(stale, ", "))
	}
}

// copyIsCurrent reports whether dst holds exactly src. Under -update it rewrites a
// differing dst and reports it current.
func copyIsCurrent(t *testing.T, src, dst string) bool {
	t.Helper()
	want := readFile(t, src)
	dstPath := repoPath(t, dst)
	got, err := os.ReadFile(dstPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("read %s: %v", dst, err)
	}
	if string(got) == want {
		return true
	}
	if !*update {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o750); err != nil {
		t.Fatalf("create %s: %v", filepath.Dir(dst), err)
	}
	if err := os.WriteFile(dstPath, []byte(want), 0o600); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
	return true
}

// TestSkillsAreValid holds every skill under internal/skills to the Agent Skills
// specification by building the catalog tricorder-mcp builds at startup, from the
// skills.FS it serves: a skill the server would refuse fails here first. The rules live
// in internal/skillserver and are tested there.
func TestSkillsAreValid(t *testing.T) {
	if _, err := skillserver.New(skills.FS, "test", nil); err != nil {
		t.Fatal(err)
	}
}

// TestSkillsFSHoldsEveryFile proves skills.FS, the copy tricorder-mcp serves,
// holds every file under internal/skills/ and nothing else. Like //go:embed, it leaves out
// files whose names begin with "." or "_".
func TestSkillsFSHoldsEveryFile(t *testing.T) {
	var want, got []string
	dir := repoPath(t, skillsDir)
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.Contains(rel, string(filepath.Separator)) || strings.HasPrefix(d.Name(), ".") || strings.HasPrefix(d.Name(), "_") {
			return nil // skills.go and the like sit beside the skill directories
		}
		want = append(want, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", skillsDir, err)
	}
	err = fs.WalkDir(skills.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			got = append(got, p)
		}
		return err
	})
	if err != nil {
		t.Fatalf("walk skills.FS: %v", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("skills.FS holds %q, want the files under %s: %q; list every skill directory in skills.go's //go:embed", got, skillsDir, want)
	}
}

// provenanceLine finds an entry of the list of upstream files in
// use-modern-go/PROVENANCE.md, which internal/gen/mggsync writes: "  - `<path>` <sha256>".
var provenanceLine = regexp.MustCompile("(?m)^ {2}- `([^`]+)` ([0-9a-f]{64})$")

// TestVerbatimFilesMatchProvenance keeps use-modern-go's JetBrains files byte for byte
// without the plugin: it recomputes the sha256 of every file PROVENANCE.md lists as
// copied, and requires that every file in the skill directory beside LICENSE,
// PROVENANCE.md and references/ is listed.
func TestVerbatimFilesMatchProvenance(t *testing.T) {
	const skill = skillsDir + "/use-modern-go"
	listed := map[string]string{}
	for _, m := range provenanceLine.FindAllStringSubmatch(readFile(t, skill+"/PROVENANCE.md"), -1) {
		listed[m[1]] = m[2]
	}
	if len(listed) == 0 {
		t.Fatalf("%s/PROVENANCE.md lists no copied file with a sha256; run `task skills:sync`", skill)
	}
	for path, want := range listed {
		if got := fmt.Sprintf("%x", sha256.Sum256([]byte(readFile(t, skill+"/"+path)))); got != want {
			t.Errorf("%s/%s has sha256 %s, PROVENANCE.md records %s: the file is meant to be JetBrains' bytes; restore it, or run `task skills:sync` for a newer plugin", skill, path, got, want)
		}
	}
	root := repoPath(t, skill)
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		switch {
		case rel == "references":
			return filepath.SkipDir
		case d.IsDir(), rel == "LICENSE", rel == "PROVENANCE.md":
		default:
			if _, ok := listed[rel]; !ok {
				t.Errorf("%s/%s is not listed in PROVENANCE.md: a file that is not JetBrains' belongs in references/", skill, rel)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", skill, err)
	}
}
