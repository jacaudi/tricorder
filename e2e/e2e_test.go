//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder"
)

type issue struct {
	FromLinter string `json:"FromLinter"`
	Text       string `json:"Text"`
	Pos        struct {
		Filename string `json:"Filename"`
		Line     int    `json:"Line"`
	} `json:"Pos"`
}

type report struct {
	Issues []issue `json:"Issues"`
}

type outcome struct {
	report report
	stderr string
	exit   int
}

var update = flag.Bool("update", false, "rewrite e2e/testdata/upstream/expected.txt")

var disableLine = regexp.MustCompile(`(?m)^(\s*)disable: \[\]$`)

// ruleIDLinters emit a stable "<rule>: " message prefix (design D45).
var ruleIDLinters = []string{"revive", "gocritic", "staticcheck", "gosec", "tricorder", "govet", "modernize", "perfsprint", "iface"}

var ruleIDPrefix = regexp.MustCompile(`^([A-Za-z0-9-]+): `)

// nestedUpstream is the fixture module nested in upstream/ (design D52).
const nestedUpstream = "up124"

func repoPath(t *testing.T, parts ...string) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return filepath.Join(append([]string{root}, parts...)...)
}

// lint runs bin/custom-gcl in the fixture module dir with the given config.
func lint(t *testing.T, fixture, config string, extra ...string) outcome {
	t.Helper()
	return lintDir(t, repoPath(t, "e2e", "testdata", fixture), config, extra...)
}

// lintDir runs bin/custom-gcl in dir with the given config and a fresh
// cache, so no result cached by an earlier run can pass (design D55).
func lintDir(t *testing.T, dir, config string, extra ...string) outcome {
	t.Helper()
	bin := repoPath(t, "bin", "custom-gcl")
	if _, err := os.Stat(bin); err != nil {
		t.Fatalf("custom binary missing (run task go:gcl:build): %v", err)
	}
	args := append([]string{"run", "--output.json.path", "stdout", "--show-stats=false", "-c", config}, extra...)
	args = append(args, "./...")
	cmd := exec.CommandContext(t.Context(), bin, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+t.TempDir())
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	exit := 0
	if err := cmd.Run(); err != nil {
		exitErr, ok := errors.AsType[*exec.ExitError](err)
		if !ok {
			t.Fatalf("run %s: %v", bin, err)
		}
		exit = exitErr.ExitCode()
	}
	var r report
	if stdout.Len() > 0 {
		if err := json.NewDecoder(&stdout).Decode(&r); err != nil {
			t.Fatalf("decode JSON output: %v\nstderr:\n%s", err, stderr.String())
		}
	}
	return outcome{report: r, stderr: stderr.String(), exit: exit}
}

// copyModule copies e2e/testdata/<name> into a temporary directory and returns
// it. Some linters skip paths under testdata, so the copy is linted the way a
// consumer's code is (design D55).
func copyModule(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(repoPath(t, "e2e", "testdata", name))); err != nil {
		t.Fatalf("copy the %s fixture module: %v", name, err)
	}
	return dir
}

// tricorderLines renders tricorder findings as sorted "<rule>: <file>:<line>".
func tricorderLines(r report) []string {
	var lines []string
	for _, is := range r.Issues {
		if is.FromLinter != "tricorder" {
			continue
		}
		rule, _, _ := strings.Cut(is.Text, ": ")
		lines = append(lines, fmt.Sprintf("%s: %s:%d", rule, is.Pos.Filename, is.Pos.Line))
	}
	slices.Sort(lines)
	return lines
}

// ruleLines renders every finding as "<linter>[/<rule>] <prefix><file>:<line>",
// sorted, keeping duplicates (design D45).
func ruleLines(r report, prefix string) []string {
	lines := make([]string, 0, len(r.Issues))
	for _, is := range r.Issues {
		id := is.FromLinter
		if m := ruleIDPrefix.FindStringSubmatch(is.Text); m != nil && slices.Contains(ruleIDLinters, is.FromLinter) {
			id += "/" + m[1]
		}
		lines = append(lines, fmt.Sprintf("%s %s%s:%d", id, prefix, is.Pos.Filename, is.Pos.Line))
	}
	slices.Sort(lines)
	return lines
}

