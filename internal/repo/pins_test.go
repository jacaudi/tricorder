package repo

import (
	"encoding/json"
	"fmt"
	"go/version"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

// golangciVersion is the golangci-lint release the plugin builds into (design §4.4,
// amended by Phase 6 D250 and again by the tricorder-mcp design). The plugin must never
// require a newer version of any module than the host binary does, or it silently
// overrides the host's. A golangci-lint bump changes this constant, the two
// custom-gcl.yml files, README.md's Quick Start line, and the go.mod copy named by
// golangciGoMod, together.
const (
	golangciVersion = "v2.15.0"
	pluginImport    = "github.com/jacaudi/tricorder/plugin"
)

// golangciGoMod is golangci-lint golangciVersion's own go.mod, committed as testdata so
// TestGoModPins derives the limits from the real file instead of a hand-kept table. To
// refresh it after changing golangciVersion:
//
//	gh api -H 'Accept: application/vnd.github.raw' 'repos/golangci/golangci-lint/contents/go.mod?ref=<version>' > internal/repo/testdata/golangci-lint-<version>.go.mod
const golangciGoMod = "internal/repo/testdata/golangci-lint-" + golangciVersion + ".go.mod"

// exactPins are the modules go.mod must require at exactly golangci-lint's version: the
// plugin compiles against their API.
var exactPins = []string{
	"github.com/golangci/plugin-module-register",
	"github.com/spf13/cobra",
	"golang.org/x/tools",
}

// hostOverrides are the modules go.mod may require past golangci-lint's version, at
// exactly the given version. Owner ruling 2026-12-01: Viper v1.21 for go-standards §10.3
// in cmd/tricorder. golangci-lint v2.14.0, v2.15.0 and main require viper v1.12.0
// (golangci-lint#3205 bumped it to 1.13 on 2022-09-11; #3280 reports linter-settings keys
// lowercased under the newer Viper, and golangci-lint has stayed on 1.12.0). viper
// v1.21.0 forces spf13/cast v1.10.0 and subosito/gotenv v1.6.0 past golangci-lint's too.
// The effect on consumers' custom-gcl was measured before merge (see the PR) and showed
// no change.
var hostOverrides = map[string]string{
	"github.com/spf13/viper":     "v1.21.0",
	"github.com/spf13/cast":      "v1.10.0",
	"github.com/subosito/gotenv": "v1.6.0",
}

func TestGolangciVersionPinned(t *testing.T) {
	want := regexp.MustCompile(`(?m)^version: ` + regexp.QuoteMeta(golangciVersion) + `$`)
	for _, path := range []string{".custom-gcl.yml", "docs/examples/custom-gcl.yml"} {
		if !want.MatchString(readFile(t, path)) {
			t.Errorf("%s does not pin golangci-lint %s", path, golangciVersion)
		}
	}
}

// installStep is the part of a workflow or composite-action step TestExampleInstallerPinned and
// TestRenovateMovesToolDigests read.
type installStep struct {
	Name string `yaml:"name"`
	Env  struct {
		VERSION string `yaml:"VERSION"`
		SHA256  string `yaml:"SHA256"`
	} `yaml:"env"`
}

// TestExampleInstallerPinned holds the example workflow's golangci-lint installer to the
// setup action's. Renovate moves both in one go-toolchain PR: the example carries the same
// `# renovate:` annotation, and .github/renovate.json disables every docs/examples update
// except this one by package rule, not ignorePaths, which no rule can undo for one file
// (#44, #168). This is the golangci-lint CLI that runs `golangci-lint custom`, not
// golangciVersion, the release the plugin builds into (the version: in custom-gcl.yml).
func TestExampleInstallerPinned(t *testing.T) {
	const source, example = ".github/actions/setup/action.yml", "docs/examples/github-actions.yml"
	const config = ".github/renovate.json"
	var renovate struct {
		IgnorePaths []string `json:"ignorePaths"`
	}
	if err := json.Unmarshal([]byte(readFile(t, config)), &renovate); err != nil {
		t.Fatalf("%s: %v", config, err)
	}
	for _, p := range renovate.IgnorePaths {
		if strings.Contains(p, "examples") {
			t.Errorf("%s: ignorePaths entry %q hides %s from Renovate; disable docs/examples updates by package rule instead", config, p, example)
		}
	}
	var action struct {
		Runs struct {
			Steps []installStep `yaml:"steps"`
		} `yaml:"runs"`
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []installStep `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal([]byte(readFile(t, source)), &action); err != nil {
		t.Fatalf("%s: %v", source, err)
	}
	if err := yaml.Unmarshal([]byte(readFile(t, example)), &workflow); err != nil {
		t.Fatalf("%s: %v", example, err)
	}
	var steps []installStep
	for _, name := range slices.Sorted(maps.Keys(workflow.Jobs)) {
		steps = append(steps, workflow.Jobs[name].Steps...)
	}
	want, got := installerPin(t, source, action.Runs.Steps), installerPin(t, example, steps)
	if want != "" && got != "" && got != want {
		t.Errorf("%s installs golangci-lint %s, %s installs %s; keep them equal", example, got, source, want)
	}
	wantGroups := map[string]string{"datasource": "github-releases", "depName": "golangci/golangci-lint", "currentValue": got}
	var captured []map[string]string
	for _, g := range renovateCaptures(t, readFile(t, example)) {
		if g["depName"] == wantGroups["depName"] {
			captured = append(captured, g)
		}
	}
	if len(captured) != 1 || !maps.Equal(captured[0], wantGroups) {
		t.Errorf("%s: Renovate captures golangci-lint as %v; want once, as %v (annotate its VERSION as the setup action does)", example, captured, wantGroups)
	}
}

// installerPin returns the env.VERSION of the step named "Install golangci-lint", or reports
// it missing from path and returns "".
func installerPin(t *testing.T, path string, steps []installStep) string {
	t.Helper()
	for _, s := range steps {
		if s.Name == "Install golangci-lint" && s.Env.VERSION != "" {
			return s.Env.VERSION
		}
	}
	t.Errorf("%s: no env.VERSION in an Install golangci-lint step", path)
	return ""
}

func TestConsumerTemplateImportsPlugin(t *testing.T) {
	want := regexp.MustCompile(`(?m)^\s+import: ` + regexp.QuoteMeta(pluginImport) + `$`)
	if !want.MatchString(readFile(t, "docs/examples/custom-gcl.yml")) {
		t.Errorf("docs/examples/custom-gcl.yml does not import %s", pluginImport)
	}
}

// TestConsumerPluginPinAnnotated holds the release-please contract (commit 3de1ea4):
// its generic updater rewrites the semver on every line that carries the
// x-release-please-version marker, so the marker sits on the plugin's indented version:
// line and nowhere else. The top-level version: is the golangci-lint pin, which
// release-please must not touch.
func TestConsumerPluginPinAnnotated(t *testing.T) {
	text := readFile(t, "docs/examples/custom-gcl.yml")
	want := regexp.MustCompile(`(?m)^ +version: v\d+\.\d+\.\d+ # x-release-please-version$`)
	if n := strings.Count(text, "x-release-please"); n != 1 || !want.MatchString(text) {
		t.Errorf("docs/examples/custom-gcl.yml has %d x-release-please markers, want exactly one, on the plugin's version: line (%s)", n, want)
	}
}

// TestSkillVersionsFollowRelease holds the same contract for the metadata.version of the
// skills we write (#1): one marker, on that line, at the release in
// .github/.release-please-manifest.json, and the file in extra-files so release-please bumps it.
func TestSkillVersionsFollowRelease(t *testing.T) {
	release, extraFiles := releasePlease(t)
	want := regexp.MustCompile(`(?m)^  version: "(\d+\.\d+\.\d+)" # x-release-please-version$`)
	for _, skill := range []string{"tricorder-lint", "go-standards"} {
		path := "internal/skills/" + skill + "/SKILL.md"
		text := readFile(t, path)
		m := want.FindStringSubmatch(text)
		switch n := strings.Count(text, "x-release-please"); {
		case n != 1 || m == nil:
			t.Errorf("%s has %d x-release-please markers, want exactly one, on its metadata version: line (%s)", path, n, want)
		case m[1] != release:
			t.Errorf("%s metadata.version = %s, want the release %s from .github/.release-please-manifest.json", path, m[1], release)
		}
		if !slices.Contains(extraFiles, extraFile{"generic", path}) {
			t.Errorf(".github/release-please-config.json extra-files lacks %s; add it so release-please bumps its version", path)
		}
	}
}

// TestChartVersionFollowsRelease holds the same contract for the Helm chart: exactly two
// markers, on version: and appVersion:, both at the release, and the file in extra-files.
func TestChartVersionFollowsRelease(t *testing.T) {
	const path = "chart/Chart.yaml"
	release, extraFiles := releasePlease(t)
	text := readFile(t, path)
	if n := strings.Count(text, "x-release-please"); n != 2 {
		t.Errorf("%s has %d x-release-please markers, want exactly two, on version: and appVersion:", path, n)
	}
	for _, want := range []*regexp.Regexp{
		regexp.MustCompile(`(?m)^version: (\d+\.\d+\.\d+) # x-release-please-version$`),
		regexp.MustCompile(`(?m)^appVersion: "(\d+\.\d+\.\d+)" # x-release-please-version$`),
	} {
		switch m := want.FindStringSubmatch(text); {
		case m == nil:
			t.Errorf("%s has no line matching %s", path, want)
		case m[1] != release:
			t.Errorf("%s: %s, want the release %s from .github/.release-please-manifest.json", path, m[0], release)
		}
	}
	if !slices.Contains(extraFiles, extraFile{"generic", path}) {
		t.Errorf(".github/release-please-config.json extra-files lacks %s; add it so release-please bumps its version", path)
	}
}

type extraFile struct {
	Type string `json:"type"`
	Path string `json:"path"`
}

// releasePlease returns the release in .github/.release-please-manifest.json and the root
// package's extra-files from .github/release-please-config.json.
func releasePlease(t *testing.T) (string, []extraFile) {
	t.Helper()
	var manifest map[string]string
	if err := json.Unmarshal([]byte(readFile(t, ".github/.release-please-manifest.json")), &manifest); err != nil {
		t.Fatalf("parse .github/.release-please-manifest.json: %v", err)
	}
	var config struct {
		Packages map[string]struct {
			ExtraFiles []extraFile `json:"extra-files"`
		} `json:"packages"`
	}
	if err := json.Unmarshal([]byte(readFile(t, ".github/release-please-config.json")), &config); err != nil {
		t.Fatalf("parse .github/release-please-config.json: %v", err)
	}
	return manifest["."], config.Packages["."].ExtraFiles
}

// TestReadmePinsAnnotated holds the same contract for README.md: every tricorder
// release pin, any vX.Y.Z but golangciVersion, sits on a line release-please's generic
// updater rewrites (an inline x-release-please-version marker, or inside an
// x-release-please-start-version block, its end line included), alone on that line,
// since the updater replaces only a line's first semver; golangciVersion sits on no such line.
func TestReadmePinsAnnotated(t *testing.T) {
	semverRE := regexp.MustCompile(`v\d+\.\d+\.\d+`)
	inBlock := false
	for i, line := range strings.Split(readFile(t, "README.md"), "\n") {
		if strings.Contains(line, "x-release-please-start-version") {
			inBlock = true
			continue
		}
		updated := inBlock || strings.Contains(line, "x-release-please-version")
		if strings.Contains(line, "x-release-please-end") {
			inBlock = false
		}
		pins := semverRE.FindAllString(line, -1)
		for _, pin := range pins {
			switch {
			case pin == golangciVersion && updated:
				t.Errorf("README.md:%d: golangci-lint %s is inside a release-please marker", i+1, pin)
			case pin != golangciVersion && !updated:
				t.Errorf("README.md:%d: pin %s carries no release-please marker", i+1, pin)
			}
		}
		if updated && len(pins) > 1 {
			t.Errorf("README.md:%d: %d semvers on one marked line; release-please rewrites only the first", i+1, len(pins))
		}
	}
}

// tricorderPinREs match a tricorder release pin in any file: a Go module or image ref
// at vX.Y.Z, the chart's --version before or after its OCI URL, and the release tag
// git rev-parse resolves to its commit. filePinREs add a file's own form. Each captures
// the pin's X.Y.Z. Third-party versions match none.
var (
	tricorderPinREs = []*regexp.Regexp{
		regexp.MustCompile(`github\.com/jacaudi/tricorder(?:/[A-Za-z0-9_/.-]*)?@v(\d+\.\d+\.\d+)`),
		regexp.MustCompile(`ghcr\.io/jacaudi/tricorder:v(\d+\.\d+\.\d+)`),
		regexp.MustCompile(`oci://ghcr\.io/jacaudi/charts/tricorder .*--version (\d+\.\d+\.\d+)|--version (\d+\.\d+\.\d+) .*oci://ghcr\.io/jacaudi/charts/tricorder`),
		regexp.MustCompile(`rev-parse (?:--verify )?['"]?v(\d+\.\d+\.\d+)`),
	}
	filePinREs = map[string]*regexp.Regexp{
		"docs/examples/custom-gcl.yml": regexp.MustCompile(`^ +version: v(\d+\.\d+\.\d+)`),
		"docs/examples/flux.yaml":      regexp.MustCompile(`^ +tag: "?(\d+\.\d+\.\d+)"?`),
	}
	firstSemverRE = regexp.MustCompile(`\d+\.\d+\.\d+`)
)

// tricorderPins returns how many lines of text, the file at path, hold a tricorder
// pin, and the 1-based numbers of those release-please's generic updater would not
// rewrite correctly: no inline x-release-please-version marker and outside every
// x-release-please-start-version block (its end line counts as inside), or marked
// with another semver before the pin, since the updater rewrites only a line's first.
func tricorderPins(path, text string) (pins int, bad []int) {
	inBlock := false
	for i, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "x-release-please-start-version") {
			inBlock = true
			continue
		}
		updated := inBlock || strings.Contains(line, "x-release-please-version")
		if strings.Contains(line, "x-release-please-end") {
			inBlock = false
		}
		res := tricorderPinREs
		if own, ok := filePinREs[path]; ok {
			res = append(slices.Clip(res), own)
		}
		var starts []int // where each pin's X.Y.Z starts
		for _, re := range res {
			if m := re.FindStringSubmatchIndex(line); m != nil {
				for g := 2; g < len(m); g += 2 {
					if m[g] >= 0 {
						starts = append(starts, m[g])
					}
				}
			}
		}
		if starts == nil {
			continue
		}
		pins++
		if !updated || !slices.Contains(starts, firstSemverRE.FindStringIndex(line)[0]) {
			bad = append(bad, i+1)
		}
	}
	return pins, bad
}

