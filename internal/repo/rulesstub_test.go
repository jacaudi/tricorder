package repo

import (
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/rulesurl"
)

// TestRulesURLBase ties rulesurl.Base, which every finding URL starts with, to the
// file that holds the rules.
func TestRulesURLBase(t *testing.T) {
	got, want := rulesurl.Base, repoBlobURL+rulesPath
	if got != want {
		t.Errorf("rulesurl.Base = %q, want %q", got, want)
	}
}

// TestRootRulesStubPointsAtTheRules proves a finding URL from a v1.0.0 binary, which
// names the root RULES.md, lands on a file that links the rules' new home.
func TestRootRulesStubPointsAtTheRules(t *testing.T) {
	stub := readFile(t, "RULES.md")
	if n := strings.Count(stub, "\n"); n > 5 {
		t.Errorf("root RULES.md has %d lines, want at most 5", n)
	}
	if want := "](" + rulesPath + ")"; !strings.Contains(stub, want) {
		t.Errorf("root RULES.md does not contain %q", want)
	}
	if strings.Contains(stub, "<a id=") {
		t.Error("root RULES.md holds an anchor; the rules live in " + rulesPath)
	}
}

// datedRecords are the directories of records that are never edited.
var datedRecords = []string{"docs/designs/", "docs/plans/", "docs/research/"}

// TestNothingLinksToRulesStub checks that no markdown file but a dated record links
// the root RULES.md stub, by a relative link or its absolute URL: a link names the
// rules' real file.
func TestNothingLinksToRulesStub(t *testing.T) {
	root := repoRoot(t)
	cmd := exec.CommandContext(t.Context(), "git", "ls-files", "-z", "--", "*.md")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	stubURL := repoBlobURL + "RULES.md"
	for name := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		dated := slices.ContainsFunc(datedRecords, func(p string) bool { return strings.HasPrefix(name, p) })
		if name == "RULES.md" || name == "CHANGELOG.md" || dated {
			continue // the stub itself and the dated records
		}
		text := readFile(t, name)
		for _, l := range relativeLinks(text) {
			if l.target != "" && linkPath(filepath.Dir(name), l.target) == "RULES.md" {
				t.Errorf("%s:%d: link %s names the root RULES.md stub; link %s", name, l.line, l.link, rulesPath)
			}
		}
		if strings.Contains(text, stubURL) {
			t.Errorf("%s: names %s, the root RULES.md stub; link %s", name, stubURL, rulesPath)
		}
	}
}