func readExpected(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "e2e", "testdata", "current", "expected.txt"))
	if err != nil {
		t.Fatalf("read expected.txt: %v", err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

// configWithDisable writes a copy of config/golangci.yml whose tricorder
// disable list is value, and returns its path.
func configWithDisable(t *testing.T, value string) string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "config", "golangci.yml"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	if n := len(disableLine.FindAll(data, -1)); n != 1 {
		t.Fatalf("config has %d lines matching %s, want exactly 1", n, disableLine)
	}
	path := filepath.Join(t.TempDir(), "golangci.yml")
	patched := disableLine.ReplaceAll(data, []byte("${1}disable: "+value))
	if err := os.WriteFile(path, patched, 0o600); err != nil {
		t.Fatalf("write patched config: %v", err)
	}
	return path
}

func count(lines []string, rule string) int {
	n := 0
	for _, l := range lines {
		if strings.HasPrefix(l, rule+": ") {
			n++
		}
	}
	return n
}

func TestCurrentFixtureMatchesExpected(t *testing.T) {
	out := lint(t, "current", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder")
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	got := tricorderLines(out.report)
	want := readExpected(t)
	if !slices.Equal(got, want) {
		t.Errorf("tricorder findings differ from expected.txt\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, a := range tricorder.All() {
		if count(got, a.Name) == 0 {
			t.Errorf("rule %s never fired on the current fixture", a.Name)
		}
	}
}

func TestDisableRemovesExactlyThatRule(t *testing.T) {
	baseOut := lint(t, "current", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder")
	out := lint(t, "current", configWithDisable(t, "[cobrarune]"), "--enable-only", "tricorder")
	if baseOut.exit != 1 || out.exit != 1 {
		t.Fatalf("exit = %d without disable, %d with it; want 1 (findings) for both\nstderr:\n%s%s", baseOut.exit, out.exit, baseOut.stderr, out.stderr)
	}
	base := tricorderLines(baseOut.report)
	if count(base, "cobrarune") == 0 {
		t.Fatal("cobrarune never fired without disable, so disabling it proves nothing") // positive control
	}
	var want []string
	for _, l := range base {
		if !strings.HasPrefix(l, "cobrarune: ") {
			want = append(want, l)
		}
	}
	if got := tricorderLines(out.report); !slices.Equal(got, want) {
		t.Errorf("with disable: [cobrarune]\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestDisableUnknownRuleFails(t *testing.T) {
	out := lint(t, "current", configWithDisable(t, "[nosuchrule]"), "--enable-only", "tricorder")
	if out.exit != 3 {
		t.Errorf("exit = %d, want 3 for an unknown rule", out.exit)
	}
	if !strings.Contains(out.stderr, `unknown rule "nosuchrule"`) {
		t.Errorf("stderr does not name the unknown rule:\n%s", out.stderr)
	}
}

func TestNolintSemantics(t *testing.T) {
	out := lint(t, "current", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder")
	got := tricorderLines(out.report)
	if slices.Contains(got, "ctxname: ctx.go:7") {
		t.Error("//nolint:tricorder did not suppress the ctxname finding on ctx.go:7")
	}
	if !slices.Contains(got, "ctxname: ctx.go:9") {
		t.Error("//nolint:ctxname unexpectedly suppressed the finding on ctx.go:9")
	}
	if !strings.Contains(out.stderr, "Found unknown linters in //nolint directives: ctxname") {
		t.Errorf("stderr lacks the unknown-linter warning for //nolint:ctxname:\n%s", out.stderr)
	}
}

func TestVersionGateWithPositiveControl(t *testing.T) {
	for _, name := range []string{"gated.go", "gated_test.go"} {
		cur, err := os.ReadFile(repoPath(t, "e2e", "testdata", "current", name))
		if err != nil {
			t.Fatalf("read current/%s: %v", name, err)
		}
		old, err := os.ReadFile(repoPath(t, "e2e", "testdata", "go118", name))
		if err != nil {
			t.Fatalf("read go118/%s: %v", name, err)
		}
		if !bytes.Equal(cur, old) {
			t.Errorf("go118/%s is not byte-identical to current/%s", name, name)
		}
	}
	got := tricorderLines(lint(t, "go118", repoPath(t, "config", "golangci.yml"), "--enable-only", "tricorder").report)
	for _, gated := range []string{"benchloop", "sprintfbytes", "newval"} {
		if n := count(got, gated); n != 0 {
			t.Errorf("gated rule %s fired %d times on a go 1.18 module, want 0", gated, n)
		}
	}
	for _, control := range []string{"ctxname", "cobrarune"} {
		if count(got, control) == 0 {
			t.Errorf("positive control %s did not fire on the go118 fixture; did tricorder load?", control)
		}
	}
}

func TestMusttagCoversViperMethods(t *testing.T) {
	out := lint(t, "musttag", repoPath(t, "config", "golangci.yml"))
	for _, is := range out.report.Issues {
		if is.FromLinter == "musttag" {
			return
		}
	}
	t.Errorf("no musttag finding on (*viper.Viper).Unmarshal of an untagged struct; stderr:\n%s", out.stderr)
}

// upstreamLines lints a copy of the upstream fixture module and its nested
// up124 module with the full baseline config and returns the golden lines.
func upstreamLines(t *testing.T) []string {
	t.Helper()
	dir := copyModule(t, "upstream")
	config := repoPath(t, "config", "golangci.yml")
	outer := lintDir(t, dir, config)
	nested := lintDir(t, filepath.Join(dir, nestedUpstream), config)
	if outer.exit != 1 || nested.exit != 1 {
		t.Fatalf("exit = %d (upstream) and %d (%s), want 1 (findings) for both\nstderr:\n%s%s", outer.exit, nested.exit, nestedUpstream, outer.stderr, nested.stderr)
	}
	lines := append(ruleLines(outer.report, ""), ruleLines(nested.report, nestedUpstream+"/")...)
	slices.Sort(lines)
	return lines
}

func TestUpstreamCatalogueMatchesExpected(t *testing.T) {
	got := upstreamLines(t)
	golden := repoPath(t, "e2e", "testdata", "upstream", "expected.txt")
	if *update {
		if err := os.WriteFile(golden, []byte(strings.Join(got, "\n")+"\n"), 0o600); err != nil {
			t.Fatalf("write the golden file: %v", err)
		}
		return
	}
	data, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read the golden file (create it with -update): %v", err)
	}
	want := strings.Split(strings.TrimSpace(string(data)), "\n")
	if !slices.Equal(got, want) {
		t.Errorf("upstream findings differ from the golden file; review, then rerun with -update\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// upstreamRow matches a RULES.md row for an upstream rule, UP-<n>.
var upstreamRow = regexp.MustCompile(`^\| UP-(\d+) \|`)

// upstreamStatuses reports, per status, whether the row needs golden
// evidence in its fixture directory (design D46).
var upstreamStatuses = map[string]bool{
	"ENFORCED":   true,
	"PARTIAL":    true,
	"GAP":        false,
	"DECLINED":   false,
	"NOT-STATIC": false,
}

// upstreamRowStatuses maps each fixture directory (up001 …) to the Status
// cell of its RULES.md row, the second-to-last cell, and reports duplicate rows.
func upstreamRowStatuses(t *testing.T) (map[string]string, []string) {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "RULES.md"))
	if err != nil {
		t.Fatalf("read RULES.md: %v", err)
	}
	rows := map[string]string{}
	var duplicates []string
	for line := range strings.SplitSeq(string(data), "\n") {
		m := upstreamRow.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			t.Fatalf("parse %q: %v", m[0], err)
		}
		dir := fmt.Sprintf("up%03d", n)
		if _, seen := rows[dir]; seen {
			duplicates = append(duplicates, dir+": duplicate RULES.md row")
		}
		cells := strings.Split(line, " | ")
		rows[dir] = cells[len(cells)-2]
	}
	return rows, duplicates
}

// upstreamEvidence counts golden lines per fixture directory.
func upstreamEvidence(t *testing.T) map[string]int {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "e2e", "testdata", "upstream", "expected.txt"))
	if err != nil {
		t.Fatalf("read the golden file: %v", err)
	}
	counts := map[string]int{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		_, location, _ := strings.Cut(line, " ")
		dir, _, _ := strings.Cut(location, "/")
		counts[dir]++
	}
	return counts
}

// upstreamDirs lists the fixture directories under e2e/testdata/upstream.
func upstreamDirs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(repoPath(t, "e2e", "testdata", "upstream"))
	if err != nil {
		t.Fatalf("read the upstream fixture module: %v", err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "up") {
			dirs = append(dirs, e.Name())
		}
	}
	return dirs
}

func TestUpstreamStatusMatchesEvidence(t *testing.T) {
	rows, problems := upstreamRowStatuses(t)
	evidence := upstreamEvidence(t)
	dirs := upstreamDirs(t)
	if len(rows) != 124 {
		problems = append(problems, fmt.Sprintf("RULES.md has %d UP rows, want 124", len(rows)))
	}
	for _, dir := range dirs {
		if _, ok := rows[dir]; !ok {
			problems = append(problems, dir+": fixture directory has no RULES.md row")
		}
	}
	for dir, status := range rows {
		if !slices.Contains(dirs, dir) {
			problems = append(problems, dir+": RULES.md row has no fixture directory")
		}
		needsEvidence, known := upstreamStatuses[status]
		switch {
		case !known:
			problems = append(problems, fmt.Sprintf("%s: status %q is not one of ENFORCED, PARTIAL, GAP, DECLINED, NOT-STATIC", dir, status))
		case needsEvidence && evidence[dir] == 0:
			problems = append(problems, fmt.Sprintf("%s: %s but no golden line", dir, status))
		case !needsEvidence && evidence[dir] > 0:
			problems = append(problems, fmt.Sprintf("%s: %s but %d golden lines", dir, status, evidence[dir]))
		}
	}
	slices.Sort(problems)
	if len(problems) > 0 {
		t.Errorf("RULES.md statuses disagree with the upstream evidence:\n%s", strings.Join(problems, "\n"))
	}
	t.Logf("checked %d UP rows against %d fixture directories", len(rows), len(dirs))
}
