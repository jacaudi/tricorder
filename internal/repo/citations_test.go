package repo

import (
	"cmp"
	"context"
	"errors"
	"fmt"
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

// shallow reports whether the repository at root is a shallow clone, which lacks the
// history a cited commit is looked up in.
func shallow(ctx context.Context, root string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--is-shallow-repository")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("git rev-parse --is-shallow-repository: %w", err)
	}
	return strings.TrimSpace(string(out)) == "true", nil
}

// isAncestor reports whether sha is an ancestor of HEAD in the repository at root.
// git merge-base --is-ancestor exits 0 for yes and 1 for no; any other exit, such as
// 128 for an unknown object, is an error carrying git's stderr (git-merge-base(1)).
func isAncestor(ctx context.Context, root, sha string) (bool, error) {
	cmd := exec.CommandContext(ctx, "git", "merge-base", "--is-ancestor", sha, "HEAD")
	cmd.Dir = root
	var stderr strings.Builder
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ee, ok := errors.AsType[*exec.ExitError](err); ok && ee.ExitCode() == 1 {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("git merge-base: %s", cmp.Or(strings.TrimSpace(stderr.String()), err.Error()))
	}
	return true, nil
}

// TestCitedCommitsExist checks that every commit a tracked file cites is in this
// repository's history, so a history rewrite cannot leave a citation dangling. Skipped:
// the dated records (docs/designs, docs/plans, docs/research, docs/proposed and
// CHANGELOG.md), which quote history as it stood, even where they cite no commit
// today; the verbatim commit messages in scripts/commits/testdata; and
// version_test.go, whose build stamp cites a fake commit.
func TestCitedCommitsExist(t *testing.T) {
	root := repoRoot(t)
	sh, err := shallow(t.Context(), root)
	if err != nil {
		t.Fatal(err)
	}
	if sh {
		t.Fatal("shallow clone: TestCitedCommitsExist needs full history (git fetch --unshallow)")
	}
	git := func(args ...string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = root
		return cmd
	}
	out, err := git("ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	skipped := []string{"docs/designs/", "docs/plans/", "docs/research/", "docs/proposed/", "CHANGELOG.md", "scripts/commits/testdata/", "cmd/tricorder/version_test.go"}
	for name := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if slices.ContainsFunc(skipped, func(p string) bool { return strings.HasPrefix(name, p) }) {
			continue
		}
		for _, c := range citedCommits(readFile(t, name)) {
			ok, err := isAncestor(t.Context(), root, c.sha)
			switch {
			case err != nil:
				t.Errorf("%s:%d: commit %s: %v", name, c.line, c.sha, err)
			case !ok:
				t.Errorf("%s:%d: commit %s is not an ancestor of HEAD", name, c.line, c.sha)
			}
		}
	}
}

func TestShallow(t *testing.T) {
	root := repoRoot(t)
	clone := t.TempDir()
	cmd := exec.CommandContext(t.Context(), "git", "clone", "-q", "--depth", "1", "file://"+root, clone)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git clone --depth 1: %v\n%s", err, out)
	}
	tests := []struct {
		name string
		dir  string
		want bool
	}{
		{"repo_root", root, false},
		{"depth_1_clone", clone, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := shallow(t.Context(), tt.dir); err != nil || got != tt.want {
				t.Errorf("shallow(%s) = %v, %v; want %v, nil", tt.dir, got, err, tt.want)
			}
		})
	}
}

func TestIsAncestor(t *testing.T) {
	root := repoRoot(t)
	tests := []struct {
		name    string
		sha     string
		want    bool
		wantErr bool
	}{
		{"known_ancestor", "3525830", true, false},
		{"unknown_object", "deadbe1", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := isAncestor(t.Context(), root, tt.sha)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("isAncestor(%s) = %v, %v; want %v, error %v", tt.sha, got, err, tt.want, tt.wantErr)
			}
		})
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
