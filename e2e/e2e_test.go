//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/analyzers"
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

// rulesPath is the file of the rules, in the tricorder-lint skill.
const rulesPath = "agent-plugin/skills/tricorder-lint/references/RULES.md"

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
	for _, a := range analyzers.All() {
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

// moduleLines builds tricorder and runs tricorder module --json in dir, a copy of
// the upstream fixture module, and returns one "tricorder-module/<rule>
// <path>:<line>" golden line per finding (D245). The command must exit 1.
func moduleLines(t *testing.T, dir string) []string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "tricorder")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "./cmd/tricorder")
	build.Dir = repoPath(t)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build tricorder: %v\n%s", err, out)
	}
	cmd := exec.CommandContext(t.Context(), bin, "module", "--json")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	if err != nil && !ok {
		t.Fatalf("run %s: %v", bin, err)
	}
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("tricorder module exit = %d, want 1 (findings)\nstdout:\n%s\nstderr:\n%s", cmd.ProcessState.ExitCode(), stdout.String(), stderr.String())
	}
	var r struct {
		Findings []struct {
			Path string `json:"path"`
			Line int    `json:"line"`
			Rule string `json:"rule"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &r); err != nil {
		t.Fatalf("decode tricorder module JSON: %v\nstdout:\n%s", err, stdout.String())
	}
	var lines []string
	for _, f := range r.Findings {
		lines = append(lines, fmt.Sprintf("tricorder-module/%s %s:%d", f.Rule, f.Path, f.Line))
	}
	return lines
}

// upstreamLines lints a copy of the upstream fixture module and its nested
// up124 module with the baseline config, pkgdocfile disabled (D222), runs
// tricorder module in the copy (not in up124: its test imports its own package,
// so the module-wide load fails, D245), and returns the golden lines.
func upstreamLines(t *testing.T) []string {
	t.Helper()
	dir := copyModule(t, "upstream")
	// pkgdocfile is disabled: the fixtures keep their package docs in upNNN.go and GS-39 has no UP row (D222).
	config := configWithDisable(t, "[pkgdocfile]")
	outer := lintDir(t, dir, config)
	nested := lintDir(t, filepath.Join(dir, nestedUpstream), config)
	if outer.exit != 1 || nested.exit != 1 {
		t.Fatalf("exit = %d (upstream) and %d (%s), want 1 (findings) for both\nstderr:\n%s%s", outer.exit, nested.exit, nestedUpstream, outer.stderr, nested.stderr)
	}
	lines := append(ruleLines(outer.report, ""), ruleLines(nested.report, nestedUpstream+"/")...)
	lines = append(lines, moduleLines(t, dir)...)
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
	if missing, extra := lineDiff(got, want); len(missing)+len(extra) > 0 {
		t.Errorf("upstream findings differ from the golden file; review, then rerun with -update\nin the golden, not reported:\n%s\nreported, not in the golden:\n%s", strings.Join(missing, "\n"), strings.Join(extra, "\n"))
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

// upstreamRowCells is the cell count of a RULES.md UP row:
// ID | Rule | Source(s) | Enforced by | Status | Phase.
const upstreamRowCells = 6

// upstreamRowStatuses reads RULES.md and returns parseUpstreamRows' result.
func upstreamRowStatuses(t *testing.T) (map[string]string, []string) {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, rulesPath))
	if err != nil {
		t.Fatalf("read %s: %v", rulesPath, err)
	}
	return parseUpstreamRows(string(data))
}

// parseUpstreamRows maps each fixture directory (up001 …) to the Status cell
// of its RULES.md row, the second-to-last cell. Duplicate and malformed rows
// are reported as problems instead of stopping the test.
func parseUpstreamRows(text string) (map[string]string, []string) {
	rows := map[string]string{}
	var problems []string
	for line := range strings.SplitSeq(text, "\n") {
		m := upstreamRow.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		n, err := strconv.Atoi(m[1])
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: unparseable row number: %v", m[0], err))
			continue
		}
		dir := fmt.Sprintf("up%03d", n)
		cells := strings.Split(line, " | ")
		if len(cells) < upstreamRowCells {
			problems = append(problems, fmt.Sprintf("%s: malformed RULES.md row (%d cells, want %d)", dir, len(cells), upstreamRowCells))
			continue
		}
		if _, seen := rows[dir]; seen {
			problems = append(problems, dir+": duplicate RULES.md row")
		}
		rows[dir] = cells[len(cells)-2]
	}
	return rows, problems
}

// lineDiff returns the lines of want missing from got and the lines of got
// not in want, counting duplicates, each in got/want order.
func lineDiff(got, want []string) (missing, extra []string) {
	remaining := map[string]int{}
	for _, l := range want {
		remaining[l]++
	}
	for _, l := range got {
		if remaining[l] > 0 {
			remaining[l]--
			continue
		}
		extra = append(extra, l)
	}
	for _, l := range want {
		if remaining[l] > 0 {
			remaining[l]--
			missing = append(missing, l)
		}
	}
	return missing, extra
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

func TestParseUpstreamRows(t *testing.T) {
	text := strings.Join([]string{
		"| ID | Rule | Source(s) | Enforced by | Status | Phase |",
		"| UP-1 | Receiver names | CRC#receiver-names | staticcheck `ST1006` | PARTIAL | P5 |",
		"| UP-5 | truncated",
		"| UP-7 | One-method interfaces | EG#interface-names | — (gap) | GAP | P5 |",
		"| UP-7 | One-method interfaces | EG#interface-names | — (gap) | GAP | P5 |",
		"| UP-9 | Package names | EG#package-names | revive | enforced | P2 |",
	}, "\n")
	rows, problems := parseUpstreamRows(text)
	wantRows := map[string]string{"up001": "PARTIAL", "up007": "GAP", "up009": "enforced"}
	if !maps.Equal(rows, wantRows) {
		t.Errorf("parseUpstreamRows rows = %v, want %v", rows, wantRows)
	}
	wantProblems := []string{
		"up005: malformed RULES.md row (2 cells, want 6)",
		"up007: duplicate RULES.md row",
	}
	if !slices.Equal(problems, wantProblems) {
		t.Errorf("parseUpstreamRows problems = %q, want %q", problems, wantProblems)
	}
}

func TestLineDiff(t *testing.T) {
	tests := []struct {
		name        string
		got, want   []string
		wantMissing []string
		wantExtra   []string
	}{
		{name: "identical", got: []string{"a", "b"}, want: []string{"a", "b"}},
		{name: "added", got: []string{"a", "b", "c"}, want: []string{"a", "b"}, wantExtra: []string{"c"}},
		{name: "removed", got: []string{"a"}, want: []string{"a", "b"}, wantMissing: []string{"b"}},
		{name: "duplicate_count", got: []string{"a", "a", "b"}, want: []string{"a", "b", "b"}, wantMissing: []string{"b"}, wantExtra: []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			missing, extra := lineDiff(tt.got, tt.want)
			if !slices.Equal(missing, tt.wantMissing) || !slices.Equal(extra, tt.wantExtra) {
				t.Errorf("lineDiff(%q, %q) = missing %q, extra %q; want missing %q, extra %q", tt.got, tt.want, missing, extra, tt.wantMissing, tt.wantExtra)
			}
		})
	}
}

// TestBaselineFlagsConfigLibrariesPlaintextAndSecrets pins the config-only rules
// GS-17 (struct-tag config libraries outside cmd/ and tests), GS-55 (plaintext
// listener or transport) and GS-54 (G101 on `var Password = "..."`), each with
// its control: cmd/ and test imports, TLS, a justified opt-out, a comparison
// with "" and a plain string stay quiet.
func TestBaselineFlagsConfigLibrariesPlaintextAndSecrets(t *testing.T) {
	out := lintDir(t, copyModule(t, "baseline"), repoPath(t, "config", "golangci.yml"), "--enable-only", "depguard,forbidigo,gosec")
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	got := ruleLines(out.report, "")
	want := []string{
		"depguard libcfg/libcfg.go:5",
		"depguard libcfg/libcfg.go:6",
		"depguard libcfg/libcfg.go:7",
		"depguard libcfg/libcfg.go:8",
		"forbidigo plaintext.go:15",
		"forbidigo plaintext.go:19",
		"forbidigo plaintext.go:36",
		"forbidigo plaintext.go:36",
		"forbidigo plaintext.go:41",
		"forbidigo plaintext.go:45",
		"gosec/G101 secrets.go:39",
		"gosec/G101 secrets.go:4",
		"gosec/G101 secrets.go:42",
		"gosec/G114 plaintext.go:15",
		"gosec/G114 plaintext.go:41",
		"gosec/G114 plaintext.go:50",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings differ\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestBaselineRunsPreventiveLinters pins SR-17: the baseline enables bidichk,
// reassign, durationcheck, exptostd, usestdlibvars and asciicheck, each proved
// by one probe in the preventive fixture module.
func TestBaselineRunsPreventiveLinters(t *testing.T) {
	out := lintDir(t, copyModule(t, "preventive"), repoPath(t, "config", "golangci.yml"))
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	preventive := []string{"bidichk", "reassign", "durationcheck", "exptostd", "usestdlibvars", "asciicheck"}
	got := slices.DeleteFunc(ruleLines(out.report, ""), func(l string) bool {
		id, _, _ := strings.Cut(l, " ")
		return !slices.Contains(preventive, id)
	})
	want := []string{
		"asciicheck preventive.go:37",
		"bidichk preventive.go:14",
		"durationcheck preventive.go:23",
		"exptostd preventive.go:10",
		"reassign preventive.go:18",
		"usestdlibvars preventive.go:33",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings differ\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestBaselineBansYAMLAndErrorsLibraries pins commit a03a82e, H4 and #154:
// one YAML library, go.yaml.in/yaml/v4. The archived gopkg.in/yaml.v3, the
// fork's v2 and v3 majors and goccy/go-yaml are denied with a message that
// names v4, as is cockroachdb/errors. The v4 major is not, nor is
// sigs.k8s.io/yaml: go-standards §10.1 approves it for Kubernetes types, a
// scope depguard cannot see.
func TestBaselineBansYAMLAndErrorsLibraries(t *testing.T) {
	out := lintDir(t, copyModule(t, "depban"), repoPath(t, "config", "golangci.yml"), "--enable-only", "depguard")
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	var got []string
	for _, is := range out.report.Issues {
		got = append(got, fmt.Sprintf("%s:%d %s", is.Pos.Filename, is.Pos.Line, is.Text))
	}
	slices.Sort(got)
	want := []string{
		"archived/archived.go:4 import 'gopkg.in/yaml.v3' is not allowed from list 'banned': gopkg.in/yaml.v2 and yaml.v3 are archived; use go.yaml.in/yaml/v4 (go-standards §10.2)",
		"crdb/crdb.go:4 import 'github.com/cockroachdb/errors' is not allowed from list 'banned': fmt.Errorf with %w and errors.Is/As (go-standards §4.4)",
		"fork/fork.go:4 import 'go.yaml.in/yaml/v3' is not allowed from list 'banned': one YAML library: go.yaml.in/yaml/v3 is a frozen major; use go.yaml.in/yaml/v4 (go-standards §10.2)",
		"goccy/goccy.go:4 import 'github.com/goccy/go-yaml' is not allowed from list 'banned': one YAML library: use go.yaml.in/yaml/v4 (go-standards §10.2)",
		"yamlv2/yamlv2.go:4 import 'go.yaml.in/yaml/v2' is not allowed from list 'banned': one YAML library: go.yaml.in/yaml/v2 is a frozen major; use go.yaml.in/yaml/v4 (go-standards §10.2)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings differ\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestLayeringExample pins issue #4: the commented layer rules in
// config/golangci.yml, uncommented and pointed at a fixture module, report an
// upward import and nothing else.
func TestLayeringExample(t *testing.T) {
	out := lintDir(t, copyModule(t, "layering"), layeringConfig(t), "--enable-only", "depguard")
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	var got []string
	for _, is := range out.report.Issues {
		got = append(got, fmt.Sprintf("%s:%d %s", is.Pos.Filename, is.Pos.Line, is.Text))
	}
	slices.Sort(got)
	want := []string{
		"internal/core/core.go:4 import 'example.com/layering/internal/cli' is not allowed from list 'layer-core': core sits below cli (go-standards §2)",
		"internal/core/sub/sub.go:4 import 'example.com/layering/internal/engine' is not allowed from list 'layer-core': core sits below engine (go-standards §2)",
		"internal/engine/engine.go:5 import 'example.com/layering/internal/cli' is not allowed from list 'layer-engine': engine sits below cli (go-standards §2)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings differ\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// layeringConfig writes a copy of config/golangci.yml with the commented
// block that starts at "# layer-core:" uncommented and its module path
// replaced by the fixture's, and returns its path.
func layeringConfig(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, "config", "golangci.yml"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	lines := strings.Split(string(data), "\n")
	var starts []int
	for i, l := range lines {
		if strings.TrimSpace(l) == "# layer-core:" {
			starts = append(starts, i)
		}
	}
	if len(starts) != 1 {
		t.Fatalf("config has %d %q lines, want exactly 1", len(starts), "# layer-core:")
	}
	start := starts[0]
	indent, _, _ := strings.Cut(lines[start], "#")
	prefix := indent + "# "
	end := start
	for end < len(lines) && strings.HasPrefix(lines[end], prefix) && strings.TrimSpace(lines[end][len(prefix):]) != "" {
		end++
	}
	if end-start < 2 {
		t.Fatalf("the %q block has %d lines, want at least 2", "# layer-core:", end-start)
	}
	for i := start; i < end; i++ {
		lines[i] = indent + lines[i][len(prefix):]
	}
	block := strings.Join(lines[start:end], "\n")
	if !strings.Contains(block, "github.com/acme/widget") {
		t.Fatalf("the %q block names no github.com/acme/widget path", "# layer-core:")
	}
	lines = slices.Replace(lines, start, end, strings.ReplaceAll(block, "github.com/acme/widget", "example.com/layering"))
	path := filepath.Join(t.TempDir(), "golangci.yml")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		t.Fatalf("write patched config: %v", err)
	}
	return path
}

// TestDepguardHidesSubpackages pins depguard v2.2.1's single-candidate
// matching that the layering comment in config/golangci.yml warns about: an
// import is tested only against the deny entry that sorts last at or before
// it. When golangci-lint builds a depguard that matches the longest entry
// (v2.3.0, fb741fb), cli/sub and engine/zeta are reported, this test fails,
// and issue #100 drops the caveat and this test.
func TestDepguardHidesSubpackages(t *testing.T) {
	dir := copyModule(t, "depguardorder")
	out := lintDir(t, dir, filepath.Join(dir, "golangci.yml"), "--enable-only", "depguard")
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	denied := regexp.MustCompile(`^import '([^']+)' is not allowed from list '([^']+)'`)
	var got []string
	for _, is := range out.report.Issues {
		m := denied.FindStringSubmatch(is.Text)
		if m == nil {
			t.Errorf("unexpected finding %s:%d %s", is.Pos.Filename, is.Pos.Line, is.Text)
			continue
		}
		got = append(got, m[2]+" "+m[1])
	}
	slices.Sort(got)
	want := []string{
		"anchored example.com/order/internal/cli",
		"anchored example.com/order/internal/cli/sub",
		"anchored example.com/order/internal/engine/plugins",
		"plain example.com/order/internal/cli",
		"plain example.com/order/internal/engine/plugins",
		"safe example.com/order/internal/cli",
		"safe example.com/order/internal/cli/sub",
		"safe example.com/order/internal/engine/plugins",
		"safe example.com/order/internal/engine/zeta",
	}
	if !slices.Equal(got, want) {
		t.Errorf("depguard's matching differs from v2.2.1's (issue #100):\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestBaselineExemptsMustGlobals checks the gochecknoglobals source:
// exclusion (D6): a package var initialized by a Must* call is not reported;
// an unexported must helper, a plain call and a must-prefixed name that is
// not Must* stay reported.
func TestBaselineExemptsMustGlobals(t *testing.T) {
	out := lintDir(t, copyModule(t, "baseline"), repoPath(t, "config", "golangci.yml"), "--enable-only", "gochecknoglobals")
	if out.exit != 1 {
		t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
	}
	got := slices.DeleteFunc(ruleLines(out.report, ""), func(l string) bool { return !strings.Contains(l, " globals/") })
	want := []string{
		"gochecknoglobals globals/globals.go:21",
		"gochecknoglobals globals/globals.go:25",
		"gochecknoglobals globals/globals.go:27",
		"gochecknoglobals globals/globals.go:31",
	}
	if !slices.Equal(got, want) {
		t.Errorf("findings differ\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestBaselineGlobalsIgnoreModuleRoot pins the fix in commit 05f4881: a
// binary's version, commit and date vars are exempt and its other globals are
// reported, the same with the module root above cmd/ (go-standards §2) and
// with a go.mod inside cmd/<bin>/, where the gomod-relative path holds no
// cmd/.
func TestBaselineGlobalsIgnoreModuleRoot(t *testing.T) {
	config := repoPath(t, "config", "golangci.yml")
	nested := filepath.Join(copyModule(t, "baseline"), "cmd", "stamp")
	if err := os.WriteFile(filepath.Join(nested, "go.mod"), []byte("module example.com/stamp\n\ngo 1.27\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, dir, file string
	}{
		{"root_above_cmd", copyModule(t, "baseline"), "cmd/stamp/main.go"},
		{"gomod_in_cmd_stamp", nested, "main.go"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := lintDir(t, tt.dir, config, "--enable-only", "gochecknoglobals")
			if out.exit != 1 {
				t.Fatalf("exit = %d, want 1 (findings)\nstderr:\n%s", out.exit, out.stderr)
			}
			got := slices.DeleteFunc(ruleLines(out.report, ""), func(l string) bool { return !strings.Contains(l, " "+tt.file+":") })
			want := []string{"gochecknoglobals " + tt.file + ":13"}
			if !slices.Equal(got, want) {
				t.Errorf("findings differ\ngot:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// TestSubtestnameFixKeepsTestNames pins the fix in commit a03a82e: --fix
// replaces the spaces in subtest name literals, one of them also reported by
// rawstring, and go test -v reports the same subtest names after as before.
func TestSubtestnameFixKeepsTestNames(t *testing.T) {
	dir := copyModule(t, "subtestfix")
	config := repoPath(t, "config", "golangci.yml")
	before := runNames(t, dir)
	overlap := []string{"rawstring: names_test.go:9", "subtestname: names_test.go:9"}
	if got := tricorderLines(lintDir(t, dir, config, "--enable-only", "tricorder").report); !slices.Contains(got, overlap[0]) || !slices.Contains(got, overlap[1]) {
		t.Fatalf("findings = %q, want both of %q", got, overlap)
	}
	if out := lintDir(t, dir, config, "--enable-only", "tricorder", "--fix"); out.exit != 1 {
		t.Fatalf("--fix exit = %d, want 1 (rawstring stays reported)\nstderr:\n%s", out.exit, out.stderr)
	}
	src, err := os.ReadFile(filepath.Join(dir, "names_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, lit := range []string{`"has_space"`, `"say_\"hi\"_now"`, `"row_one"`, `"row_two"`} {
		if !strings.Contains(string(src), lit) {
			t.Errorf("fixed source has no %s:\n%s", lit, src)
		}
	}
	if after := runNames(t, dir); !slices.Equal(after, before) {
		t.Errorf("go test -v subtest names changed\nbefore:\n%s\nafter:\n%s", strings.Join(before, "\n"), strings.Join(after, "\n"))
	}
}

// runNames runs go test -v in dir and returns its === RUN lines.
func runNames(t *testing.T, dir string) []string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", "-run", ".", "./...")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test: %v\n%s", err, out)
	}
	var names []string
	for line := range strings.Lines(string(out)) {
		if name, ok := strings.CutPrefix(line, "=== RUN"); ok {
			names = append(names, strings.TrimSpace(name))
		}
	}
	if len(names) != 5 {
		t.Fatalf("go test -v ran %d tests, want 5:\n%s", len(names), out)
	}
	return names
}
