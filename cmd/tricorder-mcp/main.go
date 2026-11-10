package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// usageError is a mistake in the command line: exit status 2.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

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
// 0 for none, 2 for a usage error, 1 for every other failure.
func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if _, ok := errors.AsType[usageError](err); ok { //nolint:errcheck // false positive: AsType's second result is a bool
		return 2
	}
	return 1
}

// reportError prints err once (go-standards §6.3): as {"message": "<error>"} on
// stdout when the command that ran is in JSON mode, and as "tricorder-mcp: <error>"
// on stderr otherwise. A flag error pflag raises before it reaches --json is printed
// as text: --json was not parsed yet. An httpError is an Error event on stdout, the
// event stream of the server over HTTP. It returns a failed write.
func reportError(ctx context.Context, ran *cobra.Command, err error) error {
	if err == nil {
		return nil
	}
	if he, ok := errors.AsType[httpError](err); ok {
		slog.New(eventHandler(ran.OutOrStdout(), transportHTTP)).ErrorContext(ctx, "server stopped with error", "error", he.err)
		return nil
	}
	if f := ran.Flags().Lookup("json"); f != nil && f.Value.String() == "true" {
		return writeJSON(ran.OutOrStdout(), struct {
			Message string `json:"message"`
		}{err.Error()})
	}
	_, werr := fmt.Fprintf(ran.ErrOrStderr(), "tricorder-mcp: %v\n", err)
	return werr
}

// writeJSON writes v as indented JSON, the shape of every --json output (go-standards §6.1).
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// noArgs is the Args of every command: none take arguments.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageError{fmt.Errorf("unexpected argument %q; %s takes no arguments", args[0], cmd.CommandPath())}
	}
	return nil
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tricorder-mcp",
		Short: "Serve go-tricorder's Agent Skills over MCP",
		Long: `tricorder-mcp serves go-tricorder's Agent Skills (tricorder-lint, go-standards and
use-modern-go) to MCP clients, as the MCP Skills extension defines: skills/list,
skills/get, and every skill file as a skill:// resource.

It speaks MCP over stdio. Set TRICORDER_MCP_ADDR to serve Streamable HTTP at
/mcp instead: a bare port or ":port" listens on 127.0.0.1, and host:port listens
on that host. The listener is plaintext; terminate TLS in front of it when it is
exposed. SIGINT or SIGTERM stops the server after in-flight requests finish.

  tricorder-mcp
  TRICORDER_MCP_ADDR=8080 tricorder-mcp`,
		Example: `  tricorder-mcp
  TRICORDER_MCP_ADDR=127.0.0.1:8080 tricorder-mcp
  tricorder-mcp version`,
		Args:              noArgs,
		SilenceUsage:      true,
		SilenceErrors:     true, // execute prints a failure once, as text or as JSON (go-standards §6.3)
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd)
		},
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	cmd.AddCommand(newVersionCmd())
	return cmd
}
