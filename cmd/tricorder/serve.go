package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/KimMachineGun/automemlimit/memlimit"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/jacaudi/tricorder/internal/skills"
	"github.com/jacaudi/tricorder/internal/skillserver"
)

const (
	// httpPath is where Streamable HTTP serves the MCP endpoint.
	httpPath = "/mcp"

	// shutdownGrace bounds how long in-flight requests get to finish after a signal,
	// or after a stdio client closes stdin.
	shutdownGrace = 10 * time.Second
)

// run serves on cfg's address, mcp.addr, until the client leaves (stdio) or a signal
// arrives. Logs go to stdout as JSON, the event stream (go-standards §7), except
// over stdio, where stdout carries the protocol and the logs go to stderr.
func run(cmd *cobra.Command, cfg mcpConfig) error {
	var err error
	if cfg.Addr, err = parseAddr(cfg.Addr); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	transport, logOut := transportStdio, cmd.ErrOrStderr()
	if cfg.Addr != "" {
		transport, logOut = transportHTTP, cmd.OutOrStdout()
	}
	logger := slog.New(eventHandler(logOut, transport))
	if err = setMemLimit(cfg.Addr != "", logger, memlimit.FromCgroup); err == nil {
		err = serve(ctx, stop, cmd, cfg, logger)
	}
	if err != nil && cfg.Addr != "" {
		return httpError{err}
	}
	return err
}

