package repo

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// These pins move together (design §4.4, amended by Phase 6 D250 and again by the
// tricorder-mcp design): golangci-lint v2.14.0 is built on x/tools v0.50.0 and
// requires cobra v1.10.2, and the plugin must never require a newer version of any
// module than the host binary, or it silently overrides the host's. A golangci-lint
// bump updates them together.
const (
	golangciVersion       = "v2.14.0"
	xtoolsVersion         = "v0.50.0"
	cobraVersion          = "v1.10.2"
	pluginRegisterVersion = "v0.1.2"
	pluginImport          = "github.com/jacaudi/tricorder/plugin"
)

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

// golangciRequires are the versions golangci-lint v2.14.0's go.mod requires of the
// modules this module's go.mod also requires, so that TestGoModPins can hold ours
// to no newer. A module absent here is taken to be absent from golangci-lint's
// go.mod, which is the other half of the invariant: when you add a dependency,
// look it up in golangci-lint's go.mod (the file at
// https://github.com/golangci/golangci-lint/blob/<golangciVersion>/go.mod) and, if
// it is there, add it here. A golangci-lint bump re-derives every value.
var golangciRequires = map[string]string{
	"github.com/golangci/plugin-module-register": pluginRegisterVersion,
	"github.com/inconshreveable/mousetrap":       "v1.1.0",
	"github.com/spf13/cobra":                     cobraVersion,
	"github.com/spf13/pflag":                     "v1.0.10",
	"go.yaml.in/yaml/v3":                         "v3.0.5",
	"golang.org/x/mod":                           "v0.41.0",
	"golang.org/x/sync":                          "v0.23.0",
	"golang.org/x/sys":                           "v0.48.0",
	"golang.org/x/tools":                         xtoolsVersion,
}

func TestRequiresParsesBothForms(t *testing.T) {
	gomod := "module m\n\ngo 1.26.0\n\nrequire golang.org/x/tools v0.50.0\n\nrequire (\n\tgithub.com/a/b v1.0.0\n\tgolang.org/x/mod v0.41.0 // indirect\n)\n"
	want := map[string]string{"golang.org/x/tools": "v0.50.0", "github.com/a/b": "v1.0.0", "golang.org/x/mod": "v0.41.0"}
	if got := requires(gomod); !maps.Equal(got, want) {
		t.Errorf("requires() = %q, want %q", got, want)
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want int // the sign of compare(a, b); compare(b, a) must be its negation
	}{
		{"equal", "v1.2.3", "v1.2.3", 0},
		{"patch", "v1.2.3", "v1.2.4", -1},
		{"minor_beats_patch", "v1.3.0", "v1.2.9", 1},
		{"major_beats_minor", "v2.0.0", "v1.99.99", 1},
		{"numbers_not_text", "v0.9.0", "v0.10.0", -1},
		{"a_release_beats_its_prerelease", "v1.0.0", "v1.0.0-rc.1", 1},
		{"a_prerelease_of_the_next_version_is_newer", "v1.0.1-rc.1", "v1.0.0", 1},
		{"prerelease_numbers_not_text", "v1.0.0-rc.2", "v1.0.0-rc.10", -1},
		{"numeric_before_alphanumeric", "v1.0.0-1", "v1.0.0-alpha", -1},
		{"fewer_identifiers_first", "v1.0.0-alpha", "v1.0.0-alpha.1", -1},
		{"pseudo_versions_by_timestamp", "v0.0.0-20210101000000-aaaaaaaaaaaa", "v0.0.0-20210102000000-000000000000", -1},
		{"build_metadata_ignored", "v2.0.0+incompatible", "v2.0.0", 0},
		{"equal_prerelease", "v1.0.0-rc.1", "v1.0.0-rc.1", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := compareVersions(tt.a, tt.b)
			if err != nil || got != tt.want {
				t.Errorf("compareVersions(%q, %q) = %d, %v; want %d", tt.a, tt.b, got, err, tt.want)
			}
			back, err := compareVersions(tt.b, tt.a)
			if err != nil || back != -tt.want {
				t.Errorf("compareVersions(%q, %q) = %d, %v; want %d", tt.b, tt.a, back, err, -tt.want)
			}
		})
	}
}

