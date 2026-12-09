package repo

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"unicode"

	"github.com/jacaudi/tricorder/internal/skills"
	"github.com/jacaudi/tricorder/internal/skillserver"
)

// skillsDir holds one directory per Agent Skill (https://agentskills.io/specification).
const skillsDir = "internal/skills"

// skillReferences are the generated copies under internal/skills/*/references/ and the
// file each one copies. Their sources stay canonical; TestSkillReferencesAreCurrent
// keeps the copies equal to them without their trailing back link (withoutBackLink).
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
	split    func(string) (map[string]string, error)
}{
	{standardsDoc, "internal/skills/go-standards/references/sections", standardsSections},
	{"RULES.md", "internal/skills/tricorder-lint/references/rules", ruleRows},
}

// generatedCopy reports whether name, a slash-separated path from the repository
// root, is one of skillReferences' copies or in one of skillSplits' directories.
func generatedCopy(name string) bool {
	for _, r := range skillReferences {
		if r.dst == name {
			return true
		}
	}
	for _, s := range skillSplits {
		if strings.HasPrefix(name, s.dir+"/") {
			return true
		}
	}
	return false
}

// TestSkillReferencesAreCurrent makes the standards and RULES.md the one place
// that text is written: each internal/skills/*/references file is a copy of its source
// without the source's trailing back link (withoutBackLink), or a piece of one (skillSplits).
// After a source changes, run `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`
// and commit the copies.
func TestSkillReferencesAreCurrent(t *testing.T) {
	var stale []string
	for _, ref := range skillReferences {
		if !copyIsCurrent(t, withoutBackLink(readFile(t, ref.src)), ref.dst) {
			stale = append(stale, ref.dst)
		}
	}
	for _, s := range skillSplits {
		files, err := s.split(withoutBackLink(readFile(t, s.src)))
		if err != nil {
			t.Fatalf("split %s: %v", s.src, err)
		}
		if !splitIsCurrent(t, files, repoPath(t, s.dir)) {
			stale = append(stale, s.dir)
		}
	}
	if len(stale) > 0 {
		t.Fatalf("%s: stale or missing; run `go test -run TestSkillReferencesAreCurrent ./internal/repo -update`, review the diff and commit it", strings.Join(stale, ", "))
	}
}

// backLink matches a page's last line linking back to the root README, after a blank line.
var backLink = regexp.MustCompile(`\n\n\[← Back to README\]\([^)\s]+\)\n$`)

// withoutBackLink drops text's trailing back link, which the README standard (§4) puts
// on every page: in an installed skill its relative path points outside the skill root.
func withoutBackLink(text string) string {
	return backLink.ReplaceAllString(text, "\n")
}

