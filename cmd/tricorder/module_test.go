package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/jacaudi/tricorder/internal/modrules"
)

// testdataDir is the absolute path of testdata: a run changes into a fixture,
// so a relative path would stop resolving.
var testdataDir string

func TestMain(m *testing.M) {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	testdataDir = filepath.Join(wd, "testdata")
	os.Exit(m.Run())
}

func fixture(name string) string { return filepath.Join(testdataDir, name) }

type result struct {
	stdout, stderr string
	code           int
}

// runIn executes tricorder with args as main does, with no TRICORDER_* variable
// set and dir as the working directory, and returns what it printed and its exit
// code.
func runIn(t *testing.T, dir string, args ...string) result {
	t.Helper()
	isolateConfig(t)
	t.Chdir(dir)
	return execIn(t, args...)
}

// execIn executes tricorder with args as main does, in the environment and working
// directory the test set.
func execIn(t *testing.T, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := newRootCmd()
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs(append(make([]string, 0, len(args)), args...)) // never nil: Cobra would read os.Args
	code := exitCode(execute(t.Context(), cmd))
	return result{stdout.String(), stderr.String(), code}
}

// runModule is runIn of tricorder module with args.
func runModule(t *testing.T, dir string, args ...string) result {
	t.Helper()
	return runIn(t, dir, append([]string{"module"}, args...)...)
}

// The one finding of the findings fixture: a.go line 3 is a directive that
// names an unknown rule. The valid names it lists are the registry's.
const (
	findingMessage = `directive names unknown rule "nosuchrule"; use one of: .* \(personal Go standards §8\.5\)`
	findingText    = `^a\.go:3:1: ignore: ` + findingMessage + ` \(tricorder-module\)\n$`
)

func matches(t *testing.T, what, got, pattern string) {
	t.Helper()
	if !regexp.MustCompile(pattern).MatchString(got) {
		t.Errorf("%s = %q, want it to match %s", what, got, pattern)
	}
}

// jsonOut is the --json report.
type jsonOut struct {
	Message  string `json:"message"`
	Findings []struct {
		Path    string `json:"path"`
		Line    int    `json:"line"`
		Column  int    `json:"column"`
		Rule    string `json:"rule"`
		Message string `json:"message"`
	} `json:"findings"`
}

func decode(t *testing.T, stdout string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(stdout), into); err != nil {
		t.Fatalf("stdout = %q, want one JSON document: %v", stdout, err)
	}
}

func TestFindingsPrintAndExitOne(t *testing.T) {
	res := runModule(t, fixture("findings"))
	matches(t, "stdout", res.stdout, findingText)
	if res.stderr != "" {
		t.Errorf("stderr = %q, want nothing: the findings are the report", res.stderr)
	}
	if res.code != 1 {
		t.Errorf("exit code = %d, want 1", res.code)
	}
}

func TestJSONFindings(t *testing.T) {
	for _, args := range [][]string{{"--json"}, {"--format", "json"}, {"--json", "--format", "json"}} {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			res := runModule(t, fixture("findings"), args...)
			var got jsonOut
			decode(t, res.stdout, &got)
			if got.Message != "1 findings" || len(got.Findings) != 1 {
				t.Fatalf("report = %+v, want message %q and one finding", got, "1 findings")
			}
			f := got.Findings[0]
			if f.Path != "a.go" || f.Line != 3 || f.Column != 1 || f.Rule != "ignore" {
				t.Errorf("finding at %s:%d:%d rule %q, want a.go:3:1 rule ignore", f.Path, f.Line, f.Column, f.Rule)
			}
			matches(t, "finding message", f.Message, `^`+findingMessage+`$`)
			matches(t, "stdout", res.stdout, `^\{\n  "message": "1 findings",\n  "findings": \[\n    \{\n`)
			if res.stderr != "" || res.code != 1 {
				t.Errorf("stderr = %q, exit code = %d, want nothing and 1", res.stderr, res.code)
			}
		})
	}
}

func TestCleanModuleExitsZero(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		stdout string
	}{
		{"text", nil, `^$`},
		{"json", []string{"--json"}, `^\{\n  "message": "0 findings",\n  "findings": \[\]\n\}\n$`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := runModule(t, fixture("clean"), tt.args...)
			matches(t, "stdout", res.stdout, tt.stdout)
			if res.stderr != "" || res.code != 0 {
				t.Errorf("stderr = %q, exit code = %d, want nothing and 0", res.stderr, res.code)
			}
		})
	}
}

