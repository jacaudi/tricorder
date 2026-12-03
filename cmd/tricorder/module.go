package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules"
)

func newModuleCmd() *cobra.Command {
	var (
		cfg    moduleConfig
		asJSON bool
	)
	cmd := &cobra.Command{
		Use:   "module",
		Short: "Check a Go module against tricorder's module-wide rules",
		Long: `tricorder module loads the whole Go module in the working directory, test files
and test variants included, and runs the module-wide rules over it: the checks a
one-package linter cannot make, such as counting an interface's implementations
across packages. It takes no arguments; run it inside the module.

A finding is suppressed with a //tricorder:ignore <rule> // <why> directive,
trailing the reported line or alone on the line above it. The reason is required.

Each flag but --json also reads TRICORDER_MODULE_<FLAG> and module.<flag> in a
config.yaml, config.yml, config.json or config.toml in the working directory; a
flag wins over the variable, and the variable over the file.

Exit status: 0 no findings, 1 findings, a failure to load the module or an
unreadable or unparsable config file, 2 a usage error.

  tricorder module --tags integration,e2e
  tricorder module --format sarif > tricorder-module.sarif`,
		Example: `  tricorder module --tags integration,e2e
  tricorder module --format sarif > tricorder-module.sarif
  tricorder module --disable geninst`,
		Args: noArgs,
		PreRunE: func(cmd *cobra.Command, _ []string) error {
			loaded, err := loadConfig[moduleSection](cmd.Flags())
			if err != nil {
				return err
			}
			cfg = loaded.Module
			if err := cfg.validate(); err != nil {
				return inJSONMode(cfg, usageError{err})
			}
			if asJSON {
				if cmd.Flags().Changed("format") && cfg.Format != modcheck.FormatJSON {
					return usageError{fmt.Errorf("--json and --format %s disagree; give one", cfg.Format)}
				}
				cfg.Format = modcheck.FormatJSON
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			m, err := modcheck.Load(cmd.Context(), ".", cfg.Tags)
			if err != nil {
				return inJSONMode(cfg, err)
			}
			findings, err := modcheck.Report(m, modrules.All(), cfg.Disable)
			if err != nil {
				return inJSONMode(cfg, err)
			}
			if err := modcheck.Write(cmd.OutOrStdout(), m, findings, cfg.Format, currentVersion().Version); err != nil {
				return inJSONMode(cfg, err)
			}
			if len(findings) > 0 {
				return errFindings
			}
			return nil
		},
	}
	cmd.Flags().StringSlice("tags", nil, "build tags to load the module with, comma separated; use your linter's run.build-tags")
	cmd.Flags().StringSlice("disable", nil, "rules to switch off, comma separated (the ignore checks cannot be switched off)")
	cmd.Flags().String("format", modcheck.FormatText, "output format: "+strings.Join(modcheck.Formats(), ", "))
	cmd.Flags().BoolVar(&asJSON, "json", false, "shorthand for --format json")
	return cmd
}

// inJSONMode marks err as a failure in JSON mode when cfg resolved to JSON output.
func inJSONMode(cfg moduleConfig, err error) error {
	if cfg.Format == modcheck.FormatJSON {
		return jsonModeError{err}
	}
	return err
}