func TestCompareVersionsRejectsMalformed(t *testing.T) {
	for _, v := range []string{"", "1.2.3", "v1.2", "v1.2.3.4", "v1.x.3", "v1.-2.3"} {
		if got, err := compareVersions(v, "v1.0.0"); err == nil {
			t.Errorf("compareVersions(%q, v1.0.0) = %d, want an error", v, got)
		}
	}
}

// TestGoModPins holds the invariant behind design §4.4 as amended by D250 and the
// tricorder-mcp design (docs/designs/2026-11-10-tricorder-mcp-design.md): a plugin's
// dependency versions silently override the host binary's in the custom build, so no
// require, direct or indirect, may be newer than the one golangci-lint requires.
func TestGoModPins(t *testing.T) {
	got := requires(readFile(t, "go.mod"))
	for mod, want := range map[string]string{
		"github.com/golangci/plugin-module-register": pluginRegisterVersion,
		"github.com/spf13/cobra":                     cobraVersion,
		"golang.org/x/tools":                         xtoolsVersion,
	} {
		if got[mod] != want {
			t.Errorf("go.mod requires %s %q, want exactly %s", mod, got[mod], want)
		}
	}
	for mod, version := range got {
		limit, shared := golangciRequires[mod]
		if !shared {
			continue // absent from golangci-lint's graph: the build adds it without overriding anything
		}
		c, err := compareVersions(version, limit)
		if err != nil {
			t.Fatalf("%s: %v", mod, err)
		}
		if c > 0 {
			t.Errorf("go.mod requires %s %s, newer than golangci-lint %s's %s: the custom build would override the host's version", mod, version, golangciVersion, limit)
		}
	}
}

// requireLine matches a require directive in either go.mod form: a single
// line ("require mod v1.2.3") or an entry inside a require ( ... ) block.
var requireLine = regexp.MustCompile(`^(?:require\s+|\s+)(\S+) (v\S+)(?:\s*//.*)?$`)

// requires returns the version of every module the go.mod requires, direct or indirect.
func requires(gomod string) map[string]string {
	got := map[string]string{}
	for line := range strings.SplitSeq(gomod, "\n") {
		if m := requireLine.FindStringSubmatch(line); m != nil {
			got[m[1]] = m[2]
		}
	}
	return got
}

// compareVersions compares two module versions vMAJOR.MINOR.PATCH[-pre][+meta] by
// semver precedence (build metadata is ignored), returning -1, 0 or 1.
func compareVersions(a, b string) (int, error) {
	an, apre, err := parseVersion(a)
	if err != nil {
		return 0, err
	}
	bn, bpre, err := parseVersion(b)
	if err != nil {
		return 0, err
	}
	if c := slices.Compare(an[:], bn[:]); c != 0 {
		return c, nil
	}
	return comparePrerelease(apre, bpre), nil
}

// parseVersion splits vMAJOR.MINOR.PATCH[-pre][+meta] into its three numbers and its
// prerelease, which is empty for a release.
func parseVersion(v string) (nums [3]int, pre string, err error) {
	core, ok := strings.CutPrefix(v, "v")
	if !ok {
		return nums, "", fmt.Errorf("version %q does not start with v", v)
	}
	core, _, _ = strings.Cut(core, "+")
	core, pre, _ = strings.Cut(core, "-")
	parts := strings.Split(core, ".")
	if len(parts) != len(nums) {
		return nums, "", fmt.Errorf("version %q is not vMAJOR.MINOR.PATCH", v)
	}
	for i, p := range parts {
		n, err := strconv.ParseUint(p, 10, 31)
		if err != nil {
			return nums, "", fmt.Errorf("version %q: %w", v, err)
		}
		nums[i] = int(n)
	}
	return nums, pre, nil
}

// comparePrerelease orders prereleases as semver does: a release is newer than any
// prerelease of it; otherwise compare the dot-separated identifiers one by one,
// numeric ones by value and before alphanumeric ones, which compare as text; a
// prerelease that is a prefix of another is older.
func comparePrerelease(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range min(len(as), len(bs)) {
		if c := compareIdentifiers(as[i], bs[i]); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(as), len(bs))
}

func compareIdentifiers(a, b string) int {
	isNum := func(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }
	switch {
	case isNum(a) && isNum(b):
		return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b)) // no leading zeros: longer is larger
	case isNum(a):
		return -1
	case isNum(b):
		return 1
	}
	return strings.Compare(a, b)
}