// copyIsCurrent reports whether dst holds exactly want. Under -update it rewrites a
// differing dst and reports it current.
func copyIsCurrent(t *testing.T, want, dst string) bool {
	t.Helper()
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

// subsectionHeading matches a numbered ### heading of go-standards: ### 10.3 → 10.3, 10.
var subsectionHeading = regexp.MustCompile(`^### ((\d+)\.\d+) `)

// splitSections are the sections whose ### <n>.<m> subsections each get a file, as the
// Agent Skills spec, references/, says: "Keep individual reference files focused. Agents
// load these on demand, so smaller files mean less use of context".
var splitSections = []string{"10"}

// standardsSections cuts the standards into one file per ## heading outside code
// fences, each running to the next # or ## heading: <n>.md for section n,
// appendix-<x>.md for an appendix, and the heading's words joined by hyphens
// otherwise. A section of splitSections also ends at its first ### <n>.<m> heading,
// and each subsection is <n>.<m>.md, running to the next #, ## or ### <n>.<m> heading.
// The text before the first ## heading and under a # heading is not in any. Two
// headings that make the same file are an error.
// It records the file each heading (markdownHeadings) lands in, "" for none, so
// sectionLinks can rewrite a #anchor link, which uses the document-wide slug, to its
// file's slug.
func standardsSections(doc string) (map[string]string, error) {
	files := map[string]string{}
	var name string
	var lineFiles []string // the file of each line, "" for none
	var text strings.Builder
	for line, fenced := range markdownLines(doc) {
		title, isSection := strings.CutPrefix(line, "## ")
		sub := subsectionHeading.FindStringSubmatch(line)
		isSplit := len(sub) > 2 && slices.Contains(splitSections, sub[2])
		switch {
		case fenced:
		case isSection, isSplit, strings.HasPrefix(line, "# "):
			if name != "" {
				files[name] = text.String()
			}
			text.Reset()
			name = ""
			switch {
			case isSection:
				name = sectionFile(line, title)
			case isSplit:
				name = sub[1] + ".md"
			}
			if _, ok := files[name]; ok {
				return nil, fmt.Errorf("%s: section file %s already made by an earlier heading", strings.TrimSuffix(line, "\n"), name)
			}
		}
		lineFiles = append(lineFiles, name)
		text.WriteString(line)
	}
	if name != "" {
		files[name] = text.String()
	}
	var owners []string // the file of each heading, in order
	for line := range markdownHeadings(doc) {
		owners = append(owners, lineFiles[line-1])
	}
	if err := sectionLinks(files, headingSlugs(doc), owners); err != nil {
		return nil, err
	}
	return files, nil
}

// anchorLink matches a markdown link to an #anchor of the same file.
var anchorLink = regexp.MustCompile(`\]\(#([^)\s]+)\)`)

// sectionLinks rewrites, in each of files, a link to a heading's document-wide
// slug (slugs, GitHub's anchors over the whole source) whose heading lands in a
// file (owners, "" for none) to that heading's slug in its file: #<slug> in the
// same file; <file> in another for its first heading (#appendix-a-… →
// appendix-a.md), else <file>#<slug>. A link to a heading in no file is an error:
// no served file holds it, and as written it could land on a same-named heading
// of the linking file. Any other link stays as written.
func sectionLinks(files map[string]string, slugs, owners []string) error {
	type place struct {
		file string
		i    int // the heading's position among the file's headings
	}
	where := map[string]place{} // document-wide slug → its heading's place
	n := map[string]int{}       // headings of each file so far
	for i, file := range owners {
		where[slugs[i]] = place{file, n[file]}
		n[file]++
	}
	local := map[string][]string{} // file → its own heading slugs
	for name, text := range files {
		local[name] = headingSlugs(text)
	}
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(files)) {
		files[name] = anchorLink.ReplaceAllStringFunc(files[name], func(link string) string {
			p, ok := where[anchorLink.FindStringSubmatch(link)[1]]
			switch {
			case !ok:
				return link
			case p.file == "":
				errs = append(errs, fmt.Errorf("%s: link %s names a heading no section file holds", name, link))
				return link
			case p.file == name:
				return "](#" + local[name][p.i] + ")"
			case p.i == 0:
				return "](" + p.file + ")"
			}
			return "](" + p.file + "#" + local[p.file][p.i] + ")"
		})
	}
	return errors.Join(errs...)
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

// headingSlugs returns the GitHub anchors of text's headings (markdownHeadings),
// in order: the heading lowercased, without punctuation, spaces made hyphens, and a
// slug already taken suffixed -1, -2, … as github-slugger does (index.js:36-44 at
// 3461c4350868329c8530904d170358bca1d31448): ## A, ## A, ## A-1 → a, a-1, a-1-1.
func headingSlugs(text string) []string {
	var slugs []string
	occurrences := map[string]int{}
	for _, title := range markdownHeadings(text) {
		slug := strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-', r == '_', unicode.IsLetter(r), unicode.IsDigit(r):
				return r
			}
			return -1
		}, strings.ToLower(title))
		original := slug
		for _, taken := occurrences[slug]; taken; _, taken = occurrences[slug] {
			occurrences[original]++
			slug = fmt.Sprintf("%s-%d", original, occurrences[original])
		}
		occurrences[slug] = 0
		slugs = append(slugs, slug)
	}
	return slugs
}

// ruleAnchor matches a RULES.md row of a tricorder analyzer or tricorder module rule.
var ruleAnchor = regexp.MustCompile(`^\| <a id="(t[rm]-[^"]+)"></a>`)

// ruleRows cuts RULES.md into one file per tr-<rule> and tm-<rule> row, named for its
// anchor: the header and delimiter rows of its table, then the row. Its error is
// always nil; it has one for skillSplits' split.
func ruleRows(doc string) (map[string]string, error) {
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
	return files, nil
}

