package repo

import (
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// readJSON decodes the JSON file rel, a slash-separated path from the repository root, into v.
func readJSON(t *testing.T, rel string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(readFile(t, rel)), v); err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
}

// TestPluginManifests holds the agent plugin's manifests (design §5.2, §5.3) to what Claude Code,
// OpenCode and release-please read from them: the marketplace entry, the dependency on JetBrains'
// plugin, the npm manifest OpenCode installs, and one release version everywhere release-please
// stamps it (a marker on each SKILL.md, a jsonpath on each manifest).
func TestPluginManifests(t *testing.T) {
	const (
		marketplace = ".claude-plugin/marketplace.json"
		plugin      = "agent-plugin/.claude-plugin/plugin.json"
		pkg         = "package.json"
	)
	release, extraFiles := releasePlease(t)

	var m struct {
		Plugins []map[string]any `json:"plugins"`
		Cross   []string         `json:"allowCrossMarketplaceDependenciesOn"`
	}
	readJSON(t, marketplace, &m)
	wantEntry := map[string]any{"name": "tricorder", "source": "./agent-plugin"}
	if len(m.Plugins) != 1 || !reflect.DeepEqual(m.Plugins[0], wantEntry) {
		t.Errorf("%s plugins = %v, want one entry %v (no description: plugin.json's is the only one)", marketplace, m.Plugins, wantEntry)
	}
	if !slices.Contains(m.Cross, "goland-claude-marketplace") {
		t.Errorf("%s allowCrossMarketplaceDependenciesOn = %v, want it to hold goland-claude-marketplace", marketplace, m.Cross)
	}

	var p struct {
		Version      string              `json:"version"`
		Dependencies []map[string]string `json:"dependencies"`
	}
	readJSON(t, plugin, &p)
	wantDeps := []map[string]string{{"name": "modern-go-guidelines", "marketplace": "goland-claude-marketplace"}}
	if !reflect.DeepEqual(p.Dependencies, wantDeps) {
		t.Errorf("%s dependencies = %v, want %v", plugin, p.Dependencies, wantDeps)
	}

	var n struct {
		Version        string            `json:"version"`
		PackageManager string            `json:"packageManager"`
		Exports        map[string]string `json:"exports"`
		Files          []string          `json:"files"`
		Dependencies   json.RawMessage   `json:"dependencies"`
	}
	readJSON(t, pkg, &n)
	if got := n.Exports["."]; got != "./agent-plugin/server.ts" {
		t.Errorf(`%s exports["."] = %q, want ./agent-plugin/server.ts`, pkg, got)
	}
	wantFiles := []string{"agent-plugin/server.ts", "agent-plugin/use-modern-go.lock.json", "agent-plugin/skills"}
	if !slices.Equal(n.Files, wantFiles) {
		t.Errorf("%s files = %v, want %v", pkg, n.Files, wantFiles)
	}
	var commits struct {
		PackageManager string `json:"packageManager"`
	}
	readJSON(t, "scripts/commits/package.json", &commits)
	if n.PackageManager == "" || n.PackageManager != commits.PackageManager {
		t.Errorf("%s packageManager = %q, want scripts/commits/package.json's %q", pkg, n.PackageManager, commits.PackageManager)
	}
	if n.Dependencies != nil {
		t.Errorf("%s has a dependencies key; the plugin needs none, and one would bring a root bun.lock", pkg)
	}

	if p.Version != release {
		t.Errorf("%s version = %q, want the release %s from .github/.release-please-manifest.json", plugin, p.Version, release)
	}
	if n.Version != release {
		t.Errorf("%s version = %q, want the release %s from .github/.release-please-manifest.json", pkg, n.Version, release)
	}
	for _, path := range []string{plugin, pkg} {
		if want := (extraFile{Type: "json", Path: path, Jsonpath: "$.version"}); !slices.Contains(extraFiles, want) {
			t.Errorf(".github/release-please-config.json extra-files lacks %+v; add it so release-please bumps the version", want)
		}
	}

	marker := regexp.MustCompile(`(?m)^  version: "(\d+\.\d+\.\d+)" # x-release-please-version$`)
	// Each SKILL.md holds exactly one x-release-please-version marker, on its metadata version:
	// line. tricorder-lint also holds exactly one x-release-please-start-version /
	// x-release-please-end pair, around its OpenCode install line; go-standards holds none.
	blocks := map[string]int{"tricorder-lint": 1, "go-standards": 0}
	for _, skill := range []string{"tricorder-lint", "go-standards"} {
		path := skillsDir + "/" + skill + "/SKILL.md"
		text := readFile(t, path)
		got := marker.FindStringSubmatch(text)
		starts, ends := strings.Count(text, "x-release-please-start-version"), strings.Count(text, "x-release-please-end")
		switch count := strings.Count(text, "x-release-please-version"); {
		case count != 1 || got == nil:
			t.Errorf("%s has %d x-release-please-version markers, want exactly one, on its metadata version: line (%s)", path, count, marker)
		case starts != blocks[skill] || ends != blocks[skill]:
			t.Errorf("%s has %d x-release-please-start-version and %d x-release-please-end markers, want %d of each", path, starts, ends, blocks[skill])
		case got[1] != release:
			t.Errorf("%s metadata.version = %s, want the release %s from .github/.release-please-manifest.json", path, got[1], release)
		}
		if want := (extraFile{Type: "generic", Path: path}); !slices.Contains(extraFiles, want) {
			t.Errorf(".github/release-please-config.json extra-files lacks %+v; add it so release-please bumps its version", want)
		}
	}
}

// TestInstallStepsAddJetBrainsMarketplaceFirst pins design §5.2: without JetBrains' marketplace
// added first, tricorder installs and then fails to load, so every install text adds it before
// installing tricorder, and names the OpenCode install.
func TestInstallStepsAddJetBrainsMarketplaceFirst(t *testing.T) {
	const openCode = "opencode plugin add 'github:jacaudi/tricorder#v"
	for _, path := range []string{"README.md", "docs/skills.md", "agent-plugin/skills/tricorder-lint/SKILL.md"} {
		text := readFile(t, path)
		a := strings.Index(text, "marketplace add JetBrains/go-modern-guidelines")
		b := strings.Index(text, "plugin install tricorder@tricorder")
		if a < 0 || b < 0 || a >= b {
			t.Errorf("%s: JetBrains marketplace add at %d, tricorder install at %d; want both present and the marketplace first", path, a, b)
		}
		if !strings.Contains(text, openCode) {
			t.Errorf("%s lacks the OpenCode install %q", path, openCode)
		}
	}
}