// TestTricorderPinsAnnotated holds the release-please contract for every page and
// example a user copies a pin from: each tricorder pin sits on a line the generic
// updater rewrites, and each file holding one is in extra-files. The cases prove
// tricorderPins; the repo subtest applies it.
func TestTricorderPinsAnnotated(t *testing.T) {
	tests := []struct {
		name       string
		path, text string
		wantPins   int
		wantBad    []int
	}{
		{"no-pin", "README.md", "golangci-lint v2.14.0\nactions/checkout@v7.0.1\n", 0, nil},
		{"inline-marker", "README.md", "go run github.com/jacaudi/tricorder/cmd/tricorder@v0.7.0 module # x-release-please-version\n", 1, nil},
		{"in-block", "README.md", "<!-- x-release-please-start-version -->\ndocker run ghcr.io/jacaudi/tricorder:v0.7.0 mcp\n<!-- x-release-please-end -->\n", 1, nil},
		{"unmarked-module-pin", "README.md", "x\ngo install github.com/jacaudi/tricorder/cmd/tricorder@v0.7.0\n", 1, []int{2}},
		{"unmarked-image-pin", "docs/deployment.md", "image: ghcr.io/jacaudi/tricorder:v0.7.0\n", 1, []int{1}},
		{"unmarked-chart-pin", "docs/deployment.md", "helm install t oci://ghcr.io/jacaudi/charts/tricorder --version 0.7.0\n", 1, []int{1}},
		{"after-the-block", "README.md", "<!-- x-release-please-start-version -->\n<!-- x-release-please-end -->\ngithub.com/jacaudi/tricorder@v0.7.0\n", 1, []int{3}},
		{"unmarked-plugin-version", "docs/examples/custom-gcl.yml", "version: v2.14.0\nplugins:\n  - module: github.com/jacaudi/tricorder\n    version: v0.7.0\n", 1, []int{4}},
		{"marked-flux-tag", "docs/examples/flux.yaml", "  ref:\n    tag: \"0.7.0\" # x-release-please-version\n", 1, nil},
		{"unmarked-flux-tag", "docs/examples/flux.yaml", "  ref:\n    tag: 0.7.0\n", 1, []int{2}},
		{"flux-tag-elsewhere", "docs/examples/helm-values.yaml", "  tag: 0.7.0\n", 0, nil},
		{"semver-before-the-pin-in-a-block", "docs/deployment.md", "<!-- x-release-please-start-version -->\ndocker run -e TRICORDER_MCP_ADDR=0.0.0.0:8080 ghcr.io/jacaudi/tricorder:v0.7.0 mcp\n<!-- x-release-please-end -->\n", 1, []int{2}},
		{"semver-before-the-pin-marked", "docs/deployment.md", "x 1.2.3 github.com/jacaudi/tricorder@v0.7.0 # x-release-please-version\n", 1, []int{1}},
		{"chart-flag-before-the-url", "docs/deployment.md", "helm install t --version 0.7.0 oci://ghcr.io/jacaudi/charts/tricorder\n", 1, []int{1}},
		{"chart-flag-before-the-url-marked", "docs/deployment.md", "helm install t --version 0.7.0 oci://ghcr.io/jacaudi/charts/tricorder # x-release-please-version\n", 1, nil},
		{"unmarked-tag-commit", "docs/deployment.md", "commit=$(git rev-parse 'v0.7.0^{commit}')\n", 1, []int{1}},
		{"unmarked-tag-commit-verify", "docs/deployment.md", "commit=$(git rev-parse --verify 'v0.7.0^{commit}')\n", 1, []int{1}},
		{"unmarked-tag-commit-double-quoted", "docs/deployment.md", "commit=$(git rev-parse \"v0.7.0^{commit}\")\n", 1, []int{1}},
		{"tag-commit-in-block", "docs/deployment.md", "<!-- x-release-please-start-version -->\n```bash\ncommit=$(git rev-parse 'v0.7.0^{commit}')\n```\n<!-- x-release-please-end -->\n", 1, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pins, bad := tricorderPins(tt.path, tt.text)
			if pins != tt.wantPins || !slices.Equal(bad, tt.wantBad) {
				t.Errorf("tricorderPins = %d, %v, want %d, %v", pins, bad, tt.wantPins, tt.wantBad)
			}
		})
	}
	t.Run("repo", func(t *testing.T) {
		_, extraFiles := releasePlease(t)
		paths := []string{"README.md", "docs/usage.md", "docs/mcp-server.md", "docs/deployment.md"}
		examples, err := os.ReadDir(repoPath(t, "docs/examples"))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range examples {
			paths = append(paths, "docs/examples/"+e.Name())
		}
		for _, path := range paths {
			pins, bad := tricorderPins(path, readFile(t, path))
			for _, line := range bad {
				t.Errorf("%s:%d: tricorder pin carries no release-please marker, or another semver precedes it on its marked line", path, line)
			}
			if pins > 0 && !slices.Contains(extraFiles, extraFile{"generic", path}) {
				t.Errorf(".github/release-please-config.json extra-files lacks %s, which holds %d tricorder pins", path, pins)
			}
		}
	})
}

