package repo

import (
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

const (
	snippetsDir  = "docs/standards/snippets"
	standardsDoc = "agent-plugin/skills/go-standards/references/go-standards.md"
	beginMarker  = "// doc:begin"
	endMarker    = "// doc:end"
)

var goFence = regexp.MustCompile("(?s)```go\n(.*?)\n```")

// TestSnippetsAppearVerbatimInProposedStandards proves design D8: the code
// shown in go-standards is the code that compiles and lints clean.
func TestSnippetsAppearVerbatimInProposedStandards(t *testing.T) {
	var blocks []string
	for _, m := range goFence.FindAllStringSubmatch(readFile(t, standardsDoc), -1) {
		blocks = append(blocks, m[1])
	}
	checked := 0
	err := fs.WalkDir(os.DirFS(repoRoot(t)), snippetsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() || !strings.HasSuffix(name, ".go") || name == "doc.go" || name == "zz_stubs.go" {
			return nil
		}
		checked++
		region, err := snippetRegion(readFile(t, path))
		if err != nil {
			t.Errorf("%s: %v", path, err)
			return nil
		}
		for _, b := range blocks {
			if strings.Contains(b, region) {
				return nil
			}
		}
		t.Errorf("%s: its doc:begin/doc:end region is not in any go block of %s", path, standardsDoc)
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", snippetsDir, err)
	}
	if checked == 0 {
		t.Fatalf("no snippet files found under %s", snippetsDir)
	}
}

// snippetRegion returns the text between the file's single doc:begin and
// doc:end lines, with leading and trailing blank lines trimmed. Markers match
// only as whole lines, and the region must hold code.
func snippetRegion(text string) (string, error) {
	begin, end := "\n"+beginMarker+"\n", "\n"+endMarker+"\n"
	oneEach := strings.Count(text, beginMarker) == 1 && strings.Count(text, endMarker) == 1
	if !oneEach || !strings.Contains(text, begin) || !strings.Contains(text, end) {
		return "", fmt.Errorf("want exactly one %q line and one %q line", beginMarker, endMarker)
	}
	_, after, _ := strings.Cut(text, begin)
	region, _, found := strings.Cut("\n"+after, end)
	region = strings.Trim(region, "\n")
	if !found || region == "" {
		return "", fmt.Errorf("want code between %q and %q, in that order", beginMarker, endMarker)
	}
	return region, nil
}

// TestSnippetRegionRejectsMalformedMarkers keeps the D8 proof from passing
// vacuously: an empty region is contained in every go block.
func TestSnippetRegionRejectsMalformedMarkers(t *testing.T) {
	for name, text := range map[string]string{
		"marker with trailing text": "package p\n\n// doc:begin (shown in §15.2)\nfunc F() {}\n// doc:end\n",
		"empty region":              "package p\n\n// doc:begin\n// doc:end\n",
		"end before begin":          "package p\n\n// doc:end\nfunc F() {}\n// doc:begin\n",
	} {
		if region, err := snippetRegion(text); err == nil {
			t.Errorf("%s: got region %q, want an error", name, region)
		}
	}
	if region, err := snippetRegion("package p\n\n// doc:begin\n\nfunc F() {}\n\n// doc:end\n"); err != nil || region != "func F() {}" {
		t.Errorf("well-formed: got %q, %v; want %q, nil", region, err, "func F() {}")
	}
}
