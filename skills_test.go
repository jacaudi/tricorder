package tricorder

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"github.com/jacaudi/tricorder/skills"
)

// skillsDir holds one directory per Agent Skill (https://agentskills.io/specification).
const skillsDir = "skills"

// skillReferences are the generated copies under skills/*/references/ and the
// file each one copies. Their sources stay canonical; TestSkillReferencesAreCurrent
// keeps the copies equal to them.
var skillReferences = []struct{ src, dst string }{
	{"RULES.md", "skills/tricorder-lint/references/RULES.md"},
	{"docs/standards/go-standards.md", "skills/go-standards/references/go-standards.md"},
	{"docs/standards/modern-go-guidelines.md", "skills/go-standards/references/modern-go-guidelines.md"},
	{"docs/standards/12-factor-go-mapping.md", "skills/go-standards/references/12-factor-go-mapping.md"},
}

// TestSkillReferencesAreCurrent makes the standards and RULES.md the one place
// that text is written: each skills/*/references file is a byte-for-byte copy.
// After a source changes, run `go test -run TestSkillReferencesAreCurrent -update .`
// and commit the copies.
func TestSkillReferencesAreCurrent(t *testing.T) {
	var stale []string
	for _, ref := range skillReferences {
		if !copyIsCurrent(t, ref.src, ref.dst) {
			stale = append(stale, ref.dst)
		}
	}
	if len(stale) > 0 {
		t.Fatalf("%s: stale or missing; run `go test -run TestSkillReferencesAreCurrent -update .`, review the diff and commit it", strings.Join(stale, ", "))
	}
}

// copyIsCurrent reports whether dst holds exactly src. Under -update it rewrites a
// differing dst and reports it current.
func copyIsCurrent(t *testing.T, src, dst string) bool {
	t.Helper()
	want := readFile(t, src)
	got, err := os.ReadFile(dst)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("read %s: %v", dst, err)
	}
	if string(got) == want {
		return true
	}
	if !*update {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		t.Fatalf("create %s: %v", filepath.Dir(dst), err)
	}
	if err := os.WriteFile(dst, []byte(want), 0o600); err != nil {
		t.Fatalf("write %s: %v", dst, err)
	}
	return true
}

var (
	// skillName is the Agent Skills name rule, ASCII subset: lowercase letters, digits and
	// single hyphens, none leading or trailing. The spec allows any Unicode lowercase
	// alphanumeric; the skills here stay in ASCII.
	skillName = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	// frontmatterLine is one `key: value` line of the frontmatter.
	frontmatterLine = regexp.MustCompile(`^([a-z][a-z-]*):[ \t]*(.*)$`)
	// mdLink finds the target of an inline Markdown link or image: [text](target).
	mdLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)
)

const (
	maxSkillNameLen        = 64   // https://agentskills.io/specification, `name` field
	maxSkillDescriptionLen = 1024 // https://agentskills.io/specification, `description` field
)

// frontmatter returns the key/value pairs of the YAML block that opens a SKILL.md.
// It reads single-line `key: value` pairs only, which is all these skills use, and
// rejects anything a YAML parser would read differently: an unquoted value holding
// ": " or " #", or opening with a YAML indicator character. Quote such a value.
// Escapes inside quotes are not interpreted.
func frontmatter(text string) (map[string]string, error) {
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return nil, errors.New("SKILL.md must open with a --- line")
	}
	pairs := map[string]string{}
	for line := range strings.SplitSeq(rest, "\n") {
		if line == "---" {
			return pairs, nil
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		m := frontmatterLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("frontmatter line %q is not a single-line key: value pair", line)
		}
		value, err := scalar(m[2])
		if err != nil {
			return nil, fmt.Errorf("frontmatter %s: %w", m[1], err)
		}
		if _, dup := pairs[m[1]]; dup {
			return nil, fmt.Errorf("frontmatter key %s appears twice", m[1])
		}
		pairs[m[1]] = value
	}
	return nil, errors.New("frontmatter has no closing --- line")
}

// scalar unquotes a quoted value and passes a plain one through.
func scalar(v string) (string, error) {
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1], nil
	}
	switch {
	case v != "" && strings.ContainsRune("\"'[]{}*&!|>%@`#", rune(v[0])):
		return "", fmt.Errorf("a value opening with %c must be a complete quoted string", v[0])
	case strings.Contains(v, ": "), strings.Contains(v, " #"):
		return "", errors.New(`a value holding ": " or " #" must be quoted`)
	}
	return v, nil
}

// skillProblems checks one skill directory against the Agent Skills specification:
// SKILL.md frontmatter with a name equal to the directory and a description within
// its length limit, and every relative link in SKILL.md resolving to a file inside
// the skill directory. It returns one message per problem.
func skillProblems(dir string, skill fs.FS) []string {
	text, err := fs.ReadFile(skill, "SKILL.md")
	if err != nil {
		return []string{"has no SKILL.md"}
	}
	var problems []string
	fm, err := frontmatter(string(text))
	if err != nil {
		return []string{err.Error()}
	}
	name := fm["name"]
	switch {
	case len(name) > maxSkillNameLen || !skillName.MatchString(name):
		problems = append(problems, fmt.Sprintf("name %q must be 1-64 characters: lowercase letters, digits and single hyphens, none leading or trailing", name))
	case name != dir:
		problems = append(problems, fmt.Sprintf("name %q must equal its directory name %q", name, dir))
	}
	if n := utf8.RuneCountInString(fm["description"]); n == 0 || n > maxSkillDescriptionLen {
		problems = append(problems, "description must be 1-1024 characters")
	}
	for _, m := range mdLink.FindAllStringSubmatch(string(text), -1) {
		target := m[1]
		if strings.Contains(target, "://") || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
			continue
		}
		target, _, _ = strings.Cut(target, "#")
		clean := path.Clean(target)
		if !fs.ValidPath(clean) {
			problems = append(problems, fmt.Sprintf("link %s leaves the skill directory", m[1]))
		} else if _, err := fs.Stat(skill, clean); err != nil {
			problems = append(problems, fmt.Sprintf("link %s does not resolve to a file in the skill directory", m[1]))
		}
	}
	return problems
}