// parseGoMod parses a go.mod, failing the test if it does not.
func parseGoMod(t *testing.T, name, text string) *modfile.File {
	t.Helper()
	f, err := modfile.Parse(name, []byte(text), nil)
	if err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	return f
}

// checkPins reports every way ours breaks the invariant behind design §4.4 against
// theirs, golangci-lint's go.mod: a plugin's dependency versions silently override the
// host binary's in the custom build, so no require of ours, direct or indirect, may be
// newer than the one theirs holds, and our go directive may not be newer than theirs.
// A module theirs lacks is exempt: the build adds it without overriding anything. A
// require at exactly its overrides version is allowed past theirs; an override ours
// does not require at exactly that version is stale, and one for a module theirs lacks
// or requires at or above that version is redundant. It also reports each exactPins
// module that is not required at theirs' version.
func checkPins(ours, theirs *modfile.File, overrides map[string]string) []string {
	limits := map[string]string{}
	for _, r := range theirs.Require {
		limits[r.Mod.Path] = r.Mod.Version
	}
	var problems []string
	if ours.Go != nil && theirs.Go != nil && version.Compare("go"+ours.Go.Version, "go"+theirs.Go.Version) > 0 {
		problems = append(problems, fmt.Sprintf("go directive %s is newer than golangci-lint's %s", ours.Go.Version, theirs.Go.Version))
	}
	for _, r := range ours.Require {
		if limit, shared := limits[r.Mod.Path]; shared && semver.Compare(r.Mod.Version, limit) > 0 && overrides[r.Mod.Path] != r.Mod.Version {
			problems = append(problems, fmt.Sprintf("requires %s %s, newer than golangci-lint's %s: the custom build would override the host's version", r.Mod.Path, r.Mod.Version, limit))
		}
	}
	for _, path := range slices.Sorted(maps.Keys(overrides)) {
		if !slices.ContainsFunc(ours.Require, func(r *modfile.Require) bool { return r.Mod.Path == path && r.Mod.Version == overrides[path] }) {
			problems = append(problems, fmt.Sprintf("stale override %s %s: go.mod does not require it at that version", path, overrides[path]))
		}
		switch limit, shared := limits[path]; {
		case !shared:
			problems = append(problems, fmt.Sprintf("redundant override %s %s: golangci-lint does not require it", path, overrides[path]))
		case semver.Compare(limit, overrides[path]) >= 0:
			problems = append(problems, fmt.Sprintf("redundant override %s %s: golangci-lint already requires %s", path, overrides[path], limit))
		}
	}
	for _, path := range exactPins {
		got := ""
		for _, r := range ours.Require {
			if r.Mod.Path == path {
				got = r.Mod.Version
			}
		}
		if got != limits[path] {
			problems = append(problems, fmt.Sprintf("requires %s %q, want exactly golangci-lint's %q", path, got, limits[path]))
		}
	}
	return problems
}

