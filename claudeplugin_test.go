package tricorder

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

const (
	pluginManifestPath = ".claude-plugin/plugin.json"
	marketplacePath    = ".claude-plugin/marketplace.json"
	pluginName         = "go-tricorder"
)

// pluginManifest is the part of plugin.json this repository writes
// (https://code.claude.com/docs/en/plugins-reference, "Fields").
type pluginManifest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Author      struct {
		Name string `json:"name"`
	} `json:"author"`
	Skills string `json:"skills"`
}

// marketplace is the part of marketplace.json this repository writes
// (https://code.claude.com/docs/en/plugins/marketplace-reference, "Top-level fields" and "Plugin entries").
type marketplace struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Owner       struct {
		Name string `json:"name"`
	} `json:"owner"`
	Plugins []struct {
		Name        string `json:"name"`
		Source      string `json:"source"`
		Description string `json:"description"`
	} `json:"plugins"`
}

// decodeStrict reads a JSON file into v and rejects a key v does not name: Claude
// Code silently strips an unknown key, so a typo would otherwise load as a missing field.
func decodeStrict(t *testing.T, path string, v any) {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(readFile(t, path)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
}

var semver = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// TestPluginManifest pins what lets `/plugin install go-tricorder@go-tricorder`
// load the skills: the plugin's name, a version, and the skills directory.
func TestPluginManifest(t *testing.T) {
	var m pluginManifest
	decodeStrict(t, pluginManifestPath, &m)
	if m.Name != pluginName {
		t.Errorf("name = %q, want %q", m.Name, pluginName)
	}
	if m.Description == "" {
		t.Error("description is empty")
	}
	if !semver.MatchString(m.Version) {
		t.Errorf("version = %q, want MAJOR.MINOR.PATCH", m.Version)
	}
	if m.Author.Name != "jacaudi" {
		t.Errorf("author.name = %q, want %q", m.Author.Name, "jacaudi")
	}
	if want := "./" + skillsDir + "/"; m.Skills != want {
		t.Errorf("skills = %q, want %q", m.Skills, want)
	}
	if info, err := os.Stat(skillsDir); err != nil || !info.IsDir() {
		t.Errorf("skills %q names no directory: %v", m.Skills, err)
	}
}

// TestMarketplaceListsThePlugin pins `/plugin marketplace add jacaudi/tricorder`:
// one marketplace holding the plugin at the repository root. The entry's name must
// equal the manifest's, and the entry sets no version, because plugin.json wins and
// a second copy only invites a validation warning.
func TestMarketplaceListsThePlugin(t *testing.T) {
	var m marketplace
	decodeStrict(t, marketplacePath, &m)
	if m.Name != pluginName {
		t.Errorf("name = %q, want %q", m.Name, pluginName)
	}
	if m.Owner.Name != "jacaudi" {
		t.Errorf("owner.name = %q, want %q", m.Owner.Name, "jacaudi")
	}
	if len(m.Plugins) != 1 {
		t.Fatalf("plugins has %d entries, want 1", len(m.Plugins))
	}
	if got := m.Plugins[0]; got.Name != pluginName || got.Source != "./" {
		t.Errorf("plugins[0] = {name %q, source %q}, want {name %q, source %q}", got.Name, got.Source, pluginName, "./")
	}
}
