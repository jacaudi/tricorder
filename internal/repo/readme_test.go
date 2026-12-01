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

// TestReadmeSectionsAgree checks that §11.1, the Appendix H template, readme:check and GS-95 list
// the README sections in one order: the README standard wins on layout, and all four restate its
// order, so they must not drift (issue #23).
func TestReadmeSectionsAgree(t *testing.T) {
	doc := readFile(t, standardsDoc)

	var listed []string
	for line := range strings.Lines(between(t, standardsDoc, doc, "\n### 11.1 README.md\n", "\n### 11.2 ")) {
		if numberedItem.MatchString(line) {
			if m := codeSpan.FindStringSubmatch(line); len(m) == 2 && strings.HasPrefix(m[1], "## ") {
				listed = append(listed, m[1])
			}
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

	required := quotedHeading.FindAllStringSubmatch(between(t, readmeCheckConfig, readFile(t, readmeCheckConfig), "const required = [", "];"), -1)
	if len(required) == 0 {
		t.Fatalf(`the required array of %s has no "## …" string; readme:check would require no section`, readmeCheckConfig)
	}
	rest := listed
	for _, m := range required {
		i := slices.Index(rest, m[1])
		if i < 0 {
			t.Errorf("the required array of %s has %q, which §11.1 of %s does not list after the headings before it (%q); keep required an ordered subset of §11.1's list", readmeCheckConfig, m[1], standardsDoc, listed)
			break
		}
		rest = rest[i+1:]
	}

	cell, _, _ := strings.Cut(between(t, rulesPath, readFile(t, rulesPath), "\n| GS-95 |", "\n"), "|")
	for _, h := range listed {
		name := strings.TrimPrefix(h, "## ")
		i := strings.Index(cell, name)
		if i < 0 {
			t.Errorf("the Rule cell of GS-95 in %s does not name %q after the sections before it in §11.1 of %s (%q); name §11.1's sections in its order", rulesPath, name, standardsDoc, listed)
			break
		}
		cell = cell[i+len(name):]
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
