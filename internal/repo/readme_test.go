package repo

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

// readmeCheckConfig holds the required headings readme:check enforces on README.md.
const readmeCheckConfig = ".taskfiles/readme.markdownlint-cli2.cjs"

var (
	numberedItem  = regexp.MustCompile(`^\d+\. `)
	quotedHeading = regexp.MustCompile(`"(## [^"]+)"`)
)

// TestReadmeSectionsAgree checks that §11.1, the Appendix H template and readme:check list the
// README sections in one order: the README standard wins on layout, and all three restate its
// order, so they must not drift (issue #23).
func TestReadmeSectionsAgree(t *testing.T) {
	doc := readFile(t, standardsDoc)

	var listed []string
	for line := range strings.Lines(between(t, standardsDoc, doc, "\n### 11.1 README.md\n", "\n### 11.2 ")) {
		if m := codeSpan.FindStringSubmatch(line); numberedItem.MatchString(line) && m != nil && strings.HasPrefix(m[1], "## ") {
			listed = append(listed, m[1])
		}
	}
	if len(listed) == 0 {
		t.Fatalf("§11.1 of %s lists no `## ` section in a numbered item; list the README sections, each item opening with its heading in a code span", standardsDoc)
	}

	var template []string
	_, fenced, ok := strings.Cut(between(t, standardsDoc, doc, "\n## Appendix H: README Template\n", "\n```\n"), "\n```markdown\n")
	if !ok {
		t.Fatalf("Appendix H of %s has no ```markdown fence", standardsDoc)
	}
	for line := range strings.Lines(fenced) {
		if strings.HasPrefix(line, "## ") {
			template = append(template, strings.TrimRight(line, " \t\r\n"))
		}
	}
	if !slices.Equal(template, listed) {
		t.Errorf("the Appendix H template of %s has the headings %q, but §11.1 of %s lists %q; make the template's ## headings match §11.1's list, in order", standardsDoc, template, standardsDoc, listed)
	}

	rest := listed
	for _, m := range quotedHeading.FindAllStringSubmatch(between(t, readmeCheckConfig, readFile(t, readmeCheckConfig), "const required = [", "];"), -1) {
		i := slices.Index(rest, m[1])
		if i < 0 {
			t.Errorf("the required array of %s has %q, which §11.1 of %s does not list after the headings before it (%q); keep required an ordered subset of §11.1's list", readmeCheckConfig, m[1], standardsDoc, listed)
			break
		}
		rest = rest[i+1:]
	}
}

// between returns the text of file between the first start and the next end.
func between(t *testing.T, file, text, start, end string) string {
	t.Helper()
	_, after, ok := strings.Cut(text, start)
	if !ok {
		t.Fatalf("%s has no %q", file, start)
	}
	inner, _, ok := strings.Cut(after, end)
	if !ok {
		t.Fatalf("%s has no %q after %q", file, end, start)
	}
	return inner
}
