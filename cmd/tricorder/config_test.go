package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// writeConfig writes config.yaml into dir, the working directory isolateConfig made.
func writeConfig(t *testing.T, dir, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// moduleFlags returns the module command's flags, parsed from args.
func moduleFlags(t *testing.T, args ...string) *pflag.FlagSet {
	t.Helper()
	cmd := newModuleCmd()
	if err := cmd.ParseFlags(args); err != nil {
		t.Fatal(err)
	}
	return cmd.Flags()
}

// TestModuleHelpNamesUnboundFlags: module's help names every flag loadConfig does not
// bind, the ones with no TRICORDER_MODULE_<FLAG> and no module.<flag>.
func TestModuleHelpNamesUnboundFlags(t *testing.T) {
	isolateConfig(t)
	unset, err := loadConfig(moduleFlags(t))
	if err != nil {
		t.Fatal(err)
	}
	var unbound []string
	newModuleCmd().Flags().VisitAll(func(f *pflag.Flag) {
		value := "x"
		if f.Value.Type() == "bool" {
			value = "true"
		}
		got, err := loadConfig(moduleFlags(t, "--"+f.Name+"="+value))
		if err != nil {
			t.Fatal(err)
		}
		if reflect.DeepEqual(got, unset) {
			unbound = append(unbound, "--"+f.Name)
		}
	})
	if want := "Each flag but " + strings.Join(unbound, ", ") + " also reads"; !strings.Contains(newModuleCmd().Long, want) {
		t.Errorf("module's help does not say %q", want)
	}
}

// TestConfigEnvOnlyNestedKey is go-standards §10.3's guard: a nested key set only in
// the environment, with no default, no config file and no flag bound, decodes.
func TestConfigEnvOnlyNestedKey(t *testing.T) {
	isolateConfig(t)
	t.Setenv("TRICORDER_MODULE_TAGS", "a,b")
	cfg, err := loadConfig(pflag.NewFlagSet("none", pflag.ContinueOnError))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b"}; !slices.Equal(cfg.Module.Tags, want) {
		t.Errorf("tags = %q, want %q", cfg.Module.Tags, want)
	}
}

func TestConfigPrecedence(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
		env   string
		file  string
		want  string
	}{
		{"flag-wins", []string{"--format", "sarif"}, "json", "module: {format: text}\n", "sarif"},
		{"env-beats-file", nil, "json", "module: {format: text}\n", "json"},
		{"file-alone", nil, "", "module: {format: json}\n", "json"},
		{"default", nil, "", "", "text"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := isolateConfig(t)
			t.Setenv("TRICORDER_MODULE_FORMAT", tt.env)
			if tt.file != "" {
				writeConfig(t, dir, tt.file)
			}
			cfg, err := loadConfig(moduleFlags(t, tt.flags...))
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Module.Format != tt.want {
				t.Errorf("format = %q, want %q", cfg.Module.Format, tt.want)
			}
		})
	}
}

func TestConfigFileInWorkingDirectory(t *testing.T) {
	dir := isolateConfig(t)
	writeConfig(t, dir, "module: {tags: [x]}\n")
	cfg, err := loadConfig(moduleFlags(t))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"x"}; !slices.Equal(cfg.Module.Tags, want) {
		t.Errorf("tags = %q, want %q", cfg.Module.Tags, want)
	}
}

