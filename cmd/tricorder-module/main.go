package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jacaudi/tricorder/internal/modcheck"
	"github.com/jacaudi/tricorder/internal/modrules"
)

// The defaults before -ldflags -X injection or the build info fills them in.
const (
	devVersion = "dev"
	unknown    = "unknown"
)

// Set by -ldflags -X (personal Go standards §9.2).
var (
	version = devVersion
	commit  = unknown
	date    = unknown
)

// errFindings is what a run that reported findings returns. execute does not
// print it: the findings already are the report.
var errFindings = errors.New("findings reported")

// usageError is a mistake in the command line, exit status 2 (D237).
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

func main() {
	os.Exit(exitCode(execute(context.Background(), newRootCmd())))
}

// execute runs cmd and prints a failure once. It returns the error for
// exitCode, joined with any failure to print it.
func execute(ctx context.Context, cmd *cobra.Command) error {
	ran, err := cmd.ExecuteContextC(ctx)
	return errors.Join(err, reportError(ran, err))
}

// exitCode maps the error a run returned to the exit status (D237): 0 for
// none, 2 for a usage error, and 1 for errFindings and every failure.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	// AsType's first result is the matched error, not a dropped error return.
	if _, ok := errors.AsType[usageError](err); ok { //nolint:errcheck // false positive: nothing is dropped
		return 2
	}
	return 1
}

// reportError prints err once, as {"message": "<error>"} on stdout when the
// command that ran is in JSON mode and as "tricorder-module: <error>" on
// stderr otherwise (D237). It prints nothing for errFindings: the findings
// already are the report. A flag error pflag raises before it reaches --json
// is printed as text: --json was not parsed yet. It returns a failed write.
func reportError(ran *cobra.Command, err error) error {
	if err == nil || errors.Is(err, errFindings) {
		return nil
	}
	if jsonMode(ran) {
		return writeJSON(ran.OutOrStdout(), struct {
			Message string `json:"message"`
		}{err.Error()})
	}
	_, werr := fmt.Fprintf(ran.ErrOrStderr(), "tricorder-module: %v\n", err)
	return werr
}

// jsonMode reports whether cmd was asked for JSON: its --json flag, or
// --format json. A command without the flag is not.
func jsonMode(cmd *cobra.Command) bool {
	return flagValue(cmd, "json") == "true" || flagValue(cmd, "format") == modcheck.FormatJSON
}

// flagValue returns the value of cmd's flag, or "" when it has none by that name.
func flagValue(cmd *cobra.Command, name string) string {
	if f := cmd.Flags().Lookup(name); f != nil {
		return f.Value.String()
	}
	return ""
}

// writeJSON writes v as JSON indented by two spaces (personal Go standards
// §6.1), leaving <, > and & as written.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// noArgs is the Args of every command: none take arguments, and Cobra's own
// legacy check would let one through on a command with subcommands (D235).
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageError{fmt.Errorf("unexpected argument %q; %s takes no arguments", args[0], cmd.CommandPath())}
	}
	return nil
}

func newRootCmd() *cobra.Command {
	var (
		tags     []string
		disabled []string
		format   string
		asJSON   bool
	)
	formats := []string{modcheck.FormatText, modcheck.FormatJSON, modcheck.FormatSARIF}
	cmd := &cobra.Command{
		Use:   "tricorder-module",
		Short: "Check a Go module against go-tricorder's module-wide rules",
		Long: `tricorder-module loads the whole Go module in the working directory, test files
and test variants included, and runs the module-wide rules over it: the checks a
one-package linter cannot make, such as counting an interface's implementations
across packages. It takes no arguments; run it inside the module.

A finding is suppressed with a //tricorder:ignore <rule> // <why> directive,
trailing the reported line or alone on the line above it. The reason is required.

Exit status: 0 no findings, 1 findings or a failure to load the module, 2 a
usage error.

  tricorder-module --tags integration,e2e
  tricorder-module --format sarif > tricorder-module.sarif`,
		Example: `  tricorder-module --tags integration,e2e
  tricorder-module --format sarif > tricorder-module.sarif
  tricorder-module --disable geninst`,
		Args:              noArgs,
		SilenceUsage:      true,
		SilenceErrors:     true,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		PreRunE: func(cmd *cobra.Command, _ []string) error {
			if !slices.Contains(formats, format) {
				return usageError{fmt.Errorf("unknown --format %q; use one of: %s", format, strings.Join(formats, ", "))}
			}
			if asJSON {
				if cmd.Flags().Changed("format") && format != modcheck.FormatJSON {
					return usageError{fmt.Errorf("--json and --format %s disagree; give one", format)}
				}
				format = modcheck.FormatJSON
			}
			if err := modcheck.CheckDisabled(modrules.All(), disabled); err != nil {
				return usageError{err}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			m, err := modcheck.Load(cmd.Context(), ".", tags)
			if err != nil {
				return err
			}
			findings, err := modcheck.Report(m, modrules.All(), disabled)
			if err != nil {
				return err
			}
			if err := modcheck.Write(cmd.OutOrStdout(), m, findings, format, currentVersion().Version); err != nil {
				return err
			}
			if len(findings) > 0 {
				return errFindings
			}
			return nil
		},
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "build tags to load the module with, comma separated; use your linter's run.build-tags")
	cmd.Flags().StringSliceVar(&disabled, "disable", nil, "rules to switch off, comma separated (the ignore checks cannot be switched off)")
	cmd.Flags().StringVar(&format, "format", modcheck.FormatText, "output format: "+strings.Join(formats, ", "))
	cmd.Flags().BoolVar(&asJSON, "json", false, "shorthand for --format json")
	cmd.AddCommand(newVersionCmd())
	return cmd
}
