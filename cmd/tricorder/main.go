package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jacaudi/tricorder/internal/modcheck"
)

// The defaults before -ldflags -X injection or the build info fills them in.
const (
	devVersion = "dev"
	unknown    = "unknown"
)

// Set by -ldflags -X (go-standards §9.2).
var (
	version = devVersion
	commit  = unknown
	date    = unknown
)

// errFindings is what a module run that reported findings returns. execute does
// not print it: the findings already are the report.
var errFindings = errors.New("findings reported")

// usageError is a mistake in the command line or the config: exit status 2.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// jsonModeError is a failure of a command whose config resolved to JSON output:
// reportError prints it as JSON whatever the flags say.
type jsonModeError struct{ err error }

func (e jsonModeError) Error() string { return e.err.Error() }
func (e jsonModeError) Unwrap() error { return e.err }

func main() {
	os.Exit(exitCode(execute(context.Background(), newRootCmd())))
}

// execute runs cmd and prints a failure once. It returns the error for exitCode,
// joined with any failure to print it.
func execute(ctx context.Context, cmd *cobra.Command) error {
	ran, err := cmd.ExecuteContextC(ctx)
	return errors.Join(err, reportError(ctx, ran, err))
}

// exitCode maps the error a run returned to the exit status (go-standards §6.3):
// 0 for none, 2 for a usage error, 1 for errFindings and every other failure.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if _, ok := errors.AsType[usageError](err); ok {
		return 2
	}
	return 1
}

// reportError prints err once (go-standards §6.3). It prints nothing for
// errFindings: the findings already are the report. An httpError is an Error
// event on stdout, the event stream of the server over HTTP. A jsonModeError, a
// failure after the config resolved to JSON, is {"message": "<error>"} on stdout.
// Any other error (the config did not resolve, or validation failed before the
// format was known) is that JSON too when the command's --json or --format json
// flag asks for it, and "tricorder: <error>" on stderr otherwise. A flag error pflag raises before it
// reaches --json is printed as text: --json was not parsed yet. It returns a
// failed write.
func reportError(ctx context.Context, ran *cobra.Command, err error) error {
	if err == nil || errors.Is(err, errFindings) {
		return nil
	}
	if he, ok := errors.AsType[httpError](err); ok {
		slog.New(eventHandler(ran.OutOrStdout(), transportHTTP)).ErrorContext(ctx, "server stopped with error", "error", he.err)
		return nil
	}
	_, jsonMode := errors.AsType[jsonModeError](err)
	if jsonMode || flagValue(ran, "json") == "true" || flagValue(ran, "format") == modcheck.FormatJSON {
		return modcheck.EncodeJSON(ran.OutOrStdout(), struct {
			Message string `json:"message"`
		}{err.Error()})
	}
	_, werr := fmt.Fprintf(ran.ErrOrStderr(), "tricorder: %v\n", err)
	return werr
}

// flagValue returns the value of cmd's flag, or "" when it has none by that name.
func flagValue(cmd *cobra.Command, name string) string {
	if f := cmd.Flags().Lookup(name); f != nil {
		return f.Value.String()
	}
	return ""
}

// noArgs is the Args of every command: none take arguments. Cobra's legacyArgs
// would reject an argument to the root as a plain error (exit 1, not a usage
// error) and accept one to a command without subcommands (D235). Like legacyArgs,
// it suggests the subcommands close to the argument, in cobra's findSuggestions text.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	msg := fmt.Sprintf("unexpected argument %q; %s takes no arguments", args[0], cmd.CommandPath())
	if names := cmd.SuggestionsFor(args[0]); len(names) > 0 && !cmd.DisableSuggestions {
		msg += "\n\nDid you mean this?\n\t" + strings.Join(names, "\n\t") + "\n"
	}
	return usageError{errors.New(msg)}
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tricorder",
		Short: "Lint Go modules and serve tricorder's Agent Skills",
		Long: `tricorder checks a Go module against tricorder's module-wide rules (tricorder
module), serves tricorder's Agent Skills over MCP (tricorder mcp) and prints its
version (tricorder version). Settings come from flags, then TRICORDER_*
environment variables, then a config file in the working directory (config.yaml,
config.yml, config.json or config.toml; every other config.* file is ignored),
then the defaults.`,
		Example: `  tricorder module --tags integration,e2e
  tricorder mcp
  tricorder version --json`,
		Args:              noArgs,
		SilenceUsage:      true,
		SilenceErrors:     true, // execute prints a failure once, as text or as JSON (go-standards §6.3)
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		// Cobra's default, which only its unexported findSuggestions sets.
		SuggestionsMinimumDistance: 2,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	cmd.AddCommand(newMCPCmd(), newModuleCmd(), newVersionCmd())
	// Cobra's help command keeps its text and completion; RunE, which cobra runs in
	// preference to Run, replaces its run.
	cmd.InitDefaultHelpCmd()
	for _, sub := range cmd.Commands() {
		if sub.Name() == "help" {
			sub.RunE = helpRun
		}
	}
	return cmd
}

// helpRun is the run of tricorder help: cobra's, except that an unknown topic is a
// usage error where cobra's prints the root's usage and exits 0.
// It skips cobra's passing of the context to topic and its InitDefaultVersionFlag:
// safe while the root sets no Version and no help template reads the context.
func helpRun(cmd *cobra.Command, args []string) error {
	topic, rest, err := cmd.Root().Find(args)
	if err != nil || len(rest) > 0 {
		return usageError{fmt.Errorf("unknown help topic %q", strings.Join(args, " "))}
	}
	topic.InitDefaultHelpFlag() // as cobra's does, so the topic's help lists -h, --help
	return topic.Help()
}
