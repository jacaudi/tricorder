package twin

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// doc:begin

// nouns turns denylist.go into allowlist.go: each noun, and its article.
var nouns = strings.NewReplacer(" a denylist", " an allowlist", "Denylist", "Allowlist", "denylist", "allowlist")

// TestDenylistAllowlistStayInStep fails when denylist.go and allowlist.go
// differ in more than their noun, so a change to one is made to both.
func TestDenylistAllowlistStayInStep(t *testing.T) {
	if diff := twinDiff(t, "denylist.go", "allowlist.go", nouns); diff != "" {
		t.Errorf("denylist.go and allowlist.go differ in more than their noun; make the change to both: %s", diff)
	}
}

// twinDiff returns the first line at which file a, with r applied and
// gofmt redoing the alignment, differs from file b, or "". The text up to
// each file's package clause, its own //nolint:dupl reason, is skipped.
func twinDiff(t *testing.T, a, b string, r *strings.Replacer) string {
	t.Helper()
	body := func(name string, r *strings.Replacer) []string {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		_, rest, _ := strings.Cut(string(data), "\npackage ")
		out, err := format.Source([]byte("package " + r.Replace(rest)))
		if err != nil {
			t.Fatalf("gofmt %s: %v", name, err)
		}
		return strings.Split(string(out), "\n")
	}
	got, want := body(a, r), body(b, strings.NewReplacer())
	line := func(lines []string, i int) string {
		if i < len(lines) {
			return lines[i]
		}
		return "the end of the file"
	}
	for i := range max(len(got), len(want)) {
		if line(got, i) != line(want, i) {
			return fmt.Sprintf("%s has %q where %s has %q", a, line(got, i), b, line(want, i))
		}
	}
	return ""
}

// doc:end

// TestTwinDiffReportsAOneSidedEdit proves the twin-lock test can fail: an
// edit to one twin only is reported, at its line.
func TestTwinDiffReportsAOneSidedEdit(t *testing.T) {
	data, err := os.ReadFile("allowlist.go")
	if err != nil {
		t.Fatal(err)
	}
	edited := filepath.Join(t.TempDir(), "allowlist.go")
	if err := os.WriteFile(edited, []byte(strings.Replace(string(data), "is not listed", "was never listed", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	got := twinDiff(t, "denylist.go", edited, nouns)
	if !strings.Contains(got, "was never listed") {
		t.Errorf("twinDiff after a one-sided edit = %q, want the edited line", got)
	}
}