func TestSARIFFindings(t *testing.T) {
	res := runModule(t, fixture("findings"), "--format", "sarif")
	var got struct {
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Name    string `json:"name"`
					Version string `json:"version"`
					Rules   []struct {
						ID string `json:"id"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID  string `json:"ruleId"`
				Message struct {
					Text string `json:"text"`
				} `json:"message"`
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct {
							URI string `json:"uri"`
						} `json:"artifactLocation"`
						Region struct {
							StartLine   int `json:"startLine"`
							StartColumn int `json:"startColumn"`
						} `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}
	decode(t, res.stdout, &got)
	if got.Version != "2.1.0" || len(got.Runs) != 1 {
		t.Fatalf("log version %q with %d runs, want 2.1.0 with one", got.Version, len(got.Runs))
	}
	r := got.Runs[0]
	if r.Tool.Driver.Name != "tricorder-module" || r.Tool.Driver.Version != currentVersion().Version {
		t.Errorf("driver = %q %q, want tricorder-module %q", r.Tool.Driver.Name, r.Tool.Driver.Version, currentVersion().Version)
	}
	ids := map[string]bool{}
	for _, rule := range r.Tool.Driver.Rules {
		ids[rule.ID] = true
	}
	want := []string{"ignore"}
	for _, rule := range modrules.All() {
		want = append(want, rule.Name)
	}
	for _, name := range want {
		if !ids[name] {
			t.Errorf("driver.rules lacks %q, got %v", name, ids)
		}
	}
	if len(r.Results) != 1 {
		t.Fatalf("results = %d, want 1", len(r.Results))
	}
	result := r.Results[0]
	loc := result.Locations[0].PhysicalLocation
	if result.RuleID != "ignore" || loc.ArtifactLocation.URI != "a.go" || loc.Region.StartLine != 3 || loc.Region.StartColumn != 1 {
		t.Errorf("result %q at %s:%d:%d, want ignore at a.go:3:1", result.RuleID, loc.ArtifactLocation.URI, loc.Region.StartLine, loc.Region.StartColumn)
	}
	matches(t, "result message", result.Message.Text, `^`+findingMessage+`$`)
	if res.stderr != "" || res.code != 1 {
		t.Errorf("stderr = %q, exit code = %d, want nothing and 1: SARIF exits 1 with findings too", res.stderr, res.code)
	}
}

// failure checks that res is one failure with the given exit code and a
// message matching pattern, printed once: as {"message": ...} on stdout in
// JSON mode, as "tricorder: ..." on stderr otherwise (D237).
func failure(t *testing.T, res result, code int, jsonMode bool, pattern string) {
	t.Helper()
	if res.code != code {
		t.Errorf("exit code = %d, want %d", res.code, code)
	}
	if jsonMode {
		if res.stderr != "" {
			t.Errorf("stderr = %q, want nothing in JSON mode", res.stderr)
		}
		matches(t, "stdout", res.stdout, `^\{\n  "message": ".*"\n\}\n$`)
		var got struct {
			Message string `json:"message"`
		}
		decode(t, res.stdout, &got)
		matches(t, "message", got.Message, `^`+pattern+`$`)
		return
	}
	if res.stdout != "" {
		t.Errorf("stdout = %q, want nothing in text mode", res.stdout)
	}
	matches(t, "stderr", res.stderr, `^tricorder: `+pattern+`\n$`)
}

func TestFailuresPrintOnceAndExitOne(t *testing.T) {
	tests := []struct {
		name    string
		dir     string
		pattern string
	}{
		{
			name:    "a_type_error",
			dir:     fixture("typeerr"),
			pattern: `.*typeerr/bad\.go:3:13: cannot use "s" \(untyped string constant\) as int value in variable declaration`,
		},
		{name: "a_directory_outside_any_module", dir: t.TempDir(), pattern: `not inside a Go module`},
	}
	for _, tt := range tests {
		for _, mode := range []struct {
			name string
			args []string
			json bool
		}{
			{"text", nil, false},
			{"json", []string{"--json"}, true},
			{"format_json", []string{"--format", "json"}, true},
			{"sarif", []string{"--format", "sarif"}, false},
		} {
			t.Run(tt.name+"/"+mode.name, func(t *testing.T) {
				failure(t, runModule(t, tt.dir, mode.args...), 1, mode.json, tt.pattern)
			})
		}
	}
}

func TestTagsReachTheLoad(t *testing.T) {
	// clean/broken.go has a type error behind the broken tag.
	failure(t, runModule(t, fixture("clean"), "--tags", "other,broken"), 1, false, `.*clean/broken\.go:5:13: cannot use "s" .*`)
	if res := runModule(t, fixture("clean")); res.code != 0 {
		t.Errorf("without the tag: exit code = %d, stderr %q, want 0", res.code, res.stderr)
	}
}

func TestUsageErrorsExitTwoBeforeLoading(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		json    bool
		pattern string
	}{
		{"an_argument", []string{"module", "foo"}, false, `unexpected argument "foo"; tricorder module takes no arguments`},
		{"no_completion_command", []string{"completion"}, false, `unexpected argument "completion"; tricorder takes no arguments`},
		{"an_argument_to_version", []string{"version", "foo"}, false, `unexpected argument "foo"; tricorder version takes no arguments`},
		{"an_argument_to_version_under_json", []string{"version", "--json", "foo"}, true, `unexpected argument "foo"; tricorder version takes no arguments`},
		{"an_unknown_flag", []string{"module", "--bogus"}, false, `unknown flag: --bogus`},
		{"a_flag_error_after_json", []string{"module", "--json", "--bogus"}, true, `unknown flag: --bogus`},
		// pflag stops at --bogus before it reaches --json: the documented limit of parse order.
		{"a_flag_error_before_json", []string{"module", "--bogus", "--json"}, false, `unknown flag: --bogus`},
		{"an_unknown_format", []string{"module", "--format", "xml"}, false, `unknown format "xml" \(from --format, TRICORDER_MODULE_FORMAT or module\.format\); use one of: text, json, sarif`},
		{"json_with_another_format", []string{"module", "--json", "--format", "text"}, true, `--json and --format text disagree; give one`},
		{"disabling_ignore", []string{"module", "--disable", "ignore"}, false, `unknown rule "ignore" in --disable; valid rules: .*`},
		{"an_unknown_rule", []string{"module", "--disable", "nosuchrule"}, false, `unknown rule "nosuchrule" in --disable; valid rules: .*`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Outside any module: a usage error that reached the load would exit 1.
			failure(t, runIn(t, t.TempDir(), tt.args...), 2, tt.json, tt.pattern)
		})
	}
}