func TestCheckPins(t *testing.T) {
	const theirs = "module host\n\ngo 1.26.0\n\nrequire (\n\tgithub.com/mgechev/revive v1.17.0\n\tgolang.org/x/tools v0.50.0\n\tgithub.com/spf13/cobra v1.10.2\n\tgithub.com/golangci/plugin-module-register v0.1.2\n\tgithub.com/spf13/viper v1.12.0\n)\n"
	const base = "\trequire golang.org/x/tools v0.50.0\n\trequire github.com/spf13/cobra v1.10.2\n\trequire github.com/golangci/plugin-module-register v0.1.2\n"
	tests := []struct {
		name      string
		ours      string
		overrides map[string]string
		want      []string // a substring of each problem, in order
	}{
		{"matching", "module m\n\ngo 1.26.0\n" + base, nil, nil},
		{"module_absent_upstream", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/new/dep v1.9.9\n", nil, nil},
		{"older_than_upstream", "module m\n\ngo 1.25.0\n" + base + "\trequire github.com/mgechev/revive v1.16.0 // indirect\n", nil, nil},
		{"indirect_newer_than_upstream", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/mgechev/revive v1.17.1 // indirect\n", nil, []string{"github.com/mgechev/revive v1.17.1"}},
		{"prerelease_newer_than_upstream", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/mgechev/revive v1.18.0-rc.1\n", nil, []string{"github.com/mgechev/revive v1.18.0-rc.1"}},
		{"newer_go_directive", "module m\n\ngo 1.26.1\n" + base, nil, []string{"go directive 1.26.1"}},
		{"exact_pin_older", "module m\n\ngo 1.26.0\n\trequire golang.org/x/tools v0.49.0\n\trequire github.com/spf13/cobra v1.10.2\n\trequire github.com/golangci/plugin-module-register v0.1.2\n", nil, []string{"golang.org/x/tools"}},
		{"exact_pin_missing", "module m\n\ngo 1.26.0\n\trequire github.com/spf13/cobra v1.10.2\n\trequire github.com/golangci/plugin-module-register v0.1.2\n", nil, []string{"golang.org/x/tools"}},
		{"override_exact", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/spf13/viper v1.21.0\n", map[string]string{"github.com/spf13/viper": "v1.21.0"}, nil},
		{"override_other_version", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/spf13/viper v1.20.0\n", map[string]string{"github.com/spf13/viper": "v1.21.0"}, []string{"github.com/spf13/viper v1.20.0", "stale override github.com/spf13/viper v1.21.0"}},
		{"override_unused", "module m\n\ngo 1.26.0\n" + base, map[string]string{"github.com/spf13/viper": "v1.21.0"}, []string{"stale override github.com/spf13/viper v1.21.0"}},
		{"override_caught_up", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/mgechev/revive v1.17.0\n", map[string]string{"github.com/mgechev/revive": "v1.17.0"}, []string{"redundant override github.com/mgechev/revive v1.17.0: golangci-lint already requires v1.17.0"}},
		{"override_absent_upstream", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/new/dep v1.9.9\n", map[string]string{"github.com/new/dep": "v1.9.9"}, []string{"redundant override github.com/new/dep v1.9.9: golangci-lint does not require it"}},
		{"override_overtaken", "module m\n\ngo 1.26.0\n" + base + "\trequire github.com/mgechev/revive v1.16.0\n", map[string]string{"github.com/mgechev/revive": "v1.16.0"}, []string{"redundant override github.com/mgechev/revive v1.16.0: golangci-lint already requires v1.17.0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkPins(parseGoMod(t, "ours", tt.ours), parseGoMod(t, "theirs", theirs), tt.overrides)
			if len(got) != len(tt.want) {
				t.Fatalf("checkPins = %q, want %d problems containing %q", got, len(tt.want), tt.want)
			}
			for i, want := range tt.want {
				if !strings.Contains(got[i], want) {
					t.Errorf("problem %d = %q, want one containing %q", i, got[i], want)
				}
			}
		})
	}
}

// TestGoModPins holds the invariant behind design §4.4 against the real go.mod of
// golangci-lint golangciVersion: checkPins reports nothing. The limits come from the
// committed copy of that file, so a module golangci-lint requires cannot be missed.
func TestGoModPins(t *testing.T) {
	ours := parseGoMod(t, "go.mod", readFile(t, "go.mod"))
	theirs := parseGoMod(t, golangciGoMod, readFile(t, golangciGoMod))
	if got, want := theirs.Module.Mod.Path, "github.com/golangci/golangci-lint/v2"; got != want {
		t.Fatalf("%s declares module %s, want %s", golangciGoMod, got, want)
	}
	if problems := checkPins(ours, theirs, hostOverrides); len(problems) > 0 {
		t.Errorf("go.mod breaks the golangci-lint %s pins:\n%s", golangciVersion, strings.Join(problems, "\n"))
	}
}

// TestRenovateSkipsCappedModules holds .github/renovate.json to TestGoModPins: every module
// go.mod requires directly that golangci-lint's go.mod also requires is capped at
// golangci-lint's version, so a Renovate update past that version fails that test (#72).
// Renovate must leave each one alone; they move by hand with a golangci-lint bump. Indirect
// requires are left out: Renovate's gomod manager does not update them by default
// (https://docs.renovatebot.com/modules/manager/gomod/). A vulnerability fix is the exception:
// Renovate opens a security PR for a vulnerable indirect require too, unless the enabled-false
// rule lists it, and when that require is capped a fix past golangci-lint's version fails
// TestGoModPins until the golangci-lint bump.
func TestRenovateSkipsCappedModules(t *testing.T) {
	const config = ".github/renovate.json"
	disabled, err := renovateDisabled([]byte(readFile(t, config)))
	if err != nil {
		t.Fatalf("%s: %v", config, err)
	}
	theirs := parseGoMod(t, golangciGoMod, readFile(t, golangciGoMod))
	capped := map[string]bool{}
	for _, r := range theirs.Require {
		capped[r.Mod.Path] = true
	}
	for _, r := range parseGoMod(t, "go.mod", readFile(t, "go.mod")).Require {
		if !r.Indirect && capped[r.Mod.Path] && !disabled[r.Mod.Path] {
			t.Errorf("%s: add %s to matchPackageNames of the enabled-false rule for the golangci-lint pins: go.mod requires it and TestGoModPins caps it at golangci-lint %s's version", config, r.Mod.Path, golangciVersion)
		}
	}
}

// renovateDisabled returns the package names Renovate never updates under config: those a
// package rule with enabled false lists in matchPackageNames, unless another match* key or a
// "!" entry narrows that rule, or a later rule listing the name sets enabled true (Renovate
// applies package rules in order). Names compare as exact strings, so a glob or regex entry
// disables nothing here.
func renovateDisabled(config []byte) (map[string]bool, error) {
	var renovate struct {
		PackageRules []map[string]json.RawMessage `json:"packageRules"`
	}
	if err := json.Unmarshal(config, &renovate); err != nil {
		return nil, err
	}
	disabled := map[string]bool{}
	for _, rule := range renovate.PackageRules {
		var names []string
		if json.Unmarshal(rule["matchPackageNames"], &names) != nil {
			continue
		}
		switch string(rule["enabled"]) {
		case "true":
			for _, name := range names {
				delete(disabled, name)
			}
		case "false":
			if renovateRuleNarrowed(rule, names) {
				continue
			}
			for _, name := range names {
				disabled[name] = true
			}
		}
	}
	return disabled, nil
}

// renovateRuleNarrowed reports whether a rule matches less than every update of the names it
// lists: another match* key adds a condition, and a "!" entry excludes names.
func renovateRuleNarrowed(rule map[string]json.RawMessage, names []string) bool {
	for key := range rule {
		if strings.HasPrefix(key, "match") && key != "matchPackageNames" {
			return true
		}
	}
	return slices.ContainsFunc(names, func(name string) bool { return strings.HasPrefix(name, "!") })
}

func TestRenovateDisabled(t *testing.T) {
	tests := []struct {
		name, config string
		want         map[string]bool
	}{
		{"plain", `{"packageRules":[{"matchPackageNames":["a","b"],"enabled":false}]}`, map[string]bool{"a": true, "b": true}},
		{"narrowed", `{"packageRules":[{"matchManagers":["bun"],"matchPackageNames":["a"],"enabled":false}]}`, map[string]bool{}},
		{"negated_entry", `{"packageRules":[{"matchPackageNames":["a","!b"],"enabled":false}]}`, map[string]bool{}},
		{"enabled_true", `{"packageRules":[{"matchPackageNames":["a"],"enabled":true}]}`, map[string]bool{}},
		{"no_enabled", `{"packageRules":[{"matchPackageNames":["a"],"automerge":true}]}`, map[string]bool{}},
		{"no_package_names", `{"packageRules":[{"matchDepNames":["a"],"enabled":false}]}`, map[string]bool{}},
		{"re_enabled_later", `{"packageRules":[{"matchPackageNames":["a","b"],"enabled":false},{"matchUpdateTypes":["patch"],"matchPackageNames":["a"],"enabled":true}]}`, map[string]bool{"b": true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := renovateDisabled([]byte(tt.config))
			if err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(got, tt.want) {
				t.Errorf("renovateDisabled = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestRenovateScopesCommitSubjects holds .github/renovate.json to jacaudi's type(scope): subject
// rule (#112), which scripts/commits enforces, so Renovate writes deps(<manager>): subjects.
// Renovate builds type(scope) only when commitMessagePrefix is empty, and it must be set to ""
// to override the shared preset's deps(renovate):. config:recommended sets chore or fix per
// package, and package rules beat the top-level semanticCommitType, so a rule for every package
// keeps deps. The semantic path lowercases the subject unless commitMessageLowerCase is never.
// semanticCommits is "enabled" by the shared preset: if renovate.json sets anything else, or a
// package rule sets its own commitMessagePrefix, Renovate writes unscoped subjects again.
// The custom regex manager's updates are scoped by datasource instead (jacaudi, #112): its name says
// how Renovate found a pin, not what it is.
func TestRenovateScopesCommitSubjects(t *testing.T) {
	const config = ".github/renovate.json"
	var renovate struct {
		CommitMessagePrefix    *string `json:"commitMessagePrefix"`
		SemanticCommits        string  `json:"semanticCommits"`
		SemanticCommitScope    string  `json:"semanticCommitScope"`
		CommitMessageLowerCase string  `json:"commitMessageLowerCase"`
		PackageRules           []struct {
			MatchPackageNames   []string `json:"matchPackageNames"`
			SemanticCommitType  string   `json:"semanticCommitType"`
			CommitMessagePrefix string   `json:"commitMessagePrefix"`
			MatchManagers       []string `json:"matchManagers"`
			SemanticCommitScope string   `json:"semanticCommitScope"`
		} `json:"packageRules"`
	}
	if err := json.Unmarshal([]byte(readFile(t, config)), &renovate); err != nil {
		t.Fatalf("%s: %v", config, err)
	}
	if p := renovate.CommitMessagePrefix; p == nil || *p != "" {
		t.Errorf(`%s: commitMessagePrefix must be "", or Renovate writes no type(scope) subject`, config)
	}
	if s := renovate.SemanticCommits; s != "" && s != "enabled" {
		t.Errorf(`%s: semanticCommits is %q; leave it to the preset or set "enabled", or Renovate writes no type(scope) subject`, config, s)
	}
	if renovate.SemanticCommitScope == "" {
		t.Errorf("%s: semanticCommitScope is empty, so Renovate's subjects have no scope", config)
	}
	if renovate.CommitMessageLowerCase != "never" {
		t.Errorf(`%s: commitMessageLowerCase must be "never", so module paths keep their case`, config)
	}
	deps, regex := false, false
	for _, r := range renovate.PackageRules {
		deps = deps || slices.Equal(r.MatchPackageNames, []string{"*"}) && r.SemanticCommitType == "deps"
		regex = regex || slices.Equal(r.MatchManagers, []string{"custom.regex"}) && r.SemanticCommitScope == "{{{datasource}}}"
		if r.CommitMessagePrefix != "" {
			t.Errorf(`%s: a package rule sets commitMessagePrefix %q, so its updates get no type(scope) subject`, config, r.CommitMessagePrefix)
		}
	}
	if !deps {
		t.Errorf(`%s: no package rule with matchPackageNames ["*"] sets semanticCommitType "deps", so config:recommended's chore and fix win`, config)
	}
	if !regex {
		t.Errorf(`%s: no package rule with matchManagers ["custom.regex"] sets semanticCommitScope "{{{datasource}}}", so regex-manager updates read deps(regex):`, config)
	}
}

// TestRenovateAutomergesGoSecurityPatches holds .github/renovate.json to jacaudi's ruling of
// 2026-12-14: a Go toolchain patch that fixes a vulnerability automerges once CI passes, and every
// other vulnerability fix waits for review. A new stdlib advisory fails govulncheck on every PR
// until the fix lands (Dec 11-14: six runs, until #175 merged). Renovate applies vulnerabilityAlerts
// as force, after every package rule (lib/workers/repository/process/vulnerabilities.ts and
// init/vulnerability.ts, 45.32.5), so an automerge key there would beat both rules below; and
// without the first rule the automerge preset's patch rule would automerge every patch-level fix.
func TestRenovateAutomergesGoSecurityPatches(t *testing.T) {
	const config, vuln = ".github/renovate.json", "isVulnerabilityAlert = true"
	var renovate struct {
		VulnerabilityAlerts map[string]json.RawMessage `json:"vulnerabilityAlerts"`
		PackageRules        []struct {
			MatchJsonata     []string `json:"matchJsonata"`
			MatchDepNames    []string `json:"matchDepNames"`
			MatchUpdateTypes []string `json:"matchUpdateTypes"`
			Automerge        *bool    `json:"automerge"`
		} `json:"packageRules"`
	}
	if err := json.Unmarshal([]byte(readFile(t, config)), &renovate); err != nil {
		t.Fatalf("%s: %v", config, err)
	}
	if _, ok := renovate.VulnerabilityAlerts["automerge"]; ok {
		t.Errorf("%s: vulnerabilityAlerts sets automerge, which Renovate forces over every package rule; set it by package rule", config)
	}
	hold, goPatch := -1, -1
	for i, r := range renovate.PackageRules {
		if !slices.Equal(r.MatchJsonata, []string{vuln}) || r.Automerge == nil {
			continue
		}
		switch {
		case !*r.Automerge && r.MatchDepNames == nil && r.MatchUpdateTypes == nil:
			hold = i
		case *r.Automerge && slices.Equal(r.MatchDepNames, []string{"go"}) && slices.Equal(r.MatchUpdateTypes, []string{"patch"}):
			goPatch = i
		default:
			t.Errorf("%s: package rule %d sets automerge on vulnerability fixes beyond the ruling", config, i)
		}
	}
	if hold < 0 || goPatch < hold {
		t.Errorf(`%s: got the vulnerability hold rule at %d and the Go patch rule at %d; want a rule matching %q with automerge false, then a later one adding matchDepNames ["go"] and matchUpdateTypes ["patch"] with automerge true`, config, hold, goPatch, vuln)
	}
}

// TestRenovateMovesToolDigests holds each SHA256 pin in the setup action to .github/renovate.json
// (#129): a custom manager's matchString captures it as the currentDigest of the VERSION beside
// it, under datasource github-release-attachments, so a Renovate bump moves both in one commit.
// That datasource's getDigest fetches releases/tags/<currentValue>, so VERSION is the release
// tag, v included. Each such tool is captured once across every matchString, or it gets two
// updates.
func TestRenovateMovesToolDigests(t *testing.T) {
	const config, source = ".github/renovate.json", ".github/actions/setup/action.yml"
	content := readFile(t, source)
	captured := renovateCaptures(t, content)
	var action struct {
		Runs struct {
			Steps []installStep `yaml:"steps"`
		} `yaml:"runs"`
	}
	if err := yaml.Unmarshal([]byte(content), &action); err != nil {
		t.Fatalf("%s: %v", source, err)
	}
	want := map[string]string{"Install zizmor": "zizmorcore/zizmor", "Install hadolint": "hadolint/hadolint"}
	for _, s := range action.Runs.Steps {
		if s.Env.SHA256 == "" {
			continue
		}
		dep, ok := want[s.Name]
		if !ok {
			t.Errorf("%s: step %q pins a SHA256; add its depName to this test", source, s.Name)
			continue
		}
		delete(want, s.Name)
		var got []map[string]string
		for _, g := range captured {
			if g["depName"] == dep {
				got = append(got, g)
			}
		}
		wantGroups := map[string]string{"datasource": "github-release-attachments", "depName": dep, "currentValue": s.Env.VERSION, "currentDigest": s.Env.SHA256}
		if len(got) != 1 || !maps.Equal(got[0], wantGroups) {
			t.Errorf("%s: %s's pin is captured as %v; want once, as %v", config, dep, got, wantGroups)
		}
		if !strings.HasPrefix(s.Env.VERSION, "v") {
			t.Errorf("%s: %s's VERSION %q is not its release tag; getDigest looks the digest up at releases/tags/<VERSION>", source, dep, s.Env.VERSION)
		}
	}
	for name := range want {
		t.Errorf("%s: no step %q with an env.SHA256", source, name)
	}
}

// renovateCaptures returns the named groups each of .github/renovate.json's custom-manager
// matchStrings captures in content, one map per match, as Renovate reads a pin from a file.
func renovateCaptures(t *testing.T, content string) []map[string]string {
	t.Helper()
	const config = ".github/renovate.json"
	var renovate struct {
		CustomManagers []struct {
			MatchStrings []string `json:"matchStrings"`
		} `json:"customManagers"`
	}
	if err := json.Unmarshal([]byte(readFile(t, config)), &renovate); err != nil {
		t.Fatalf("%s: %v", config, err)
	}
	var captured []map[string]string
	for _, m := range renovate.CustomManagers {
		for _, s := range m.MatchStrings {
			re, err := regexp.Compile(s)
			if err != nil {
				t.Fatalf("%s: matchString %q: %v", config, s, err)
			}
			for _, match := range re.FindAllStringSubmatch(content, -1) {
				groups := map[string]string{}
				for i, name := range re.SubexpNames() {
					if name != "" && match[i] != "" {
						groups[name] = match[i]
					}
				}
				captured = append(captured, groups)
			}
		}
	}
	return captured
}

// TestRenovateTypesCIOnlyUpdates holds .github/renovate.json to jacaudi's ruling on #122: an
// update only CI uses reads ci(<scope>):, hidden from the release notes, and one the image or
// chart uses reads deps(<scope>):, decided by output (go-standards §9.6). A group branch takes
// the highest of chore, ci, build, fix and feat among its updates' types, and deps is not one
// of them (Renovate lib/workers/repository/updates/generate.ts), so one ci update turns a whole
// group ci: the publish-path actions get a group of their own, out of the base preset's
// "GitHub Actions", and the go-toolchain group is deps as a whole. The publishing group holds
// only github-actions updates, so its subject keeps one scope: azure/setup-helm's version:
// input, which the github-actions manager reads as depName helm, joins it, and the custom.regex
// helm/helm pin in ci-chart.yml stays deps on a branch of its own, with no group. Each row
// names the update's depName and packageName as Renovate sets them.
func TestRenovateTypesCIOnlyUpdates(t *testing.T) {
	const (
		config     = ".github/renovate.json"
		publishing = "image and chart publishing"
	)
	type row struct{ manager, dep, pkg, wantType, wantGroup string }
	tests := []row{
		{"github-actions", "actions/checkout", "actions/checkout", "ci", ""},
		{"github-actions", "docker/login-action", "docker/login-action", "ci", ""},
		{"github-actions", "googleapis/release-please-action", "googleapis/release-please-action", "ci", ""},
		{"custom.regex", "rhysd/actionlint", "rhysd/actionlint", "ci", ""},
		{"custom.regex", "hadolint/hadolint", "hadolint/hadolint", "ci", ""},
		{"custom.regex", "zizmorcore/zizmor", "zizmorcore/zizmor", "ci", ""},
		{"bun", "bun", "bun", "ci", ""},
		{"dockerfile", "docker/dockerfile", "docker/dockerfile", "deps", ""}, // the syntax frontend turns the Dockerfile into the image's layers and config
		{"dockerfile", "gcr.io/distroless/static-debian13", "gcr.io/distroless/static-debian13", "deps", ""},
		{"gomod", "github.com/modelcontextprotocol/go-sdk", "github.com/modelcontextprotocol/go-sdk", "deps", ""},
		{"helmv3", "common", "common", "deps", ""},
		{"gomod", "go", "go", "deps", "go-toolchain"},
		{"dockerfile", "golang", "golang", "deps", "go-toolchain"},
		// deps by its own output too, whatever its group: consumers copy docs/examples/github-actions.yml,
		// whose installer pin TestExampleInstallerPinned holds to this one. govulncheck is ci by its
		// own output, and deps only as a go-toolchain member.
		{"custom.regex", "golangci/golangci-lint", "golangci/golangci-lint", "deps", "go-toolchain"},
		{"custom.regex", "golang.org/x/vuln", "golang.org/x/vuln", "deps", "go-toolchain"},
		{"custom.regex", "go", "go", "deps", "go-toolchain"}, // the go preset's go-version: inputs
		{"custom.regex", "helm/helm", "helm/helm", "deps", ""},
		// Version inputs of publish-path actions, as Renovate 45.17.1's github-actions manager reads
		// them (known-actions/github-releases.ts): azure/setup-helm's version: (:69-73),
		// docker/setup-buildx-action's version: (:120-124) and sigstore/cosign-installer's
		// cosign-release: (:313-317, depName defaults to the packageName). The last two are unset
		// today; setting one must not hide a change to what ships.
		{"github-actions", "helm", "helm/helm", "deps", publishing},
		{"github-actions", "buildx", "docker/buildx", "deps", publishing},
		{"github-actions", "sigstore/cosign", "sigstore/cosign", "deps", publishing},
	}
	actions := []string{
		"docker/build-push-action", "docker/setup-buildx-action", "docker/metadata-action",
		"anchore/sbom-action", "sigstore/cosign-installer", "actions/attest", "azure/setup-helm",
	}
	for _, action := range actions {
		tests = append(tests, row{"github-actions", action, action, "deps", publishing})
	}
	actions = append(actions, "helm", "buildx", "sigstore/cosign") // the publishing group may also list the inputs above
	data := []byte(readFile(t, config))
	var renovate struct {
		PackageRules []struct {
			GroupName         string   `json:"groupName"`
			MatchDepNames     []string `json:"matchDepNames"`
			MatchPackageNames []string `json:"matchPackageNames"`
		} `json:"packageRules"`
	}
	if err := json.Unmarshal(data, &renovate); err != nil {
		t.Fatalf("%s: %v", config, err)
	}
	for _, r := range renovate.PackageRules {
		if r.GroupName != publishing {
			continue
		}
		for _, name := range slices.Concat(r.MatchDepNames, r.MatchPackageNames) {
			if !slices.Contains(actions, name) {
				t.Errorf("%s: the %q group lists %s; it holds only the publish-path actions, so its subject keeps the github-actions scope", config, publishing, name)
			}
		}
	}
	for _, tt := range tests {
		t.Run(tt.manager+"/"+tt.dep, func(t *testing.T) {
			gotType, gotGroup, err := renovateApply(data, tt.manager, tt.dep, tt.pkg)
			if err != nil {
				t.Fatalf("%s: %v", config, err)
			}
			if gotType != tt.wantType || gotGroup != tt.wantGroup {
				t.Errorf("%s: %s update of %s gets semanticCommitType %q, groupName %q; want %q, %q", config, tt.manager, tt.dep, gotType, gotGroup, tt.wantType, tt.wantGroup)
			}
		})
	}
}

// renovateApply returns the semanticCommitType and groupName config's package rules give an
// update found by manager with depName dep and packageName pkg, applying each matching rule in
// order as Renovate does. A rule matches when each of matchManagers, matchDepNames and
// matchPackageNames it sets lists the value, ignoring case as Renovate's minimatch does
// (util/string-match.js, nocase), or "*". Any other entry that starts with / or ! or holds one
// of *?[]{}() is a regex, negation or glob pattern, which this does not model, so it is an
// error. It is also an error when the top-level group or vulnerabilityAlerts object sets
// semanticCommitType or semanticCommitScope (they apply to every group branch and every
// security update), or a rule's major, minor, patch, pin, digest or rollback object sets
// semanticCommitType, semanticCommitScope or groupName (Renovate splits it into a rule of its
// own, config/massage.js). A rule with any other match* key (matchUpdateTypes,
// matchDatasources, matchDepTypes, matchFileNames and the like) is one this helper does not
// model, so it is skipped, and it is an error if it sets semanticCommitType,
// semanticCommitScope or groupName: this cannot say which updates it types.
//
// Limits: this guards against likely edits; it does not reimplement Renovate. It models only
// matchManagers, matchDepNames and matchPackageNames with exact, case-insensitive names, plus
// the type-setting places it rejects (a rule's update-type objects, the top-level group and
// vulnerabilityAlerts objects). Everything else Renovate does is not modelled: presets'
// internals, groupSlug and digest-group naming (a static groupSlug, say) and behaviour specific
// to an update type. A Renovate dry run (RENOVATE_PLATFORM=local, RENOVATE_DRY_RUN=full) is the
// authoritative check.
func renovateApply(config []byte, manager, dep, pkg string) (typ, group string, err error) {
	var renovate struct {
		Group               map[string]json.RawMessage   `json:"group"`
		VulnerabilityAlerts map[string]json.RawMessage   `json:"vulnerabilityAlerts"`
		PackageRules        []map[string]json.RawMessage `json:"packageRules"`
	}
	if err := json.Unmarshal(config, &renovate); err != nil {
		return "", "", err
	}
	typing := []string{"semanticCommitType", "semanticCommitScope", "groupName"}
	for name, block := range map[string]map[string]json.RawMessage{"group": renovate.Group, "vulnerabilityAlerts": renovate.VulnerabilityAlerts} {
		for _, set := range typing[:2] {
			if _, ok := block[set]; ok {
				return "", "", fmt.Errorf("the top-level %s object sets %s, which types every update it covers", name, set)
			}
		}
	}
	matched := map[string]string{"matchManagers": manager, "matchDepNames": dep, "matchPackageNames": pkg}
rules:
	for _, rule := range renovate.PackageRules {
		for _, updateType := range []string{"major", "minor", "patch", "pin", "digest", "rollback"} {
			var nested map[string]json.RawMessage
			if json.Unmarshal(rule[updateType], &nested) != nil {
				continue
			}
			for _, set := range typing {
				if _, ok := nested[set]; ok {
					return "", "", fmt.Errorf("a package rule's %s object sets %s; Renovate makes it a rule of its own", updateType, set)
				}
			}
		}
		for key := range rule {
			if _, known := matched[key]; strings.HasPrefix(key, "match") && !known {
				for _, set := range typing {
					if _, ok := rule[set]; ok {
						return "", "", fmt.Errorf("a package rule with %s sets %s; renovateApply cannot tell which updates it types", key, set)
					}
				}
				continue rules
			}
		}
		for key, value := range matched {
			raw, ok := rule[key]
			if !ok {
				continue
			}
			var list []string
			if json.Unmarshal(raw, &list) != nil {
				continue rules
			}
			for _, entry := range list {
				if entry != "*" && (strings.HasPrefix(entry, "/") || strings.HasPrefix(entry, "!") || strings.ContainsAny(entry, "*?[]{}()")) {
					return "", "", fmt.Errorf("a package rule's %s lists the pattern %q; renovateApply compares exact names", key, entry)
				}
			}
			if !slices.ContainsFunc(list, func(entry string) bool { return entry == "*" || strings.EqualFold(entry, value) }) {
				continue rules
			}
		}
		for key, dst := range map[string]*string{"semanticCommitType": &typ, "groupName": &group} {
			if raw, ok := rule[key]; ok {
				if err := json.Unmarshal(raw, dst); err != nil {
					return "", "", fmt.Errorf("%s: %w", key, err)
				}
			}
		}
	}
	return typ, group, nil
}

func TestRenovateApply(t *testing.T) {
	tests := []struct {
		name, config, wantType, wantGroup string
		wantErr                           bool
	}{
		{"star", `{"packageRules":[{"matchPackageNames":["*"],"semanticCommitType":"deps"}]}`, "deps", "", false},
		{"later_rule_wins", `{"packageRules":[{"matchManagers":["m"],"semanticCommitType":"ci"},{"matchDepNames":["d"],"semanticCommitType":"deps","groupName":"g"}]}`, "deps", "g", false},
		{"other_manager", `{"packageRules":[{"matchManagers":["n"],"semanticCommitType":"ci"}]}`, "", "", false},
		{"every_key_must_match", `{"packageRules":[{"matchManagers":["m"],"matchDepNames":["e"],"semanticCommitType":"ci"}]}`, "", "", false},
		{"update_condition_sets_nothing", `{"packageRules":[{"matchUpdateTypes":["*"],"automerge":true}]}`, "", "", false},
		{"update_condition_sets_group", `{"packageRules":[{"matchUpdateTypes":["*"],"groupName":"g"}]}`, "", "", true},
		{"update_condition_sets_type", `{"packageRules":[{"matchDepTypes":["action"],"semanticCommitType":"ci"}]}`, "", "", true},
		{"update_condition_sets_scope", `{"packageRules":[{"matchDatasources":["docker"],"semanticCommitScope":"s"}]}`, "", "", true},
		{"package_name_matched", `{"packageRules":[{"matchPackageNames":["p"],"semanticCommitType":"ci"}]}`, "ci", "", false},
		{"dep_name_is_not_package_name", `{"packageRules":[{"matchPackageNames":["d"],"semanticCommitType":"ci"}]}`, "", "", false},
		{"regex_entry", `{"packageRules":[{"matchDepNames":["/^e/"],"semanticCommitType":"ci"}]}`, "", "", true},
		{"negated_entry", `{"packageRules":[{"matchManagers":["!n"],"semanticCommitType":"ci"}]}`, "", "", true},
		{"glob_entry", `{"packageRules":[{"matchPackageNames":["e/**"],"semanticCommitType":"ci"}]}`, "", "", true},
		{"group_block_sets_type", `{"group":{"semanticCommitType":"ci"},"packageRules":[]}`, "", "", true},
		{"group_block_sets_scope", `{"group":{"semanticCommitScope":"s"},"packageRules":[]}`, "", "", true},
		{"name_case_ignored", `{"packageRules":[{"matchDepNames":["D"],"semanticCommitType":"ci"}]}`, "ci", "", false},
		{"brace_entry", `{"packageRules":[{"matchDepNames":["{d,e}"],"semanticCommitType":"ci"}]}`, "", "", true},
		{"question_mark_entry", `{"packageRules":[{"matchDepNames":["?"],"semanticCommitType":"ci"}]}`, "", "", true},
		{"update_type_object_sets_type", `{"packageRules":[{"matchDepNames":["d"],"digest":{"semanticCommitType":"ci"}}]}`, "", "", true},
		{"vulnerability_alerts_sets_type", `{"vulnerabilityAlerts":{"semanticCommitType":"ci"},"packageRules":[]}`, "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotType, gotGroup, err := renovateApply([]byte(tt.config), "m", "d", "p")
			if (err != nil) != tt.wantErr {
				t.Fatalf("renovateApply error = %v, want error %t", err, tt.wantErr)
			}
			if gotType != tt.wantType || gotGroup != tt.wantGroup {
				t.Errorf("renovateApply = %q, %q; want %q, %q", gotType, gotGroup, tt.wantType, tt.wantGroup)
			}
		})
	}
}
