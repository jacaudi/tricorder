package main

import (
	"cmp"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules"
)

const (
	// addrEnv selects Streamable HTTP and the address it listens on. Unset, the
	// server speaks MCP over stdio.
	addrEnv = "TRICORDER_MCP_ADDR"

	// loopbackHost is the host a bare port gets: a plaintext listener is reachable
	// from this machine only unless the operator names another host.
	loopbackHost = "127.0.0.1"
)

// mcpConfig is the mcp section: tricorder mcp's settings.
type mcpConfig struct {
	Addr  string        `mapstructure:"addr"`
	Drain time.Duration `mapstructure:"drain"`
}

// moduleConfig is the module section: tricorder module's settings.
type moduleConfig struct {
	Tags    []string `mapstructure:"tags"`
	Disable []string `mapstructure:"disable"`
	Format  string   `mapstructure:"format"`
}

// mcpSection and moduleSection are what mcp and module each decode: their own
// section of the config and nothing else.
type (
	mcpSection struct {
		MCP mcpConfig `mapstructure:"mcp"`
	}
	moduleSection struct {
		Module moduleConfig `mapstructure:"module"`
	}
)

// loadConfig resolves T, one command's section of the config, by go-standards
// §10.3: flags, then TRICORDER_* variables, then a file named config in the working
// directory, then the defaults. Only T's keys are decoded, so a bad value in another
// command's section cannot stop this one. The file is config.yaml, config.yml,
// config.json or config.toml; any other config.* file is not tricorder's and counts
// as none. A config file that cannot be read or parsed is a plain error; a value
// that does not decode is a usageError. When a file was read, its message names the
// file and the TRICORDER_* environment, either of which the value came from;
// otherwise it names the environment alone, the only source left: each bound flag
// has its field's type and the defaults decode.
func loadConfig[T any](flags *pflag.FlagSet) (T, error) {
	var cfg T
	v := newViper()
	v.SetConfigName("config")
	v.AddConfigPath(".")
	file := ""
	switch err := v.ReadInConfig(); {
	case !readable(v.ConfigFileUsed()):
		// No file, or one that is not tricorder's: Viper searches the readable formats
		// first, so none exists. Drop whatever the other file set.
		v = newViper()
	case err != nil:
		return cfg, fmt.Errorf("read config %s: %w", v.ConfigFileUsed(), err)
	default:
		file = v.ConfigFileUsed()
	}
	for key, flag := range map[string]string{"module.tags": "tags", "module.disable": "disable", "module.format": "format"} {
		if f := flags.Lookup(flag); f != nil {
			if err := v.BindPFlag(key, f); err != nil {
				return cfg, fmt.Errorf("bind --%s: %w", flag, err)
			}
		}
	}
	hook := viper.DecodeHook(mapstructure.ComposeDecodeHookFunc(
		mapstructure.TextUnmarshallerHookFunc(),
		mapstructure.StringToTimeDurationHookFunc(),
		mapstructure.StringToSliceHookFunc(","), // DecodeHook replaces Viper's defaults; keep TRICORDER_MODULE_TAGS=a,b → [a b]
	))
	if err := v.Unmarshal(&cfg, hook); err != nil {
		if file != "" {
			return cfg, usageError{fmt.Errorf("%s or the TRICORDER_* environment: decode config: %w", file, err)}
		}
		return cfg, usageError{fmt.Errorf("the TRICORDER_* environment: decode config: %w", err)}
	}
	return cfg, nil
}

// newViper returns a Viper with tricorder's environment and defaults, and no file.
func newViper() *viper.Viper {
	// ExperimentalBindStruct makes Unmarshal read every struct key from the environment,
	// even one with no default; plain viper.New() silently drops env-only keys.
	v := viper.NewWithOptions(viper.ExperimentalBindStruct())
	v.SetEnvPrefix("TRICORDER")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // TRICORDER_MODULE_TAGS overrides module.tags
	v.AutomaticEnv()
	v.SetDefault("mcp.drain", "0s")
	v.SetDefault("module.format", modcheck.FormatText)
	return v
}

// readable reports whether file is one tricorder reads: its extension is json, toml,
// yaml or yml. Those come first in Viper 1.21's search (viper.go SupportedExts), so
// a properties, hcl, tfvars, dotenv, env or ini file it finds never hides one.
func readable(file string) bool {
	return slices.Contains([]string{"json", "toml", "yaml", "yml"}, strings.TrimPrefix(filepath.Ext(file), "."))
}

// validate reports every problem of the mcp section at once.
func (c mcpConfig) validate() error {
	_, err := parseAddr(c.Addr)
	if c.Drain < 0 {
		err = errors.Join(err, fmt.Errorf("TRICORDER_MCP_DRAIN (mcp.drain) %s: want a duration of 0s or more, such as 5s", c.Drain))
	}
	return err
}

// validate reports every problem of the module section at once.
func (c moduleConfig) validate() error {
	var errs []error
	if !slices.Contains(modcheck.Formats(), c.Format) {
		errs = append(errs, fmt.Errorf("unknown format %q (from --format, TRICORDER_MODULE_FORMAT or module.format); use one of: %s", c.Format, strings.Join(modcheck.Formats(), ", ")))
	}
	if err := modcheck.CheckDisabled(modrules.All(), c.Disable); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// parseAddr turns the value of TRICORDER_MCP_ADDR (mcp.addr) into a listen address:
// "" for stdio, otherwise host:port, where a bare port or ":port" listens on loopback.
func parseAddr(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}
	hostPort := raw
	if !strings.Contains(raw, ":") {
		hostPort = ":" + raw
	}
	host, portText, err := net.SplitHostPort(hostPort)
	if err == nil {
		var port uint64
		if port, err = strconv.ParseUint(portText, 10, 16); err == nil && port == 0 {
			err = errors.New("port must be 1 to 65535")
		}
	}
	if err != nil {
		return "", fmt.Errorf("%s (mcp.addr) %q: want [host:]port, such as 8080 or 127.0.0.1:8080: %w", addrEnv, raw, err)
	}
	return net.JoinHostPort(cmp.Or(host, loopbackHost), portText), nil
}
