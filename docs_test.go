package tricorder

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	snippetsDir    = "docs/proposed/snippets"
	proposedStdDoc = "docs/proposed/go-standards.md"
	beginMarker    = "// doc:begin"
	endMarker      = "// doc:end"
)

var goFence = regexp.MustCompile("(?s)```go\n(.*?)\n```")

// TestSnippetsAppearVerbatimInProposedStandards proves design D8: the code
// shown in the proposed go-standards is the code that compiles and lints clean.
func TestSnippetsAppearVerbatimInProposedStandards(t *testing.T) {
	var blocks []string
	for _, m := range goFence.FindAllStringSubmatch(readFile(t, proposedStdDoc), -1) {
		blocks = append(blocks, m[1])
	}
	checked := 0
	err := filepath.WalkDir(snippetsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() || !strings.HasSuffix(name, ".go") || name == "doc.go" || name == "zz_stubs.go" {
			return nil
		}
		checked++
		region := snippetRegion(t, path)
		for _, b := range blocks {
			if strings.Contains(b, region) {
				return nil
			}
		}
		t.Errorf("%s: its doc:begin/doc:end region is not in any go block of %s", path, proposedStdDoc)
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
// doc:end lines, with leading and trailing blank lines trimmed.
func snippetRegion(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	text := string(data)
	if strings.Count(text, beginMarker) != 1 || strings.Count(text, endMarker) != 1 {
		t.Fatalf("%s: want exactly one %q and one %q line", path, beginMarker, endMarker)
	}
	_, after, _ := strings.Cut(text, beginMarker+"\n")
	region, _, _ := strings.Cut(after, endMarker)
	return strings.Trim(region, "\n")
}
