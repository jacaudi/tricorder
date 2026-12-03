package main

import (
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

func TestParseAddr(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"unset-means-stdio", "", "", false},
		{"a-bare-port-gets-the-loopback-host", "8080", "127.0.0.1:8080", false},
		{"a-port-with-no-host-gets-the-loopback-host", ":8080", "127.0.0.1:8080", false},
		{"an-explicit-host-is-kept", "0.0.0.0:9000", "0.0.0.0:9000", false},
		{"a-hostname-is-kept", "localhost:8080", "localhost:8080", false},
		{"an-IPv6-host-is-kept", "[::1]:8080", "[::1]:8080", false},
		{"highest-port", "65535", "127.0.0.1:65535", false},
		{"not-a-port", "abc", "", true},
		{"port-with-a-suffix", "8080x", "", true},
		{"host-without-a-port", "localhost:", "", true},
		{"port-zero", "0", "", true},
		{"port-too-large", "65536", "", true},
		{"negative-port", "-1", "", true},
		{"a-URL", "http://127.0.0.1:8080", "", true},
		{"too-many-colons", "a:b:c", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseAddr(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseAddr(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("parseAddr(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

// FuzzParseAddr holds parseAddr to what its comment promises: "" stays "" (stdio), and
// anything else it accepts is a host:port with a non-empty host and a port of 1 to
// 65535, which parses back to itself.
func FuzzParseAddr(f *testing.F) {
	for _, seed := range []string{
		"", "8080", ":8080", "0.0.0.0:9000", "localhost:8080", "[::1]:8080", "65535",
		"abc", "8080x", "localhost:", "0", "65536", "-1", "http://127.0.0.1:8080", "a:b:c",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		got, err := parseAddr(raw)
		if err != nil {
			return
		}
		if raw == "" {
			if got != "" {
				t.Fatalf("parseAddr(%q) = %q, want stdio (empty)", raw, got)
			}
			return
		}
		host, portText, err := net.SplitHostPort(got)
		if err != nil {
			t.Fatalf("parseAddr(%q) = %q, which is not host:port: %v", raw, got, err)
		}
		if port, err := strconv.ParseUint(portText, 10, 16); err != nil || port == 0 {
			t.Errorf("parseAddr(%q) = %q, want a port of 1 to 65535", raw, got)
		}
		if host == "" {
			t.Errorf("parseAddr(%q) = %q, want a host", raw, got)
		}
		if again, err := parseAddr(got); err != nil || again != got {
			t.Errorf("parseAddr(%q) = %q, which parses again as %q (%v)", raw, got, again, err)
		}
	})
}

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
	unset, err := loadConfig[moduleSection](moduleFlags(t))
	if err != nil {
		t.Fatal(err)
	}
	var unbound []string
	newModuleCmd().Flags().VisitAll(func(f *pflag.Flag) {
		value := "x"
		if f.Value.Type() == "bool" {
			value = "true"
		}
		got, err := loadConfig[moduleSection](moduleFlags(t, "--"+f.Name+"="+value))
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
	cfg, err := loadConfig[moduleSection](pflag.NewFlagSet("none", pflag.ContinueOnError))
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
			cfg, err := loadConfig[moduleSection](moduleFlags(t, tt.flags...))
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
	cfg, err := loadConfig[moduleSection](moduleFlags(t))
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
	cfg, err := loadConfig[moduleSection](moduleFlags(t))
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
	_, err := loadConfig[moduleSection](moduleFlags(t))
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
	_, err := loadConfig[moduleSection](moduleFlags(t))
	if got := exitCode(err); got != 2 {
		t.Errorf("exitCode = %d (error %v), want 2", got, err)
	}
	if want := filepath.Join(dir, "config.yaml") + " or the TRICORDER_* environment: decode config: "; err == nil || !strings.HasPrefix(err.Error(), want) { //nolint:tricorder // errstrcmp: the message must name the file to fix
		t.Errorf("error = %v, want one starting %q", err, want)
	}
}

// A value that does not decode can come from the environment even when a file was
// read, so the message names both places to look.
func TestConfigDecodeFailureFromEnvNamesFileAndEnv(t *testing.T) {
	dir := isolateConfig(t)
	writeConfig(t, dir, "mcp: {addr: \"8787\"}\n")
	t.Setenv("TRICORDER_MCP_DRAIN", "banana")
	_, err := loadConfig[mcpSection](pflag.NewFlagSet("mcp", pflag.ContinueOnError))
	if got := exitCode(err); got != 2 {
		t.Errorf("exitCode = %d (error %v), want 2", got, err)
	}
	for _, want := range []string{"config.yaml", "TRICORDER_* environment"} {
		if err == nil || !strings.Contains(err.Error(), want) { //nolint:tricorder // errstrcmp: the message must name where to fix the value
			t.Errorf("error = %v, want one naming %q", err, want)
		}
	}
}

// TestDrainEnvNeedsAUnitExceptZero: time.ParseDuration takes a bare 0 but no other
// number without a unit, as docs/mcp-server.md says.
func TestDrainEnvNeedsAUnitExceptZero(t *testing.T) {
	tests := []struct {
		env  string
		code int // want exitCode of the load
	}{
		{"0", 0},
		{"5", 2},
	}
	for _, tt := range tests {
		t.Run(tt.env, func(t *testing.T) {
			isolateConfig(t)
			t.Setenv("TRICORDER_MCP_DRAIN", tt.env)
			cfg, err := loadConfig[mcpSection](pflag.NewFlagSet("mcp", pflag.ContinueOnError))
			if got := exitCode(err); got != tt.code {
				t.Fatalf("exitCode = %d (error %v), want %d", got, err, tt.code)
			}
			if got := cfg.MCP.Drain; got != 0 {
				t.Errorf("drain = %v, want 0", got)
			}
		})
	}
}

// With no file, the environment is the only place a value that does not decode can
// come from: each bound flag has its field's type and the defaults decode.
func TestConfigDecodeFailureFromEnvWithoutFileNamesEnv(t *testing.T) {
	isolateConfig(t)
	t.Setenv("TRICORDER_MCP_DRAIN", "banana")
	_, err := loadConfig[mcpSection](pflag.NewFlagSet("mcp", pflag.ContinueOnError))
	if got := exitCode(err); got != 2 {
		t.Errorf("exitCode = %d (error %v), want 2", got, err)
	}
	if want := "the TRICORDER_* environment: decode config: "; err == nil || !strings.HasPrefix(err.Error(), want) { //nolint:tricorder // errstrcmp: the message must name where to fix the value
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
		{"env", map[string]string{"config.env": "mcp.addr=bogus\n"}, nil, 0, "text"},
		{"dotenv", map[string]string{"config.dotenv": "mcp.addr=bogus\n"}, nil, 0, "text"},
		{"yaml-beside-ini", map[string]string{"config.ini": sarif, "config.yaml": sarif}, nil, 0, "sarif"},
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
			mcp, err := loadConfig[mcpSection](pflag.NewFlagSet("mcp", pflag.ContinueOnError))
			if err == nil {
				err = mcp.MCP.validate()
			}
			if err != nil {
				t.Errorf("tricorder mcp: error = %v, want none", err)
			}
			module, err := loadConfig[moduleSection](moduleFlags(t, tt.flags...))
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

// TestSectionsAreIndependent: each command decodes and validates only its own
// section, so a bad value in the other one cannot stop it.
func TestSectionsAreIndependent(t *testing.T) {
	tests := []struct {
		name    string
		env     string // TRICORDER_MODULE_FORMAT
		file    string
		command string // whose section loads and validates
	}{
		{"a-bad-module-format-leaves-mcp", "xml", "", "mcp"},
		{"undecodable-module-tags-leave-mcp", "", "module: {tags: {a: 1}}\n", "mcp"},
		{"an-undecodable-mcp-addr-leaves-module", "", "mcp: {addr: {a: 1}}\n", "module"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := isolateConfig(t)
			t.Setenv("TRICORDER_MODULE_FORMAT", tt.env)
			if tt.file != "" {
				writeConfig(t, dir, tt.file)
			}
			var err error
			if tt.command == "mcp" {
				var cfg mcpSection
				if cfg, err = loadConfig[mcpSection](pflag.NewFlagSet("mcp", pflag.ContinueOnError)); err == nil {
					err = cfg.MCP.validate()
				}
			} else {
				var cfg moduleSection
				if cfg, err = loadConfig[moduleSection](moduleFlags(t)); err == nil {
					err = cfg.Module.validate()
				}
			}
			if err != nil {
				t.Errorf("tricorder %s: error = %v, want none", tt.command, err)
			}
		})
	}
}

// TestExampleConfigLoads holds docs/examples/config.yaml to what it shows: both
// sections load and validate, with the file's values.
func TestExampleConfigLoads(t *testing.T) {
	example, err := os.ReadFile(filepath.Join("..", "..", "docs", "examples", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	writeConfig(t, isolateConfig(t), string(example))
	mcp, err := loadConfig[mcpSection](pflag.NewFlagSet("mcp", pflag.ContinueOnError))
	if err != nil {
		t.Fatal(err)
	}
	if err := mcp.MCP.validate(); err != nil {
		t.Error(err)
	}
	if want := (mcpConfig{Drain: 5 * time.Second}); mcp.MCP != want {
		t.Errorf("mcp = %+v, want %+v", mcp.MCP, want)
	}
	module, err := loadConfig[moduleSection](moduleFlags(t))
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
