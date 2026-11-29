package plugin

import (
	"fmt"
	"strconv"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/jacaudi/tricorder/internal/analyzers"
	"github.com/jacaudi/tricorder/internal/analyzers/libloglevel"
)

// Name is the linter name golangci-lint reports for every tricorder rule.
const Name = "tricorder"

// Settings is the tricorder block under linters.settings.custom.tricorder.settings.
type Settings struct {
	// Disable lists rule IDs to switch off. An unknown ID is an error.
	Disable []string `json:"disable"`
	// Application makes a package in an internal directory of its module
	// application code, which libloglevel does not check (go-standards §7).
	Application bool `json:"application"`
}

//nolint:gochecknoinits // module plugins register only via package init; golangci-lint custom blank-imports this package (go-standards §5.4, D26)
func init() {
	register.Plugin(Name, New)
}

// New decodes the plugin settings and returns the tricorder linter plugin.
//
//nolint:ireturn // signature fixed by register.NewPlugin (D28)
func New(conf any) (register.LinterPlugin, error) {
	settings, err := register.DecodeSettings[Settings](conf)
	if err != nil {
		return nil, fmt.Errorf("tricorder: decode settings: %w", err)
	}
	return &linterPlugin{settings: settings}, nil
}

type linterPlugin struct {
	settings Settings
}

// BuildAnalyzers returns every tricorder analyzer except the disabled ones.
func (p *linterPlugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	if err := libloglevel.Analyzer.Flags.Set("application", strconv.FormatBool(p.settings.Application)); err != nil {
		return nil, fmt.Errorf("build analyzers: %w", err)
	}
	selected, err := analyzers.Select(p.settings.Disable)
	if err != nil {
		return nil, fmt.Errorf("build analyzers: %w", err)
	}
	return selected, nil
}

// GetLoadMode requests full type information; every rule needs it.
func (p *linterPlugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
