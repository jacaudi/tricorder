package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/jacaudi/tricorder/internal/skills"
	"github.com/jacaudi/tricorder/internal/skillserver"
)

const (
	// httpPath is where Streamable HTTP serves the MCP endpoint.
	httpPath = "/mcp"

	// shutdownGrace bounds how long in-flight requests get to finish after a signal.
	shutdownGrace = 10 * time.Second
)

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
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(cmd)
		},
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	cmd.AddCommand(newVersionCmd())
	return cmd
}

// run reads the config, then serves until the client leaves (stdio) or a signal
// arrives. Logs go to stdout as JSON, the event stream (go-standards §7), except
// over stdio, where stdout carries the protocol and the logs go to stderr.
func run(cmd *cobra.Command) error {
	addr, err := parseAddr(os.Getenv(addrEnv))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	transport, logOut := "stdio", cmd.ErrOrStderr()
	if addr != "" {
		transport, logOut = "http", cmd.OutOrStdout()
	}
	handler := slog.NewJSONHandler(logOut, nil).WithAttrs([]slog.Attr{slog.String("transport", transport)})
	logger := slog.New(handler)
	srv, err := skillserver.New(skills.FS, currentVersion().Version, slog.New(warnAndUp{handler}))
	if err != nil {
		return err
	}
	if addr == "" {
		return serveStdio(ctx, srv, cmd.InOrStdin(), cmd.OutOrStdout(), logger)
	}
	return serveHTTP(ctx, stop, srv, addr, logger)
}

// warnAndUp hands a handler only the Warn and Error records. The SDK logs each
// connection of a stateless server at Info, which would be three lines per request.
type warnAndUp struct{ slog.Handler }

func (wu warnAndUp) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelWarn && wu.Handler.Enabled(ctx, level)
}

// WithAttrs and WithGroup keep the filter: the embedded handler's own would return
// the unwrapped one, and Logger.With would lose it.
func (wu warnAndUp) WithAttrs(attrs []slog.Attr) slog.Handler {
	return warnAndUp{wu.Handler.WithAttrs(attrs)}
}

func (wu warnAndUp) WithGroup(name string) slog.Handler {
	return warnAndUp{wu.Handler.WithGroup(name)}
}

// nopWriteCloser gives a Writer the Close an mcp.IOTransport wants; the process
// owns stdout, not the transport.
type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// serveStdio serves one MCP session on in and out until the client closes its end
// or ctx is cancelled, which is a clean stop. It is mcp.Server.Run without its
// Error record for that cancellation: the log is not told of an ordinary signal.
func serveStdio(ctx context.Context, srv *mcp.Server, in io.Reader, out io.Writer, logger *slog.Logger) error {
	logger.InfoContext(ctx, "serving MCP over stdio")
	ss, err := srv.Connect(ctx, &mcp.IOTransport{Reader: io.NopCloser(in), Writer: nopWriteCloser{out}}, nil)
	if err != nil {
		return fmt.Errorf("serve stdio: %w", err)
	}
	ended := make(chan error, 1)
	go func() { ended <- ss.Wait() }()
	select {
	case <-ctx.Done():
		closeErr := ss.Close()
		<-ended
		if closeErr != nil {
			return fmt.Errorf("close stdio session: %w", closeErr)
		}
		return nil
	case err := <-ended:
		if err != nil {
			return fmt.Errorf("serve stdio: %w", err)
		}
		return nil
	}
}

// serveHTTP serves srv over Streamable HTTP on addr until ctx is cancelled, then
// shuts down in the order of go-standards §13.1: stop the listener, drain in-flight
// requests within shutdownGrace, and return. stop restores default signal handling
// once the first signal arrived, so a second one ends a stuck drain.
//
// The listener is plaintext on purpose: the default host is loopback, and an
// operator who exposes the port terminates TLS in front of it.
func serveHTTP(ctx context.Context, stop context.CancelFunc, srv *mcp.Server, addr string, logger *slog.Logger) error {
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	mux := http.NewServeMux()
	mux.Handle(httpPath, skillserver.HTTPHandler(srv, logger))
	hs := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- hs.Serve(ln) }() //nolint:forbidigo // loopback by default; TLS is terminated at an ingress when exposed (go-standards §15)
	logger.InfoContext(ctx, "serving MCP over Streamable HTTP", "addr", ln.Addr().String(), "path", httpPath)

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}
	stop()
	// ctx is already cancelled; WithoutCancel keeps its values so the drain gets its full grace.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownGrace)
	defer cancel()
	if err := hs.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	logger.InfoContext(shutdownCtx, "server stopped")
	return nil
}