func TestSkillProblems(t *testing.T) {
	const head = "---\nname: demo\ndescription: Does a thing. Use when asked.\n---\n"
	tests := []struct {
		name  string
		files map[string]string
		want  string // a substring of the one expected problem; empty means none
	}{
		{"valid", map[string]string{"SKILL.md": head + "See [ref](references/a.md#top) and [web](https://x.test/y).\n", "references/a.md": "a"}, ""},
		{"quoted_description_with_a_colon", map[string]string{"SKILL.md": "---\nname: demo\ndescription: \"Does a thing: well.\"\n---\n"}, ""},
		{"no_SKILL.md", map[string]string{"README.md": "x"}, "has no SKILL.md"},
		{"no_frontmatter", map[string]string{"SKILL.md": "# demo\n"}, "must open with a --- line"},
		{"unclosed_frontmatter", map[string]string{"SKILL.md": "---\nname: demo\n"}, "no closing --- line"},
		{"unsupported_frontmatter", map[string]string{"SKILL.md": "---\nname: demo\nmetadata:\n  a: b\n---\n"}, "not a single-line key: value pair"},
		{"unquoted_colon", map[string]string{"SKILL.md": "---\nname: demo\ndescription: Does a thing: well.\n---\n"}, "must be quoted"},
		{"uppercase_name", map[string]string{"SKILL.md": "---\nname: Demo\ndescription: d\n---\n"}, "lowercase letters"},
		{"leading_hyphen", map[string]string{"SKILL.md": "---\nname: -demo\ndescription: d\n---\n"}, "lowercase letters"},
		{"trailing_hyphen", map[string]string{"SKILL.md": "---\nname: demo-\ndescription: d\n---\n"}, "lowercase letters"},
		{"consecutive_hyphens", map[string]string{"SKILL.md": "---\nname: de--mo\ndescription: d\n---\n"}, "lowercase letters"},
		{"name_too_long", map[string]string{"SKILL.md": "---\nname: " + strings.Repeat("a", 65) + "\ndescription: d\n---\n"}, "1-64 characters"},
		{"name_is_not_the_directory", map[string]string{"SKILL.md": "---\nname: other\ndescription: d\n---\n"}, "must equal its directory name"},
		{"missing_name", map[string]string{"SKILL.md": "---\ndescription: d\n---\n"}, "lowercase letters"},
		{"empty_description", map[string]string{"SKILL.md": "---\nname: demo\ndescription:\n---\n"}, "description must be 1-1024"},
		{"missing_description", map[string]string{"SKILL.md": "---\nname: demo\n---\n"}, "description must be 1-1024"},
		{"description_too_long", map[string]string{"SKILL.md": "---\nname: demo\ndescription: " + strings.Repeat("d", 1025) + "\n---\n"}, "description must be 1-1024"},
		{"description_at_the_limit", map[string]string{"SKILL.md": "---\nname: demo\ndescription: " + strings.Repeat("d", 1024) + "\n---\n"}, ""},
		{"broken_link", map[string]string{"SKILL.md": head + "See [ref](references/gone.md).\n"}, "does not resolve"},
		{"link_above_the_skill", map[string]string{"SKILL.md": head + "See [ref](../other/SKILL.md).\n"}, "leaves the skill directory"},
		{"absolute_link", map[string]string{"SKILL.md": head + "See [ref](/etc/hosts).\n"}, "leaves the skill directory"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{}
			for name, body := range tt.files {
				fsys[name] = &fstest.MapFile{Data: []byte(body)}
			}
			got := skillProblems("demo", fsys)
			switch {
			case tt.want == "" && len(got) > 0:
				t.Errorf("skillProblems = %q, want none", got)
			case tt.want != "" && (len(got) != 1 || !strings.Contains(got[0], tt.want)):
				t.Errorf("skillProblems = %q, want one problem containing %q", got, tt.want)
			}
		})
	}
}

// TestSkillsAreValid holds every skill under skills/ to the Agent Skills specification.
func TestSkillsAreValid(t *testing.T) {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		t.Fatalf("read %s: %v", skillsDir, err)
	}
	checked := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		checked++
		for _, problem := range skillProblems(e.Name(), os.DirFS(filepath.Join(skillsDir, e.Name()))) {
			t.Errorf("%s/%s: %s", skillsDir, e.Name(), problem)
		}
	}
	if checked == 0 {
		t.Fatalf("no skill directories under %s", skillsDir)
	}
}

// TestSkillsFSHoldsEveryFile proves skills.FS, the copy tricorder-mcp serves,
// holds every file under skills/ and nothing else. Like //go:embed, it leaves out
// files whose names begin with "." or "_".
func TestSkillsFSHoldsEveryFile(t *testing.T) {
	var want, got []string
	err := filepath.WalkDir(skillsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(skillsDir, p)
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