// setMemLimit sets GOMEMLIMIT to 90% of p's limit when the server is a service, over
// HTTP; over stdio it is a client-started desktop process and sets none (Go GC guide,
// "Suggested uses"). No cgroup to read, as on macOS, means no limit. GOMEMLIMIT or
// AUTOMEMLIMIT in the environment overrides it. It logs the limit in effect at Info;
// an error it returns, run reports.
func setMemLimit(httpMode bool, logger *slog.Logger, p memlimit.Provider) error {
	if !httpMode {
		return nil
	}
	// No memlimit.WithLogger: it would log the error run reports (go-standards §4.4).
	if _, err := memlimit.Set(memlimit.WithProvider(p)); err != nil && !errors.Is(err, memlimit.ErrCgroupsNotSupported) && !errors.Is(err, memlimit.ErrNoCgroup) {
		return err
	}
	logger.Info("memory limit", "gomemlimit", debug.SetMemoryLimit(-1))
	return nil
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

// serve builds the server and runs it on stdio, or over HTTP when cfg.Addr, already
// parsed, is not empty.
func serve(ctx context.Context, stop context.CancelFunc, cmd *cobra.Command, cfg mcpConfig, logger *slog.Logger) error {
	srv, err := skillserver.New(skills.FS, currentVersion().Version, slog.New(warnAndUp{logger.Handler()}))
	if err != nil {
		return err
	}
	if cfg.Addr == "" {
		logger.InfoContext(ctx, "serving MCP over stdio")
		return serveStdio(ctx, stop, srv, cmd.InOrStdin(), cmd.OutOrStdout())
	}
	return serveHTTP(ctx, stop, srv, cfg, logger)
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

// stdioDrain sits between stdio and the SDK and holds the client's EOF until every
// call it read has been answered, grace passes or done closes. A stdio client
// closes stdin and then waits for the server to exit (MCP lifecycle, shutdown),
// but go-sdk v1.9.0 cancels the calls in flight when it reads EOF and drops their
// replies. A call is noted before the SDK sees its line, so no reply can outrun it.
type stdioDrain struct {
	in    io.Reader
	out   io.Writer
	grace time.Duration
	done  <-chan struct{}
	tail  []byte // read, but its line not yet ended

	mu        sync.Mutex
	pending   map[jsonrpc.ID]int  // call id: calls read minus responses written
	cancelled map[jsonrpc.ID]bool // calls the client cancelled while open, no longer counted
	drained   chan struct{}       // closed when pending empties while an EOF waits
}

func (d *stdioDrain) Read(p []byte) (int, error) {
	n, err := d.in.Read(p)
	d.mu.Lock()
	d.tail = append(d.tail, p[:n]...)
	for {
		line, rest, ok := bytes.Cut(d.tail, []byte{'\n'})
		if !ok {
			break
		}
		d.note(line, 1)
		d.tail = rest
	}
	if !errors.Is(err, io.EOF) {
		d.mu.Unlock()
		return n, err
	}
	if n > 0 {
		d.mu.Unlock()
		return n, nil // these bytes first; the next Read meets EOF again (io.Reader)
	}
	// A last line with no newline went to the SDK already, so its reply may have
	// been written first: the count goes to zero either way.
	d.note(d.tail, 1)
	d.tail = nil
	if len(d.pending) == 0 {
		d.mu.Unlock()
		return 0, io.EOF
	}
	d.drained = make(chan struct{})
	drained := d.drained
	d.mu.Unlock()
	timer := time.NewTimer(d.grace)
	defer timer.Stop()
	select {
	case <-drained:
	case <-timer.C:
	case <-d.done:
	}
	return 0, io.EOF
}

// Write relies on go-sdk v1.9.0 writing each message, or batch, as one line in one
// call (ioConn.Write), and on every call read getting a reply unless the client
// cancelled it (see cancel). Recheck both on an SDK upgrade.
func (d *stdioDrain) Write(p []byte) (int, error) {
	n, err := d.out.Write(p)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.note(p, -1)
	if len(d.pending) == 0 && d.drained != nil {
		close(d.drained)
		d.drained = nil
	}
	return n, err
}

// note adds delta to the count of each call in line, decoded the way go-sdk
// decodes it: one message, or a batch (accepted before protocol 2025-06-18).
// +1 for each call read, -1 for each response written. It expects d.mu held.
func (d *stdioDrain) note(line []byte, delta int) {
	var raws []json.RawMessage
	if json.Unmarshal(line, &raws) != nil {
		raws = []json.RawMessage{line}
	}
	for _, raw := range raws {
		msg, err := jsonrpc.DecodeMessage(raw)
		if err != nil {
			continue // the SDK rejects it too
		}
		var id jsonrpc.ID // stays invalid for a notification, a client's response, or the server's own request
		var cancel json.RawMessage
		if req, ok := msg.(*jsonrpc.Request); ok && delta > 0 {
			id = req.ID
			delete(d.cancelled, id) // a reused id: the cancelled call got no reply from 2026-07-28
			if req.Method == "notifications/cancelled" {
				cancel = req.Params
			}
		}
		if resp, ok := msg.(*jsonrpc.Response); ok && delta < 0 {
			if d.cancelled[resp.ID] { // answered all the same, as before protocol 2026-07-28
				delete(d.cancelled, resp.ID)
				continue
			}
			id = resp.ID
		}
		if id.IsValid() {
			if d.pending[id] += delta; d.pending[id] == 0 {
				delete(d.pending, id)
			}
		}
		if cancel != nil {
			d.cancel(cancel)
		}
	}
}

// cancel stops counting the open call a notifications/cancelled names: from
// protocol 2026-07-28 the SDK writes no reply to it (ioConn.DropResponse). The
// requestId decodes as the SDK's canceller decodes it, with UseNumber and
// jsonrpc.MakeID, the key matched case-sensitively; the rest of params is not
// checked, so a cancel the SDK rejects as malformed (MCP: SHOULD be ignored),
// such as one with a non-string reason, still ends the wait for that call.
func (d *stdioDrain) cancel(params json.RawMessage) {
	var p map[string]any
	dec := json.NewDecoder(bytes.NewReader(params))
	dec.UseNumber()
	if dec.Decode(&p) != nil {
		return
	}
	id, err := jsonrpc.MakeID(p["requestId"])
	if err != nil || d.pending[id] <= 0 {
		return
	}
	delete(d.pending, id)
	d.cancelled[id] = true
}

// serveStdio serves one MCP session on in and out until the client closes its end
// or ctx is cancelled, which is a clean stop. It is mcp.Server.Run without its
// Error record for that cancellation: the log is not told of an ordinary signal.
// stop restores default signal handling once the first signal arrived, so a second
// one ends a session stuck in a call.
func serveStdio(ctx context.Context, stop context.CancelFunc, srv *mcp.Server, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx) // ends a drain still waiting once the session is over
	defer cancel()
	d := &stdioDrain{in: in, out: out, grace: shutdownGrace, done: ctx.Done(), pending: make(map[jsonrpc.ID]int), cancelled: make(map[jsonrpc.ID]bool)}
	ss, err := srv.Connect(ctx, &mcp.IOTransport{Reader: io.NopCloser(d), Writer: nopWriteCloser{d}}, nil)
	if err != nil {
		return fmt.Errorf("serve stdio: %w", err)
	}
	ended := make(chan error, 1)
	go func() { ended <- ss.Wait() }()
	select {
	case <-ctx.Done():
		stop()
		closeErr := ss.Close()
		<-ended //nolint:errcheck // a signal stop discards the session's result: nil, or -32004 for a reply refused after the Close above; mcp.Server.Run discards it too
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

// serveHTTP serves srv over Streamable HTTP on cfg.Addr, a host:port, beside GET /healthz and GET
// /readyz, until ctx is cancelled, then shuts down by the steps of go-standards
// §13.1 that apply to this server: mark NOT READY, so /readyz answers 503 (step 1),
// wait cfg.Drain while load balancers deregister it (2), stop the listener (3), drain
// in-flight requests within shutdownGrace (4 and 6) and exit (7). Step 5 does not
// apply: the server is stateless and has no background work to cancel. stop
// restores default signal handling once the first signal arrived, so a second one
// ends a stuck drain.
//
// The listener is plaintext on purpose: the default host is loopback, and an
// operator who exposes the port terminates TLS in front of it. Off loopback it logs
// a Warn, because the endpoint has no authentication either.
func serveHTTP(ctx context.Context, stop context.CancelFunc, srv *mcp.Server, cfg mcpConfig, logger *slog.Logger) error {
	ln, err := new(net.ListenConfig).Listen(ctx, "tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.Addr, err)
	}
	var ready atomic.Bool
	ready.Store(true)
	mux := http.NewServeMux()
	mux.Handle(httpPath, skillserver.HTTPHandler(srv, logger))
	// The probes stay on this port, beside /mcp: tricorder is the one named exception to
	// go-standards §14.2's admin listener on :9090.
	// http.Error writes any status with a text/plain line, so it answers the 200s too.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "ok", http.StatusOK) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if ready.Load() {
			http.Error(w, "ok", http.StatusOK)
			return
		}
		http.Error(w, "draining", http.StatusServiceUnavailable)
	})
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
	ready.Store(false)
	logger.InfoContext(ctx, "draining", "drain", cfg.Drain.String())
	stop()
	timer := time.NewTimer(cfg.Drain)
	<-timer.C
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
