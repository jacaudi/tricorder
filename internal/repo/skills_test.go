package repo

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"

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

// skillSplits are the generated directories under internal/skills/*/references/ that
// hold a source cut into small files, so a host reads one section or one rule, not the
// whole file: each directory holds exactly split(source).
var skillSplits = []struct {
	src, dir string
	split    func(string) map[string]string
}{
	{standardsDoc, "internal/skills/go-standards/references/sections", standardsSections},
	{"RULES.md", "internal/skills/tricorder-lint/references/rules", ruleRows},
}

// TestSkillReferencesAreCurrent makes the standards and RULES.md the one place
// that text is written: each internal/skills/*/references file is a byte-for-byte copy,
// or a piece of one (skillSplits).
// After a source changes, run `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`
// and commit the copies.
func TestSkillReferencesAreCurrent(t *testing.T) {
	var stale []string
	for _, ref := range skillReferences {
		if !copyIsCurrent(t, ref.src, ref.dst) {
			stale = append(stale, ref.dst)
		}
	}
	for _, s := range skillSplits {
		if !splitIsCurrent(t, s.split(readFile(t, s.src)), repoPath(t, s.dir)) {
			stale = append(stale, s.dir)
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

// splitIsCurrent reports whether directory dir holds exactly the files of want, by
// name and contents. Under -update it rewrites a differing dir and reports it current.
func splitIsCurrent(t *testing.T, want map[string]string, dir string) bool {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("read %s: %v", dir, err)
	}
	current := len(entries) == len(want)
	for _, e := range entries {
		got, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		if text, ok := want[e.Name()]; !ok || string(got) != text {
			current = false
		}
	}
	if current || !*update {
		return current
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("remove %s: %v", dir, err)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("create %s: %v", dir, err)
	}
	for name, text := range want {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return true
}

// sectionHeading matches a numbered section or an appendix of go-standards.
var sectionHeading = regexp.MustCompile(`^## (?:(\d+)\.|Appendix ([A-Z]):)`)

// standardsSections cuts the standards into one file per ## heading outside code
// fences, each running to the next # or ## heading: <n>.md for section n,
// appendix-<x>.md for an appendix, and the heading's words joined by hyphens
// otherwise. The text before the first ## heading and under a # heading is not in any.
// A #anchor link to another file's heading is rewritten to that file (sectionLinks).
func standardsSections(doc string) map[string]string {
	files := map[string]string{}
	var name string
	var text strings.Builder
	fenced := false
	for line := range strings.Lines(doc) {
		heading, isSection := strings.CutPrefix(line, "## ")
		switch {
		case strings.HasPrefix(line, "```"):
			fenced = !fenced
		case fenced:
		case isSection, strings.HasPrefix(line, "# "):
			if name != "" {
				files[name] = text.String()
			}
			text.Reset()
			name = ""
			if isSection {
				name = sectionFile(line, heading)
			}
		}
		text.WriteString(line)
	}
	if name != "" {
		files[name] = text.String()
	}
	sectionLinks(files)
	return files
}

// anchorLink matches a markdown link to an #anchor of the same file.
var anchorLink = regexp.MustCompile(`\]\(#([^)\s]+)\)`)

// sectionLinks rewrites, in each of files, a link to an anchor that is not one of
// its headings but is a heading of exactly one other file: to <file> for that
// file's first heading (#appendix-a-… → appendix-a.md), else to <file>#<anchor>.
func sectionLinks(files map[string]string) {
	where := map[string]string{} // anchor → link target; "" when in several files
	for name, text := range files {
		for i, slug := range headingSlugs(text) {
			target := name
			if i > 0 {
				target += "#" + slug
			}
			if _, seen := where[slug]; seen {
				target = ""
			}
			where[slug] = target
		}
	}
	for name, text := range files {
		own := headingSlugs(text)
		files[name] = anchorLink.ReplaceAllStringFunc(text, func(link string) string {
			slug := anchorLink.FindStringSubmatch(link)[1]
			if target := where[slug]; target != "" && !slices.Contains(own, slug) {
				return "](" + target + ")"
			}
			return link
		})
	}
}

// sectionFile names the file of the ## heading line, whose text is heading.
func sectionFile(line, heading string) string {
	if m := sectionHeading.FindStringSubmatch(line); m != nil {
		if m[1] != "" {
			return m[1] + ".md"
		}
		return "appendix-" + strings.ToLower(m[2]) + ".md"
	}
	words := strings.FieldsFunc(strings.ToLower(heading), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	return strings.Join(words, "-") + ".md"
}

// heading matches a markdown heading line and captures its text.
var heading = regexp.MustCompile(`^#{1,6} +(.*?)\s*$`)

// headingSlugs returns the GitHub anchors of text's headings outside code fences,
// in order: the heading lowercased, without punctuation, spaces made hyphens.
// shortcut: a repeated heading's -1 suffix is not modelled; add it if a link needs it.
func headingSlugs(text string) []string {
	var slugs []string
	fenced := false
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
		}
		if m := heading.FindStringSubmatch(line); m != nil && !fenced {
			slug := strings.Map(func(r rune) rune {
				switch {
				case r == ' ':
					return '-'
				case r == '-', r == '_', unicode.IsLetter(r), unicode.IsDigit(r):
					return r
				}
				return -1
			}, strings.ToLower(m[1]))
			slugs = append(slugs, slug)
		}
	}
	return slugs
}

// ruleAnchor matches a RULES.md row of a tricorder analyzer or tricorder-module rule.
var ruleAnchor = regexp.MustCompile(`^\| <a id="(t[rm]-[^"]+)"></a>`)

// ruleRows cuts RULES.md into one file per tr-<rule> and tm-<rule> row, named for its
// anchor: the header and delimiter rows of its table, then the row.
func ruleRows(doc string) map[string]string {
	files := map[string]string{}
	var prev, header string
	for line := range strings.Lines(doc) {
		if strings.HasPrefix(line, "|---") {
			header = prev + line
		}
		if m := ruleAnchor.FindStringSubmatch(line); m != nil {
			files[m[1]+".md"] = header + line
		}
		prev = line
	}
	return files
}

func TestStandardsSections(t *testing.T) {
	doc := "# Title\n\nIntro.\n\n---\n\n## My Toolchain Preferences\n\nPick [A](#appendix-a-iota-enum-reference), [C](#81-conventions).\n\n" +
		"## 8. Testing\n\n### 8.1 Conventions\n\n```markdown\n# not a title\n## not a section\n```\n\n" +
		"# Appendices\n\nThese.\n\n## Appendix A: Iota Enum Reference\n\nEnum.\n"
	got := standardsSections(doc)
	want := map[string]string{
		"my-toolchain-preferences.md": "## My Toolchain Preferences\n\nPick [A](appendix-a.md), [C](8.md#81-conventions).\n\n",
		"8.md":                        "## 8. Testing\n\n### 8.1 Conventions\n\n```markdown\n# not a title\n## not a section\n```\n\n",
		"appendix-a.md":               "## Appendix A: Iota Enum Reference\n\nEnum.\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("standardsSections() = %q, want %q", got, want)
	}
}

// sectionLink matches a markdown link target: an optional file, then an optional
// #anchor.
var sectionLink = regexp.MustCompile(`\]\(([^)\s#]*)(?:#([^)\s]*))?\)`)

// TestStandardsSectionLinksResolve checks that every link in a generated section
// file to an anchor, or to another section file, names a heading of the file it
// lands in.
func TestStandardsSectionLinksResolve(t *testing.T) {
	files := standardsSections(readFile(t, standardsDoc))
	for name, text := range files {
		for _, m := range sectionLink.FindAllStringSubmatch(text, -1) {
			target, anchor := cmp.Or(m[1], name), m[2]
			if _, ok := files[target]; !ok || m[1] == "" && anchor == "" {
				continue // not a section link
			}
			if anchor != "" && !slices.Contains(headingSlugs(files[target]), anchor) {
				t.Errorf("%s: link %s names no heading of %s", name, m[0], target)
			}
		}
	}
}

func TestRuleRows(t *testing.T) {
	doc := "Prose names [ctxname](#tr-ctxname).\n\n" +
		"| ID | Rule |\n|---|---|\n| <a id=\"tr-ctxname\"></a>TR-ctxname | ctx |\n| GS-1 | other |\n\n" +
		"| ID | Rule | Phase |\n|---|---|---|\n| <a id=\"tm-singleimpl\"></a>TM-singleimpl | one | P6 |\n"
	got := ruleRows(doc)
	want := map[string]string{
		"tr-ctxname.md":    "| ID | Rule |\n|---|---|\n| <a id=\"tr-ctxname\"></a>TR-ctxname | ctx |\n",
		"tm-singleimpl.md": "| ID | Rule | Phase |\n|---|---|---|\n| <a id=\"tm-singleimpl\"></a>TM-singleimpl | one | P6 |\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("ruleRows() = %q, want %q", got, want)
	}
}

// TestSplitIsCurrentFlagsStaleFiles proves splitIsCurrent reports a missing, a
// changed and a left-over file of a generated directory.
func TestSplitIsCurrentFlagsStaleFiles(t *testing.T) {
	if *update {
		t.Skip("under -update splitIsCurrent rewrites the directory")
	}
	want := map[string]string{"a.md": "A\n", "b.md": "B\n"}
	tests := []struct {
		name  string
		files map[string]string
	}{
		{"missing", map[string]string{"a.md": "A\n"}},
		{"changed", map[string]string{"a.md": "A\n", "b.md": "old\n"}},
		{"left-over", map[string]string{"a.md": "A\n", "b.md": "B\n", "c.md": "C\n"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, text := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if splitIsCurrent(t, want, dir) {
				t.Error("splitIsCurrent() = true, want false")
			}
		})
	}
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
