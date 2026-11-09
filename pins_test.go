package tricorder

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// These pins move together (design §4.4, amended by Phase 6 D250): golangci-lint
// v2.14.0 is built on x/tools v0.50.0 and requires cobra v1.10.2, and the plugin
// must never require a newer x/tools than the host binary, or it silently
// overrides the host's version. A golangci-lint bump updates them together.
const (
	golangciVersion = "v2.14.0"
	xtoolsVersion   = "v0.50.0"
	cobraVersion    = "v1.10.2"
	pluginImport    = "github.com/jacaudi/tricorder/plugin"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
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

// requireLine matches a require directive in either go.mod form: a single
// line ("require mod v1.2.3") or an entry inside a require ( ... ) block.
var requireLine = regexp.MustCompile(`^(?:require\s+|\s+)(\S+) (v\S+)(\s*//.*)?$`)

// directRequires returns "module version" for each non-indirect require.
func directRequires(gomod string) []string {
	var direct []string
	for line := range strings.SplitSeq(gomod, "\n") {
		m := requireLine.FindStringSubmatch(line)
		if len(m) != 4 || strings.Contains(m[3], "indirect") {
			continue
		}
		direct = append(direct, m[1]+" "+m[2])
	}
	return direct
}

func TestDirectRequiresParsesBothForms(t *testing.T) {
	gomod := "module m\n\ngo 1.26.0\n\nrequire golang.org/x/tools v0.50.0\n\nrequire (\n\tgithub.com/a/b v1.0.0\n\tgolang.org/x/mod v0.41.0 // indirect\n)\n"
	want := []string{"golang.org/x/tools v0.50.0", "github.com/a/b v1.0.0"}
	if got := directRequires(gomod); !slices.Equal(got, want) {
		t.Errorf("directRequires() = %q, want %q", got, want)
	}
}

func TestGoModPins(t *testing.T) {
	direct := directRequires(readFile(t, "go.mod"))
	want := []string{
		"github.com/golangci/plugin-module-register v0.1.2",
		"github.com/spf13/cobra " + cobraVersion,
		"golang.org/x/tools " + xtoolsVersion,
	}
	slices.Sort(direct)
	if !slices.Equal(direct, want) {
		t.Errorf("go.mod direct requires = %q, want exactly %q (design §4.4, amended by Phase 6 D250)", direct, want)
	}
}