func TestStandardsSections(t *testing.T) {
	doc := "# Title\n\nIntro.\n\n---\n\n## My Toolchain Preferences\n\nPick [A](#appendix-a-iota-enum-reference), [C](#81-conventions).\n\n" +
		"## 8. Testing\n\n### 8.1 Conventions\n\n````markdown\n# not a title\n```\n## not a section\n```\n````\n\n" +
		"## 10. Dependencies\n\nSee [B](#102-banned).\n\n### 10.1 Allowed\n\nKey.\n\n### 10.2 Banned\n\nKey in [§10.1](#101-allowed); [§10](#10-dependencies).\n\n" +
		"# Appendices\n\nThese.\n\n## Appendix A: Iota Enum Reference\n\nEnum.\n"
	got, err := standardsSections(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"my-toolchain-preferences.md": "## My Toolchain Preferences\n\nPick [A](appendix-a.md), [C](8.md#81-conventions).\n\n",
		"8.md":                        "## 8. Testing\n\n### 8.1 Conventions\n\n````markdown\n# not a title\n```\n## not a section\n```\n````\n\n",
		"10.md":                       "## 10. Dependencies\n\nSee [B](10.2.md).\n\n",
		"10.1.md":                     "### 10.1 Allowed\n\nKey.\n\n",
		"10.2.md":                     "### 10.2 Banned\n\nKey in [§10.1](10.1.md); [§10](10.md).\n\n",
		"appendix-a.md":               "## Appendix A: Iota Enum Reference\n\nEnum.\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("standardsSections() = %q, want %q", got, want)
	}
}

// TestStandardsSectionsRepeatedHeadings checks that a link to a repeated heading is
// resolved with GitHub's document-wide slug, then written with the slug of the file
// the heading lands in, and that a link to no heading stays as written.
func TestStandardsSectionsRepeatedHeadings(t *testing.T) {
	doc := "# Title\n\n### Example\n\nPreamble.\n\n" +
		"## 8. Testing\n\n### Example\n\nSee [nine](#example-2), [own](#example-1), [gone](#gone).\n\n" +
		"## 9. Build\n\n### Example\n\nSee [eight](#example-1), [own](#example-2), [top](#9-build).\n"
	got, err := standardsSections(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"8.md": "## 8. Testing\n\n### Example\n\nSee [nine](9.md#example), [own](#example), [gone](#gone).\n\n",
		"9.md": "## 9. Build\n\n### Example\n\nSee [eight](8.md#example), [own](#example), [top](#9-build).\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("standardsSections() = %q, want %q", got, want)
	}
}

// TestStandardsSectionsSetextHeading checks that a setext heading is paired with its
// slug, so a link to it from another section names its file.
func TestStandardsSectionsSetextHeading(t *testing.T) {
	doc := "# Title\n\n## 8. Testing\n\nSetext\n------\n\nSee [s](#setext).\n\n## 9. Build\n\nSee [s](#setext).\n"
	got, err := standardsSections(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"8.md": "## 8. Testing\n\nSetext\n------\n\nSee [s](#setext).\n\n",
		"9.md": "## 9. Build\n\nSee [s](8.md#setext).\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("standardsSections() = %q, want %q", got, want)
	}
}

// TestStandardsSectionsLastLineHeading checks that a heading on a section's last line,
// right before the next ## heading, is owned by its own section, not the next.
func TestStandardsSectionsLastLineHeading(t *testing.T) {
	doc := "# Title\n\n## 8. Testing\n\nSee [b](#9-build).\n### X\n## 9. Build\n\nSee [x](#x).\n"
	got, err := standardsSections(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"8.md": "## 8. Testing\n\nSee [b](9.md).\n### X\n",
		"9.md": "## 9. Build\n\nSee [x](8.md#x).\n",
	}
	if !maps.Equal(got, want) {
		t.Errorf("standardsSections() = %q, want %q", got, want)
	}
}

// TestStandardsSectionsErrors checks that the split fails, naming the cause, on two
// headings that make the same file, and on a link to a heading no file holds, which
// would otherwise land on a same-named heading of the linking file.
func TestStandardsSectionsErrors(t *testing.T) {
	tests := []struct {
		name, doc, wantErr string
	}{
		{"duplicate-file", "## 8. A\n\nx\n\n## 8. B\n\ny\n", "## 8. B: section file 8.md"},
		{"duplicate-file-with-link", "## 8. A\n\n### X\n\n## 8. B\n\nSee [x](#x).\n", "## 8. B: section file 8.md"},
		{"duplicate-subsection", "## 10. D\n\n### 10.1 A\n\n### 10.1 B\n", "### 10.1 B: section file 10.1.md"},
		{"no-file-heading", "# Title\n\n### Example\n\n## 8. Testing\n\n### Example\n\nSee [pre](#example).\n", "8.md: link ](#example)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := standardsSections(tt.doc)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) { //nolint:tricorder // errstrcmp: the message must name the heading, file or link to fix
				t.Errorf("standardsSections() = %q, %v; want an error containing %q", got, err, tt.wantErr)
			}
		})
	}
}

