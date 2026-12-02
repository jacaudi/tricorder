package repo

import (
	"encoding/json"
	"fmt"
	"go/version"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"
)

// golangciVersion is the golangci-lint release the plugin builds into (design §4.4,
// amended by Phase 6 D250 and again by the tricorder-mcp design). The plugin must never
// require a newer version of any module than the host binary does, or it silently
// overrides the host's. A golangci-lint bump changes this constant, the two
// custom-gcl.yml files, and the go.mod copy named by golangciGoMod, together.
const (
	golangciVersion = "v2.14.0"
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
	for _, path := range []string{".custom-gcl.yml", "config/custom-gcl.yml"} {
		if !want.MatchString(readFile(t, path)) {
			t.Errorf("%s does not pin golangci-lint %s", path, golangciVersion)
		}
	}
}

func TestConsumerTemplateImportsPlugin(t *testing.T) {
	want := regexp.MustCompile(`(?m)^\s+import: ` + regexp.QuoteMeta(pluginImport) + `$`)
	if !want.MatchString(readFile(t, "config/custom-gcl.yml")) {
		t.Errorf("config/custom-gcl.yml does not import %s", pluginImport)
	}
}

// TestConsumerPluginPinAnnotated holds the release-please contract (#31): its generic
// updater rewrites the semver on every line that carries the x-release-please-version
// marker, so the marker sits on the plugin's indented version: line and nowhere else. The
// top-level version: is the golangci-lint pin, which release-please must not touch.
func TestConsumerPluginPinAnnotated(t *testing.T) {
	text := readFile(t, "config/custom-gcl.yml")
	want := regexp.MustCompile(`(?m)^ +version: v\d+\.\d+\.\d+ # x-release-please-version$`)
	if n := strings.Count(text, "x-release-please"); n != 1 || !want.MatchString(text) {
		t.Errorf("config/custom-gcl.yml has %d x-release-please markers, want exactly one, on the plugin's version: line (%s)", n, want)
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
// require at exactly its overrides version is allowed past theirs; an override ours does
// not require at exactly that version is stale. It also reports each exactPins module
// that is not required at theirs' version.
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
