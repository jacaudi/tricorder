package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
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

	transport, logOut := transportStdio, cmd.ErrOrStderr()
	if addr != "" {
		transport, logOut = transportHTTP, cmd.OutOrStdout()
	}
	err = serve(ctx, stop, cmd, addr, slog.New(eventHandler(logOut, transport)))
	if err != nil && addr != "" {
		return httpError{err}
	}
	return err
}

const (
	transportStdio = "stdio"
	transportHTTP  = "http"
)

// eventHandler writes JSON records to w, each tagged with the transport.
func eventHandler(w io.Writer, transport string) slog.Handler {
	return slog.NewJSONHandler(w, nil).WithAttrs([]slog.Attr{slog.String("transport", transport)})
}

// httpError is a failure of the server over HTTP. Stdout is the event stream there
// (twelve-factor XI), so execute reports it as an Error event and not as text on stderr.
type httpError struct{ err error }

func (e httpError) Error() string { return e.err.Error() }
func (e httpError) Unwrap() error { return e.err }

// serve builds the server and runs it on stdio, or over HTTP at addr when it is not
// empty.
func serve(ctx context.Context, stop context.CancelFunc, cmd *cobra.Command, addr string, logger *slog.Logger) error {
	srv, err := skillserver.New(skills.FS, currentVersion().Version, slog.New(warnAndUp{logger.Handler()}))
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
// shuts down by the steps of go-standards §13.1 that apply to this server: stop the
// listener (step 3), drain in-flight requests within shutdownGrace (steps 4 and 6)
// and exit (7). The others do not apply in v1: there is no readiness state to mark
// NOT READY and no drain delay (steps 1 and 2), because the server is stateless and
// exposes no health endpoint, and no background work to cancel (step 5). stop
// restores default signal handling once the first signal arrived, so a second one
// ends a stuck drain.
//
// The listener is plaintext on purpose: the default host is loopback, and an
// operator who exposes the port terminates TLS in front of it. Off loopback it logs
// a Warn, because the endpoint has no authentication either.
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
	if beyondLoopback(ln.Addr().String()) {
		logger.WarnContext(ctx, "listening beyond loopback: the endpoint is plaintext and has no authentication; terminate TLS and authenticate in front of it", "addr", ln.Addr().String())
	}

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

// beyondLoopback reports whether a listener bound to addr, a host:port, is reachable
// from anything but this machine. An address it cannot parse counts as beyond.
func beyondLoopback(addr string) bool {
	ap, err := netip.ParseAddrPort(addr)
	return err != nil || !ap.Addr().IsLoopback()
}
