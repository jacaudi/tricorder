package repo

import (
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// citation is a commit a text cites and the 1-based line that cites it.
type citation struct {
	line int
	sha  string
}

// commitCitation matches "commit <sha>" or "commits <sha>", the SHA in lower-case hex.
var commitCitation = regexp.MustCompile(`\bcommits? ([0-9a-f]{7,40})\b`)

// citedCommits returns the commits text cites, in order. A hex run without a digit
// is a word ("commit added"), not a SHA.
func citedCommits(text string) []citation {
	var cs []citation
	n := 0
	for line := range strings.Lines(text) {
		n++
		for _, m := range commitCitation.FindAllStringSubmatch(line, -1) {
			if strings.ContainsAny(m[1], "0123456789") {
				cs = append(cs, citation{n, m[1]})
			}
		}
	}
	return cs
}

// TestCitedCommitsExist checks that every commit a tracked file cites is in this
// repository's history, so a history rewrite cannot leave a citation dangling. Dated
// records and verbatim commit messages are skipped: they quote history as it stood;
// so is version_test.go, whose build stamp cites a fake commit.
func TestCitedCommitsExist(t *testing.T) {
	root := repoRoot(t)
	git := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = root
		return cmd
	}
	out, err := git("ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	skipped := []string{"docs/designs/", "docs/plans/", "docs/research/", "docs/proposed/", "docs/prompts/", "CHANGELOG.md", "scripts/commits/testdata/", "cmd/tricorder/version_test.go"}
	for name := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if slices.ContainsFunc(skipped, func(p string) bool { return strings.HasPrefix(name, p) }) {
			continue
		}
		for _, c := range citedCommits(readFile(t, name)) {
			if git("merge-base", "--is-ancestor", c.sha, "HEAD").Run() != nil {
				t.Errorf("%s:%d: commit %s is not in this repository's history", name, c.line, c.sha)
			}
		}
	}
}

func TestCitedCommits(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []citation
	}{
		{"a_citation", "fixed in commit 05f4881.", []citation{{1, "05f4881"}}},
		{"no_citation", "issue #7, 1234567 and f858dac", nil},
		{"all_letters_is_a_word", "commit deadbee, commit added", nil},
		{"all_digit_sha", "commit 3525830", []citation{{1, "3525830"}}},
		{"too_short", "commit abc123", nil},
		{"uppercase_is_not_a_sha", "commit 05F4881", nil},
		{"two_on_one_line", "commits a03a82e and commit bf2c1f0", []citation{{1, "a03a82e"}, {1, "bf2c1f0"}}},
		{"line_numbers", "one\ntwo\n(commit f858dac)\n", []citation{{3, "f858dac"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := citedCommits(tt.text); !slices.Equal(got, tt.want) {
				t.Errorf("citedCommits(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}