func TestHeadingSlugs(t *testing.T) {
	tests := []struct {
		name, text string
		want       []string
	}{
		{"plain", "# Go Standards\n\n## 8.1 Conventions: `go test`\n", []string{"go-standards", "81-conventions-go-test"}},
		{"repeated", "## A\n\n## A\n", []string{"a", "a-1"}},
		{"literal-collision", "## A\n## A\n## A-1\n## A\n", []string{"a", "a-1", "a-1-1", "a-2"}},
		{"fenced", "## A\n```markdown\n## A\n```\n## A\n", []string{"a", "a-1"}},
		{"indented-fence", "  ```\n## A\n  ```\n## B\n", []string{"b"}},
		{"longer-fence", "````markdown\n```\n## A\n```\n````\n## B\n", []string{"b"}},
		{"backtick-info", "```foo```\n## A\n", []string{"a"}},
		{"setext", "Title\n=====\n\nSub Title\n---\n", []string{"title", "sub-title"}},
		{"setext-multiline", "Foo\n  bar\n===\n", []string{"foobar"}},
		{"indented-atx", "   ## A\n    ## B\n", []string{"a"}},
		{"closing-sequence", "## A ##\n## B ## c\n", []string{"a", "b--c"}},
		{"thematic-breaks", "a\n\n---\n---\n", nil},
		{"list-then-rule", "- a\nb\n---\n", nil},
		{"quote-then-rule", "> q\n---\n", nil},
		{"heading-then-rule", "## A\n---\n", []string{"a"}},
		{"fenced-setext", "```\nA\n===\n```\n", nil},
		{"single-dash-underline", "Foo\n-\n", []string{"foo"}},
		{"list-then-dash", "- a\n-\n", nil},
		{"table-then-rule", "| a |\n|---|\n| 1 |\n---\n", nil},
		{"tab-closing-sequence", "## A \t##\n", []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := headingSlugs(tt.text); !slices.Equal(got, tt.want) {
				t.Errorf("headingSlugs(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestWithoutBackLink(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"root-readme", "# T\n\nBody.\n\n[← Back to README](../../README.md)\n", "# T\n\nBody.\n"},
		{"any-relative-path", "# T\n\nBody.\n\n[← Back to README](../README.md)\n", "# T\n\nBody.\n"},
		{"none", "# T\n\nBody.\n", "# T\n\nBody.\n"},
		{"not-last-line", "[← Back to README](../README.md)\n\nMore.\n", "[← Back to README](../README.md)\n\nMore.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := withoutBackLink(tt.text); got != tt.want {
				t.Errorf("withoutBackLink(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

// sectionLink matches the tail of an inline link, ](destination title?), as in
// CommonMark 0.31.2, 6.3 Links. Group 1 is a <…> destination without its brackets
// (no line ending, < or > inside); group 2 is a bare destination (it does not start
// with <, holds no space or control character and no )); either may be empty. The
// destination is m[1]+m[2], with the file part and the #anchor split at the first #.
// The optional title is "…", '…' or (…), after white space. Simplifications: a bare
// destination ends at its first ), so balanced parentheses are not supported (a loud
// false failure); titles with escaped quotes and <…> destinations with an escaped >
// are not matched; and the white space around the title is any run, not one line
// ending at most (inline blocks hold no blank line).
var sectionLink = regexp.MustCompile(`\]\((?:<([^<>\r\n]*)>|([^<\x00-\x20\x7f)][^\x00-\x20\x7f)]*)?)(?:\s+(?:"[^"]*"|'[^']*'|\([^()]*\)))?\s*\)`)

// htmlLink matches an href or src attribute of an HTML start tag, as in CommonMark
// 0.31.2, 6.6 Raw HTML: < and an ASCII letter, then up to the attribute, which may
// be on a later line. Group 1 is a double-quoted value, group 2 a single-quoted one;
// an unquoted value is not recognised, and a > inside an earlier attribute value ends
// the tag.
var htmlLink = regexp.MustCompile(`(?i)<[a-z][^>]*?\s(?:href|src)\s*=\s*(?:"([^"]*)"|'([^']*)')`)

// linkDefinition matches a link reference definition, CommonMark 0.31.2, 4.7 Link
// reference definitions: up to three spaces, [label]:, white space with at most one
// line ending, then the destination, <…> (group 1) or bare (group 2). A label that
// starts with ^ is a GFM footnote definition (GFM 0.29-gfm, Footnotes), not a link.
// The title is not matched. Simplifications: a definition is recognised on any line of
// a block, not only where the spec lets one start, and one inside a block quote or
// indented four or more spaces is not matched.
var linkDefinition = regexp.MustCompile(`(?m)^ {0,3}\[[^\]^\n][^\]\n]*\]:[ \t]*\n?[ \t]*(?:<([^<>\n]*)>|([^<\s]\S*))`)

// linkForms are the shapes of a link in markdown text; the destination of each is
// its one matched group.
var linkForms = []*regexp.Regexp{sectionLink, htmlLink, linkDefinition}

// urlScheme matches a link target that starts with a URL scheme the repository's
// markdown uses; any other colon, as in file.md:12, is part of a path.
var urlScheme = regexp.MustCompile(`^(?:https?|mailto):`)

// relativeLink is a link to a file of the repository or an anchor of its own file,
// an inline link, an HTML href or src, or a reference definition: its 1-based line,
// the link as written, its target without the #anchor (empty for an anchor-only
// link), and the anchor without its # (empty when none).
type relativeLink struct {
	line                 int
	link, target, anchor string
}

// relativeLinks returns the links of markdown text outside code fences and code
// spans, in document order, that name a file or an anchor of text itself (#y): not a
// URL, not a bare #.
func relativeLinks(text string) []relativeLink {
	var links []relativeLink
	for first, block := range inlineBlocks(text) {
		block = stripCodeSpans(block)
		var found [][]int
		for _, form := range linkForms {
			found = append(found, form.FindAllStringSubmatchIndex(block, -1)...)
		}
		slices.SortFunc(found, func(a, b []int) int { return cmp.Compare(a[0], b[0]) })
		for _, m := range found {
			var dest string
			for g := 2; g < len(m); g += 2 {
				if m[g] >= 0 {
					dest = block[m[g]:m[g+1]]
					break
				}
			}
			if target, anchor, _ := strings.Cut(dest, "#"); (target != "" || anchor != "") && !urlScheme.MatchString(target) {
				links = append(links, relativeLink{first + strings.Count(block[:m[0]], "\n"), block[m[0]:m[1]], target, anchor})
			}
		}
	}
	return links
}

// TestStandardsSectionLinksResolve checks that every link in a generated section
// file to an anchor, or to another section file, names a heading of the file it
// lands in.
func TestStandardsSectionLinksResolve(t *testing.T) {
	files, err := standardsSections(withoutBackLink(readFile(t, standardsDoc)))
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range files {
		for _, m := range sectionLink.FindAllStringSubmatch(text, -1) {
			file, anchor, _ := strings.Cut(m[1]+m[2], "#")
			target := cmp.Or(file, name)
			if _, ok := files[target]; !ok || file == "" && anchor == "" {
				continue // not a section link
			}
			if anchor != "" && !slices.Contains(headingSlugs(files[target]), anchor) {
				t.Errorf("%s: link %s names no heading of %s", name, m[0], target)
			}
		}
	}
}

func TestRelativeLinks(t *testing.T) {
	tests := []struct {
		name, doc string
		want      []relativeLink
	}{{"mixed", "See [a](a.md), [b](../b.md#x), [root](/RULES.md) and ![img](i.png).\n" +
		"Skip [web](https://x.io/a.md), [mail](mailto:o@x.io), [here](#top).\n" +
		"```markdown\n[fenced](gone.md)\n```\n" +
		"  ````markdown\n  ```\n  [nested](gone.md)\n  ```\n  ````\n" +
		"Code `errors.AsType[T](err)` is not a link; [c](c/) is.\n" +
		"Titled [t](t.md \"Title\").\n" +
		"A file:line [l](file.md:12) is no URL.\n" +
		"```foo``` opens no fence: its info string holds a backtick.\n" +
		"[after](after.md)\n",
		[]relativeLink{
			{1, "](a.md)", "a.md", ""}, {1, "](../b.md#x)", "../b.md", "x"}, {1, "](/RULES.md)", "/RULES.md", ""}, {1, "](i.png)", "i.png", ""},
			{2, "](#top)", "", "top"},
			{11, "](c/)", "c/", ""}, {12, `](t.md "Title")`, "t.md", ""}, {13, "](file.md:12)", "file.md:12", ""},
			{15, "](after.md)", "after.md", ""},
		}},
		{"tilde-fence", "~~~\n[x](gone.md)\n~~~\n[y](y.md)\n", []relativeLink{{4, "](y.md)", "y.md", ""}}},
		{"span-across-lines", "Call `m[k](arg) and\nmore` now; [a](a.md).\n", []relativeLink{{2, "](a.md)", "a.md", ""}}},
		{"mismatched-runs", "Quote `` ` `` then [gone](gone.md) and `x`.\n", []relativeLink{{1, "](gone.md)", "gone.md", ""}}},
		{"table-rows", "| a ` b |\n| [d](d.md) | e` |\n", []relativeLink{{2, "](d.md)", "d.md", ""}}}, // guard: passes before the change
		{"list-items", "- a ` b\n- [d](d.md) e`\n", []relativeLink{{2, "](d.md)", "d.md", ""}}},       // guard: passes before the change
		{"blank-line", "a ` b\n\n[d](d.md) e`\n", []relativeLink{{3, "](d.md)", "d.md", ""}}},         // guard: passes before the change
		{"heading", "## a ` b\n[d](d.md) e`\n", []relativeLink{{2, "](d.md)", "d.md", ""}}},           // guard: passes before the change
		{"thematic-break", "a ` b\n---\n[d](d.md) e`\n", []relativeLink{{3, "](d.md)", "d.md", ""}}},
		{"setext-underline", "a ` b\n===\n[d](d.md) e`\n", []relativeLink{{3, "](d.md)", "d.md", ""}}},
		{"star-break", "a ` b\n* * *\n[d](d.md) e`\n", []relativeLink{{3, "](d.md)", "d.md", ""}}},           // guard: passes before the change
		{"heading-after-paragraph", "a ` b\n## [d](d.md) e`\n", []relativeLink{{2, "](d.md)", "d.md", ""}}},  // guard: passes before the change
		{"table-after-paragraph", "a ` b\n| [d](d.md) | e` |\n", []relativeLink{{2, "](d.md)", "d.md", ""}}}, // guard: passes before the change
		{"angle-brackets", "[x](<docs/a b.md>) [y](<gone.md#s>)\n", []relativeLink{{1, "](<docs/a b.md>)", "docs/a b.md", ""}, {1, "](<gone.md#s>)", "gone.md", "s"}}},
		{"titles", "[a](a.md 'T') [b](b.md (T))\n", []relativeLink{{1, "](a.md 'T')", "a.md", ""}, {1, "](b.md (T))", "b.md", ""}}},
		{"html", "<a href=\"a.md\">a</a> <img src='i.png' alt=\"\"> <a href=\"https://x.io\">w</a> <a href=\"#top\">t</a>\n<a\n  href=\"b.md\">b</a>\n",
			[]relativeLink{{1, `<a href="a.md"`, "a.md", ""}, {1, "<img src='i.png'", "i.png", ""}, {1, `<a href="#top"`, "", "top"}, {2, "<a\n  href=\"b.md\"", "b.md", ""}}},
		{"anchor-only", "[a](#x) [b](#) [c](<#y>)\n", []relativeLink{{1, "](#x)", "", "x"}, {1, "](<#y>)", "", "y"}}},
		{"reference-definitions", "[x][r]\n\n[r]: gone.md\n[s]:\n  <a b.md> \"T\"\n[^1]: A footnote.\n",
			[]relativeLink{{3, "[r]: gone.md", "gone.md", ""}, {4, "[s]:\n  <a b.md>", "a b.md", ""}}},
		{"anchors", "[a](a.md#x) [b](b.md?plain=1#L3)\n<a href=\"c.md#d\">c</a>\n\n[r]: e.md#f\n",
			[]relativeLink{{1, "](a.md#x)", "a.md", "x"}, {1, "](b.md?plain=1#L3)", "b.md?plain=1", "L3"}, {2, `<a href="c.md#d"`, "c.md", "d"}, {4, "[r]: e.md#f", "e.md", "f"}}},
		{"html-in-code", "`<a href=\"x.md\">` and\n```html\n<a href=\"y.md\">\n```\n", nil}, // guard: spans and fences hide HTML
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := relativeLinks(tt.doc); !slices.Equal(got, tt.want) {
				t.Errorf("relativeLinks() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLinkPath(t *testing.T) {
	tests := []struct{ dir, target, want string }{
		{"docs/designs", "/RULES.md", "RULES.md"},
		{"docs/designs", "../roadmap.md", "docs/roadmap.md"},
		{"docs", "designs/", "docs/designs"},
		{"docs", "a%20b.md", "docs/a b.md"},
		{".", "RULES.md?plain=1", "RULES.md"},
		{"docs", "100%.md", "docs/100%.md"}, // guard: a target that does not unescape stays as written
	}
	for _, tt := range tests {
		if got := linkPath(tt.dir, tt.target); got != tt.want {
			t.Errorf("linkPath(%q, %q) = %q, want %q", tt.dir, tt.target, got, tt.want)
		}
	}
}

// TestMarkdownLinksResolve checks that every relative link of every git-tracked
// markdown file lands on a file or directory: from the repository root for a target
// starting with /, as GitHub resolves it, from the skill's root for a file of a
// skill, else from the linking file's directory. A link's #anchor into another
// markdown file must land in it (hasAnchor; a line only with ?plain=1). A link with
// an empty path, #y or ?plain=1#L3, names the linking file itself (RFC 3986, 5.2.2),
// and its anchor must land there.
func TestMarkdownLinksResolve(t *testing.T) {
	root := repoRoot(t)
	cmd := exec.CommandContext(t.Context(), "git", "ls-files", "-z", "--", "*.md")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	fsys := os.DirFS(root)
	for name := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if generatedCopy(name) || strings.HasPrefix(name, "docs/research/sources/") {
			continue // copies: their sources are checked; sources/ are verbatim external pages linking relative to their sites
		}
		dir := filepath.Dir(name)
		if rest, ok := strings.CutPrefix(name, skillsDir+"/"); ok {
			// Agent Skills spec, "File references": "use relative paths from the skill root".
			// MCP ext-skills, "Relative References": "A client resolves a relative reference against the skill's root".
			// GitHub resolves from the file's own directory, so such a link may render broken there.
			skill, _, _ := strings.Cut(rest, "/")
			dir = skillsDir + "/" + skill
		}
		text := readFile(t, name)
		for _, l := range relativeLinks(text) {
			if msg := checkLink(fsys, name, dir, text, l); msg != "" {
				t.Errorf("%s:%d: %s", name, l.line, msg)
			}
		}
	}
}

// checkLink returns why link l of file name, whose text is text and whose links
// resolve from dir, lands on nothing in fsys, the repository tree, or "" when it
// lands. A link with an empty path names name itself (RFC 3986, 5.2.2); an #anchor
// into a markdown file must land in it (hasAnchor, in the view plainView gives). A
// target that resolves above the repository root lands on nothing, as an fs.FS path
// cannot leave its root; os.Stat's answer there hung on what sits beside the checkout.
func checkLink(fsys fs.FS, name, dir, text string, l relativeLink) string {
	rel := name
	if path, _, _ := strings.Cut(l.target, "?"); path != "" {
		rel = linkPath(dir, l.target)
		info, err := fs.Stat(fsys, rel)
		if err != nil {
			return "link " + l.link + " lands on nothing"
		}
		if l.anchor == "" || !info.Mode().IsRegular() || !strings.HasSuffix(rel, ".md") {
			return ""
		}
		data, err := fs.ReadFile(fsys, rel)
		if err != nil {
			return fmt.Sprintf("read %s: %v", rel, err)
		}
		text = string(data)
	}
	if l.anchor != "" && !hasAnchor(text, l.anchor, plainView(l.target)) {
		return "link " + l.link + " names no heading, HTML id or line of " + rel
	}
	return ""
}

func TestCheckLink(t *testing.T) {
	const text = "## A\n"
	fsys := fstest.MapFS{
		"docs/a.md":     {Data: []byte(text)},
		"docs/b.md":     {Data: []byte("## B\n")},
		"docs/sub/c.md": {Data: []byte("## C\n")},
		"docs/c.go":     {Data: []byte("package docs\n")},
	}
	tests := []struct{ name, link, want string }{
		{"self", "[x](#a)", ""},
		{"self-gone", "[x](#gone)", "link ](#gone) names no heading, HTML id or line of docs/a.md"},
		{"self-plain-line", "[x](?plain=1#L3)", ""},
		{"self-rendered-line", "[x](#L3)", "link ](#L3) names no heading, HTML id or line of docs/a.md"},
		{"query-only-gone", "[x](?x#gone)", "link ](?x#gone) names no heading, HTML id or line of docs/a.md"},
		{"other", "[x](b.md#b)", ""},
		{"other-plain-line", "[x](b.md?plain=1#L3)", ""},
		{"other-rendered-line", "[x](b.md#L3)", "link ](b.md#L3) names no heading, HTML id or line of docs/b.md"},
		{"missing-file", "[x](gone.md)", "link ](gone.md) lands on nothing"},
		{"directory-anchor", "[x](sub/#gone)", ""}, // guard: a directory is not anchor-checked
		{"above-root", "[x](../../x.md)", "link ](../../x.md) lands on nothing"},
		{"other-not-markdown", "[x](c.go#L3)", ""},
		{"query-only", "[x](?x)", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			links := relativeLinks(tt.link)
			if len(links) != 1 {
				t.Fatalf("relativeLinks(%q) = %v, want one link", tt.link, links)
			}
			if got := checkLink(fsys, "docs/a.md", "docs", text, links[0]); got != tt.want {
				t.Errorf("checkLink(%q) = %q, want %q", tt.link, got, tt.want)
			}
		})
	}
}

// linkPath returns the slash-separated path from the repository root that target,
// a link in a file resolved from directory dir, names: a target starting with / is
// from the root. The target is cut at its first ?, as GitHub drops a query, and
// %XX-unescaped; a target that does not unescape, as in 100%.md, is kept as written.
func linkPath(dir, target string) string {
	target, _, _ = strings.Cut(target, "?")
	if unescaped, err := url.PathUnescape(target); err == nil {
		target = unescaped
	}
	if rooted, ok := strings.CutPrefix(target, "/"); ok {
		dir, target = ".", rooted
	}
	return filepath.ToSlash(filepath.Join(dir, target))
}

// plainView reports whether target, a link without its #anchor, asks for GitHub's
// source view of a file: its query has plain=1.
func plainView(target string) bool {
	_, query, _ := strings.Cut(target, "?")
	values, _ := url.ParseQuery(query) //nolint:errcheck // a malformed pair is dropped; ParseQuery still returns the rest, which count
	return values.Get("plain") == "1"
}

func TestPlainView(t *testing.T) {
	tests := []struct {
		target string
		want   bool
	}{
		{"RULES.md?plain=1", true},
		{"RULES.md", false},
		{"RULES.md?plain=0", false},
		{"RULES.md?x=1&plain=1", true},
		{"RULES.md?plain", false},
	}
	for _, tt := range tests {
		if got := plainView(tt.target); got != tt.want {
			t.Errorf("plainView(%q) = %t, want %t", tt.target, got, tt.want)
		}
	}
}

func TestRuleRows(t *testing.T) {
	doc := "Prose names [ctxname](#tr-ctxname).\n\n" +
		"| ID | Rule |\n|---|---|\n| <a id=\"tr-ctxname\"></a>TR-ctxname | ctx |\n| GS-1 | other |\n\n" +
		"| ID | Rule | Phase |\n|---|---|---|\n| <a id=\"tm-singleimpl\"></a>TM-singleimpl | one | P6 |\n"
	got, err := ruleRows(doc)
	if err != nil {
		t.Fatal(err)
	}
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
// specification by building the catalog tricorder mcp builds at startup, from the
// skills.FS it serves: a skill the server would refuse fails here first. The rules live
// in internal/skillserver and are tested there.
func TestSkillsAreValid(t *testing.T) {
	if _, err := skillserver.New(skills.FS, "test", nil); err != nil {
		t.Fatal(err)
	}
}

// TestSkillsFSHoldsEveryFile proves skills.FS, the copy tricorder mcp serves,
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