func TestJSONWithTheSameFormatIsNotAUsageError(t *testing.T) {
	if res := runModule(t, fixture("clean"), "--json", "--format", "json"); res.code != 0 {
		t.Errorf("exit code = %d, stderr %q, want 0", res.code, res.stderr)
	}
}

// TestDisableAcceptsEveryRule runs once per registry rule, so a new rule is
// covered when it joins modrules.All().
func TestDisableAcceptsEveryRule(t *testing.T) {
	for _, r := range modrules.All() {
		t.Run(r.Name, func(t *testing.T) {
			if res := runModule(t, fixture("clean"), "--disable", r.Name); res.code != 0 || res.stderr != "" {
				t.Errorf("--disable %s: exit code = %d, stderr %q, want 0 and nothing", r.Name, res.code, res.stderr)
			}
		})
	}
}

func TestHelpMentionsTheIgnoreDirective(t *testing.T) {
	res := runModule(t, fixture("clean"), "--help")
	matches(t, "stdout", res.stdout, `//tricorder:ignore <rule> // <why>`)
	if res.code != 0 {
		t.Errorf("exit code = %d, want 0", res.code)
	}
}

func TestJSONFailureLeavesAngleBracketsAsWritten(t *testing.T) {
	res := runModule(t, t.TempDir(), "--json", "--format", "<x>&")
	if !strings.Contains(res.stdout, `unknown format \"<x>&\" (from --format`) {
		t.Errorf("stdout = %q, want <, > and & as written, not escaped", res.stdout)
	}
}

// TestDisableRemovesThatRulesFindings is the check an empty registry could not
// make: --disable reaches Report, so a disabled rule's findings are gone.
func TestDisableRemovesThatRulesFindings(t *testing.T) {
	// a.go:3 is an exported interface with one implementation.
	const finding = `^a\.go:3:6: singleimpl: exported interface Port has one implementation in the module, Adapter; use the concrete type and add the interface when a second implementation appears, unless other modules use it: removing it is a breaking change for modules that name it \(personal Go standards §12\) \(tricorder-module\)\n\ta\.go:5:6: implementation Adapter\n$`
	res := runModule(t, fixture("singleimpl"))
	matches(t, "stdout", res.stdout, finding)
	if res.stderr != "" || res.code != 1 {
		t.Errorf("stderr = %q, exit code = %d, want nothing and 1", res.stderr, res.code)
	}

	res = runModule(t, fixture("singleimpl"), "--disable", "singleimpl")
	if res.stdout != "" || res.stderr != "" || res.code != 0 {
		t.Errorf("--disable singleimpl: stdout = %q, stderr = %q, exit code = %d, want nothing and 0", res.stdout, res.stderr, res.code)
	}
}

// TestModuleJSONModeFromEnv: a format of json resolved from the environment puts
// a failure on stdout as JSON, as --json does.
func TestModuleJSONModeFromEnv(t *testing.T) {
	dir := isolateConfig(t)
	t.Setenv("TRICORDER_MODULE_FORMAT", "json")
	for name, text := range map[string]string{"go.mod": "module m\n\ngo 1.26.0\n", "bad.go": "package m\n\nfunc {\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	failure(t, execIn(t, "module"), 1, true, `(?s).*bad\.go:3:6: .*`)
}

// TestModuleJSONFallbackFromFlags: a config that does not resolve leaves the flags
// to decide JSON mode.
func TestModuleJSONFallbackFromFlags(t *testing.T) {
	writeConfig(t, isolateConfig(t), "module: [\n")
	failure(t, execIn(t, "module", "--json"), 1, true, `.*config\.yaml.*`)
}

// TestModuleJSONModeValidationError: a format of json from the environment puts a
// validation failure on stdout as JSON, exit 2.
func TestModuleJSONModeValidationError(t *testing.T) {
	isolateConfig(t)
	t.Setenv("TRICORDER_MODULE_FORMAT", "json")
	failure(t, execIn(t, "module", "--disable", "nosuchrule"), 2, true, `unknown rule "nosuchrule" in --disable; valid rules: .*`)
}