// tricorder's own root holds a config/ directory; it is not a config file.
func TestConfigDirectoryIsNotAFile(t *testing.T) {
	dir := isolateConfig(t)
	if err := os.Mkdir(filepath.Join(dir, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(moduleFlags(t))
	if err != nil {
		t.Fatalf("loadConfig = %v, want the defaults", err)
	}
	if cfg.Module.Format != "text" || len(cfg.Module.Tags) != 0 {
		t.Errorf("module = %+v, want the defaults", cfg.Module)
	}
}

func TestConfigFileUnparsable(t *testing.T) {
	dir := isolateConfig(t)
	writeConfig(t, dir, "module: [\n")
	_, err := loadConfig(moduleFlags(t))
	if err == nil || !strings.Contains(err.Error(), "config.yaml") { //nolint:tricorder // errstrcmp: the message must name the file to fix
		t.Fatalf("error = %v, want one naming config.yaml", err)
	}
	if got := exitCode(err); got != 1 {
		t.Errorf("exitCode = %d, want 1", got)
	}
}

func TestConfigDecodeFailureIsUsageError(t *testing.T) {
	dir := isolateConfig(t)
	writeConfig(t, dir, "module: {tags: {a: 1}}\n")
	_, err := loadConfig(moduleFlags(t))
	if got := exitCode(err); got != 2 {
		t.Errorf("exitCode = %d (error %v), want 2", got, err)
	}
	if want := filepath.Join(dir, "config.yaml") + " or the TRICORDER_* environment: decode config: "; err == nil || !strings.HasPrefix(err.Error(), want) { //nolint:tricorder // errstrcmp: the message must name the file to fix
		t.Errorf("error = %v, want one starting %q", err, want)
	}
}

// TestConfigUndecodableFileIsIgnored: only config.yaml, config.yml, config.json and
// config.toml are tricorder's config. Any other config.* file Viper finds is
// ignored: the load goes on as with no file, and a readable file next to it is
// still read.
func TestConfigUndecodableFileIsIgnored(t *testing.T) {
	const sarif = "module: {format: sarif}\n"
	type row struct {
		name   string
		files  map[string]string
		flags  []string // module's flags
		code   int      // want exitCode of module's load and validate
		format string   // want module.format when code is 0
	}
	tests := []row{
		{"ini", map[string]string{"config.ini": sarif}, nil, 0, "text"},
		{"properties", map[string]string{"config.properties": sarif}, nil, 0, "text"},
		{"hcl", map[string]string{"config.hcl": sarif}, nil, 0, "text"},
		{"tfvars", map[string]string{"config.tfvars": sarif}, nil, 0, "text"},
		{"bad-yaml-beside-properties", map[string]string{"config.properties": "module.format=sarif\n", "config.yaml": "module: {format: xml}\n"}, nil, 2, ""},
		{"flag-beside-ini", map[string]string{"config.ini": sarif}, []string{"--format", "sarif"}, 0, "sarif"},
	}
	// Every ignored extension Viper searches, beside a readable file: a Viper that
	// searched one before the readable four would hide config.yaml.
	for _, ext := range viper.SupportedExts {
		if !readable("config." + ext) {
			tests = append(tests, row{ext + "-beside-yaml", map[string]string{"config." + ext: "module.format=json\n", "config.yaml": sarif}, nil, 0, "sarif"})
		}
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := isolateConfig(t)
			t.Setenv("TRICORDER_MODULE_TAGS", "a")
			for name, text := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			module, err := loadConfig(moduleFlags(t, tt.flags...))
			if err == nil {
				if verr := module.Module.validate(); verr != nil {
					err = usageError{verr} // as module's PreRunE wraps it
				}
			}
			if got := exitCode(err); got != tt.code {
				t.Fatalf("tricorder module: exitCode = %d (error %v), want %d", got, err, tt.code)
			}
			if tt.code == 0 && (module.Module.Format != tt.format || !slices.Equal(module.Module.Tags, []string{"a"})) {
				t.Errorf("module = %+v, want format %s and the env's tags [a]", module.Module, tt.format)
			}
		})
	}
}

// A stale mcp section, as a 1.0.0 user's config.yaml holds, is ignored by module.
func TestStaleMCPSectionIsIgnoredByModule(t *testing.T) {
	writeConfig(t, isolateConfig(t), "mcp: {addr: {a: 1}}\n")
	cfg, err := loadConfig(moduleFlags(t))
	if err == nil {
		err = cfg.Module.validate()
	}
	if err != nil {
		t.Errorf("tricorder module: error = %v, want none", err)
	}
}

// TestExampleConfigLoads holds docs/examples/config.yaml to what it shows: the module
// section loads and validates, with the file's values.
func TestExampleConfigLoads(t *testing.T) {
	example, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	writeConfig(t, isolateConfig(t), string(example))
	module, err := loadConfig(moduleFlags(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := module.Module.validate(); err != nil {
		t.Error(err)
	}
	if got := module.Module; !slices.Equal(got.Tags, []string{"integration", "e2e"}) || len(got.Disable) != 0 || got.Format != "text" {
		t.Errorf("module = %+v, want tags [integration e2e], no disable and format text", got)
	}
}
