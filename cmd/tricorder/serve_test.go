package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/goleak"
)

// The SDK logs every connection of a stateless server at Info; the event stream
// carries the SDK's warnings and errors only.
func TestSDKLoggerKeepsWarningsAndErrors(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(warnAndUp{slog.NewJSONHandler(&buf, nil)})
	logger.Info("server connecting")
	logger.Warn("slow client")
	logger.Error("write failed")
	got := buf.String()
	if strings.Contains(got, "server connecting") {
		t.Errorf("an Info record got through: %q", got)
	}
	for _, want := range []string{"slow client", "write failed"} {
		if !strings.Contains(got, want) {
			t.Errorf("log = %q, want it to hold %q", got, want)
		}
	}
}

// TestShutdownDrainsInFlightRequests covers go-standards §13.1: after the first
// signal the server stops listening but lets a request already running finish, and
// answers it. Close instead of Shutdown cuts the request off; a drain context that
// is the cancelled signal context gives up at once.
func TestShutdownDrainsInFlightRequests(t *testing.T) {
	defer goleak.VerifyNone(t) // registered first, so it runs after the deferred closes below
	const uri = "test://slow"
	started, release := make(chan struct{}), make(chan struct{})
	releaseOnce := sync.OnceFunc(func() { close(release) })
	defer releaseOnce()
	srv := mcp.NewServer(&mcp.Implementation{Name: "slow", Version: "v0"}, nil)
	srv.AddResource(&mcp.Resource{URI: uri, Name: "slow"}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		close(started)
		<-release
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, Text: "drained"}}}, nil
	})

	addr := freeAddr(t)
	ctx, signalled := context.WithCancel(t.Context()) // signalled is what SIGINT or SIGTERM does
	defer signalled()
	var stopped atomic.Bool
	stop := func() { stopped.Store(true) }
	served := make(chan error, 1)
	go func() { served <- serveHTTP(ctx, stop, srv, mcpConfig{Addr: addr}, slog.New(slog.DiscardHandler)) }()

	cs := connectHTTP(t.Context(), t, mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil), addr)
	defer cs.Close()
	type readOutcome struct {
		res *mcp.ReadResourceResult
		err error
	}
	read := make(chan readOutcome, 1)
	go func() {
		res, err := cs.ReadResource(t.Context(), &mcp.ReadResourceParams{URI: uri})
		read <- readOutcome{res, err}
	}()
	select {
	case <-started:
	case <-time.After(waitFor):
		t.Fatal("the request never reached the handler")
	}

	signalled() // the first SIGINT or SIGTERM, with the request mid-flight
	// serveHTTP must call stop at once: it restores default signal handling, so a
	// second signal ends a drain that is stuck. Without it the process ignores that signal.
	for deadline := time.Now().Add(waitFor); !stopped.Load() && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
	}
	if !stopped.Load() {
		t.Error("serveHTTP did not call stop after the first signal")
	}
	select {
	case err := <-served:
		t.Fatalf("serveHTTP returned %v while a request was still running; it must drain first", err)
	case <-time.After(200 * time.Millisecond):
	}

	releaseOnce()
	got := <-read
	if got.err != nil || got.res == nil || got.res.Contents[0].Text != "drained" {
		t.Errorf("in-flight read = %+v, %v; want the drained response", got.res, got.err)
	}
	if err := waitDone(t, served); err != nil {
		t.Errorf("serveHTTP returned %v after the drain, want nil", err)
	}
}

const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"probe","version":"v0"}}}`

// TestStdioAnswersCallsReadBeforeEOF covers #40: a stdio client closes stdin and
// then waits for the server to exit (MCP lifecycle, shutdown), so a call read
// before the EOF must still be answered. go-sdk v1.8.0 cancels such a call when it
// reads the EOF and drops its reply; the handler here answers once cancelled or
// after hold, whichever comes first, so without a drain the reply is lost every run.
func TestStdioAnswersCallsReadBeforeEOF(t *testing.T) {
	defer goleak.VerifyNone(t)
	const hold = 500 * time.Millisecond
	srv := mcp.NewServer(&mcp.Implementation{Name: "slow", Version: "v0"}, nil)
	srv.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			select {
			case <-ctx.Done():
			case <-time.After(hold):
			}
			return next(context.WithoutCancel(ctx), method, req)
		}
	})
	var out bytes.Buffer
	served := make(chan error, 1)
	go func() {
		served <- serveStdio(t.Context(), srv, strings.NewReader(initialize+"\n"), &out, slog.New(slog.DiscardHandler))
	}()
	if err := waitDone(t, served); err != nil {
		t.Fatalf("serveStdio returned %v, want nil", err)
	}
	if got := out.String(); !strings.Contains(got, `"id":1,"result"`) || !strings.Contains(got, `"serverInfo"`) {
		t.Errorf("stdout = %q, want the initialize result for id 1", got)
	}
}

// A call never answered holds the client's EOF for the grace, serveStdio's
// shutdownGrace, and no longer. The drain is built here with a short grace, since
// shutdownGrace is a constant.
func TestStdioDrainGivesUpAfterGrace(t *testing.T) {
	const grace = 100 * time.Millisecond
	d := &stdioDrain{in: strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"), out: io.Discard, grace: grace, done: t.Context().Done(), pending: make(map[jsonrpc.ID]int)}
	start := time.Now()
	read := make(chan error, 1)
	go func() { _, err := io.ReadAll(d); read <- err }()
	if err := waitDone(t, read); err != nil {
		t.Fatalf("read: %v", err)
	}
	if took := time.Since(start); took < grace {
		t.Errorf("EOF after %v, want it held for the grace of %v", took, grace)
	}
}

// The drain counts each call read until its response is written. It reads the
// input, writes written, then meets EOF, and checks how many calls stay open.
func TestStdioDrainBalancesCalls(t *testing.T) {
	const (
		ping   = `{"jsonrpc":"2.0","id":1,"method":"ping"}`
		answer = `{"jsonrpc":"2.0","id":1,"result":{}}`
		batch  = `[` + ping + `,{"jsonrpc":"2.0","method":"notifications/initialized"},{"jsonrpc":"2.0","id":2,"method":"ping"}]` + "\n"
	)
	id := func(v any) jsonrpc.ID {
		id, err := jsonrpc.MakeID(v)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	tests := []struct {
		name, read, written string
		want                map[jsonrpc.ID]int // the calls still open
	}{
		{"answered", ping + "\n", answer + "\n", nil},
		{"unanswered", ping + "\n", "", map[jsonrpc.ID]int{id(1.0): 1}},
		{"string-id", `{"jsonrpc":"2.0","id":"a","method":"ping"}` + "\n", `{"jsonrpc":"2.0","id":"a","result":{}}` + "\n", nil},
		{"batch", batch, `[` + answer + `,{"jsonrpc":"2.0","id":2,"result":{}}]` + "\n", nil},
		{"batch-half-answered", batch, answer + "\n", map[jsonrpc.ID]int{id(2.0): 1}},
		{"server-request-same-id", ping + "\n", `{"jsonrpc":"2.0","id":1,"method":"roots/list"}` + "\n", map[jsonrpc.ID]int{id(1.0): 1}},
		{"client-response", answer + "\n", "", nil},
		{"last-line-answered-first", ping, answer + "\n", nil},
		{"object-id", `{"jsonrpc":"2.0","id":{},"method":"ping"}` + "\n", "", nil},
		{"fractional-id", `{"jsonrpc":"2.0","id":1.5,"method":"ping"}` + "\n", answer + "\n", nil}, // the SDK answers id 1
		{"id-key-case", `{"jsonrpc":"2.0","Id":1,"method":"ping"}` + "\n", "", nil},                // the SDK sees a notification
		{"empty-method", `{"jsonrpc":"2.0","id":1,"method":""}` + "\n", answer + "\n", nil},        // still a call to the SDK
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := &stdioDrain{in: strings.NewReader(tt.read), out: io.Discard, done: t.Context().Done(), pending: make(map[jsonrpc.ID]int)}
			if _, err := d.Read(make([]byte, 4096)); err != nil {
				t.Fatalf("read: %v", err)
			}
			if _, err := d.Write([]byte(tt.written)); err != nil {
				t.Fatalf("write: %v", err)
			}
			if _, err := d.Read(make([]byte, 4096)); !errors.Is(err, io.EOF) {
				t.Fatalf("read = %v, want EOF", err)
			}
			if !maps.Equal(d.pending, tt.want) {
				t.Errorf("open calls = %v, want %v", d.pending, tt.want)
			}
		})
	}
}

// slog.Logger.With and WithGroup build a new handler from the old one; the filter
// must survive them, or a logger derived inside the SDK logs every Info record.
func TestSDKLoggerKeepsItsFilterThroughWithAndWithGroup(t *testing.T) {
	derive := map[string]func(*slog.Logger) *slog.Logger{
		"With":      func(l *slog.Logger) *slog.Logger { return l.With("conn", 7) },
		"WithGroup": func(l *slog.Logger) *slog.Logger { return l.WithGroup("sdk") },
	}
	for name, f := range derive {
		t.Run(name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := f(slog.New(warnAndUp{slog.NewJSONHandler(&buf, nil)}))
			logger.Info("server connecting")
			if buf.Len() != 0 {
				t.Errorf("an Info record got through: %q", buf.String())
			}
			logger.Warn("slow client")
			if !strings.Contains(buf.String(), "slow client") {
				t.Errorf("log = %q, want the Warn record", buf.String())
			}
		})
	}
}

// A plaintext listener with no authentication on anything but loopback is worth a
// Warn event; one on loopback, the default, is not. The predicate is tested on
// addresses, so no test opens a listener on every interface.
func TestBeyondLoopback(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"127.0.0.1:8787", false},
		{"[::1]:8787", false},
		{"0.0.0.0:8787", true},
		{"[::]:8787", true},
		{"192.0.2.10:8787", true},
		{"not-an-address", true},
	}
	for _, tt := range tests {
		if got := beyondLoopback(tt.addr); got != tt.want {
			t.Errorf("beyondLoopback(%q) = %t, want %t", tt.addr, got, tt.want)
		}
	}
}

// serveHTTP on loopback, the default, logs no Warn.
func TestServeHTTPOnLoopbackLogsNoWarn(t *testing.T) {
	var buf bytes.Buffer
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	served := make(chan error, 1)
	go func() {
		served <- serveHTTP(ctx, cancel, mcp.NewServer(&mcp.Implementation{Name: "warn", Version: "v0"}, nil), mcpConfig{Addr: addr}, slog.New(slog.NewJSONHandler(&buf, nil)))
	}()
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if c, err := (&net.Dialer{Timeout: time.Second}).DialContext(t.Context(), "tcp", addr); err == nil {
			_ = c.Close()
			break
		}
	}
	cancel()
	if err := waitDone(t, served); err != nil {
		t.Fatalf("serveHTTP: %v", err)
	}
	if strings.Contains(buf.String(), `"level":"WARN"`) {
		t.Errorf("log = %q, want no Warn on loopback", buf.String())
	}
}

// startHTTP runs serveHTTP with drain on a free loopback port until /healthz answers.
// It returns the address, the cancel that stands for the first signal, the channel
// serveHTTP's result arrives on, and whether serveHTTP has called stop.
func startHTTP(t *testing.T, drain time.Duration) (string, context.CancelFunc, <-chan error, *atomic.Bool) {
	t.Helper()
	addr := freeAddr(t)
	ctx, signalled := context.WithCancel(t.Context())
	stopped := new(atomic.Bool)
	served := make(chan error, 1)
	go func() {
		served <- serveHTTP(ctx, func() { stopped.Store(true) }, mcp.NewServer(&mcp.Implementation{Name: "health", Version: "v0"}, nil), mcpConfig{Addr: addr, Drain: drain}, slog.New(slog.DiscardHandler))
	}()
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if _, _, _, err := probe(t, http.MethodGet, addr, "/healthz", ""); err == nil {
			return addr, signalled, served, stopped
		}
	}
	t.Fatal("the server never answered /healthz")
	return "", nil, nil, nil
}

// probe sends one request to path on addr with a client that keeps no idle
// connection, so Shutdown never waits on one. It returns the status, the
// Content-Type and the body.
func probe(t *testing.T, method, addr, path, body string) (code int, ctype, text string, err error) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, "http://"+addr+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
	}
	resp, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: waitFor}).Do(req)
	if err != nil {
		return 0, "", "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), string(b), err
}

// wantText checks a probe's status and its plain-text body.
func wantText(t *testing.T, addr, path string, code int, body string) {
	t.Helper()
	gotCode, ctype, got, err := probe(t, http.MethodGet, addr, path, "")
	if err != nil || gotCode != code || got != body || ctype != "text/plain; charset=utf-8" {
		t.Errorf("GET %s = %d %q (%s), %v; want %d %q (text/plain; charset=utf-8)", path, gotCode, got, ctype, err, code, body)
	}
}

func TestHealthEndpoints(t *testing.T) {
	defer goleak.VerifyNone(t)
	addr, signalled, served, _ := startHTTP(t, 0)
	wantText(t, addr, "/healthz", http.StatusOK, "ok\n")
	wantText(t, addr, "/readyz", http.StatusOK, "ok\n")
	signalled()
	if err := waitDone(t, served); err != nil {
		t.Errorf("serveHTTP returned %v, want nil", err)
	}
}

// TestReadyzDrainsBeforeShutdown covers go-standards §13.1 steps 1 and 2: from the
// first signal /readyz answers 503 so a load balancer deregisters the pod, while
// /healthz and /mcp keep serving until the drain ends.
func TestReadyzDrainsBeforeShutdown(t *testing.T) {
	defer goleak.VerifyNone(t)
	const drain = 2 * time.Second // wide, so a loaded machine still probes inside it
	addr, signalled, served, stopped := startHTTP(t, drain)
	signalled()
	// serveHTTP sees the cancel on its own goroutine; wait for the flip, inside the drain.
	for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if code, _, _, err := probe(t, http.MethodGet, addr, "/readyz", ""); err != nil || code != http.StatusOK {
			break
		}
	}
	wantText(t, addr, "/readyz", http.StatusServiceUnavailable, "draining\n")
	// stop comes right after the flip and before the drain wait, so a second signal
	// ends a drain; wait well under drain for it.
	for deadline := time.Now().Add(drain / 2); !stopped.Load() && time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
	}
	if !stopped.Load() {
		t.Error("serveHTTP did not call stop before the drain wait")
	}
	select {
	case err := <-served:
		t.Fatalf("serveHTTP returned %v during the drain", err)
	default:
	}
	wantText(t, addr, "/healthz", http.StatusOK, "ok\n")
	if code, _, body, err := probe(t, http.MethodPost, addr, httpPath, initialize); err != nil || code != http.StatusOK {
		t.Errorf("POST %s initialize during the drain = %d %q, %v; want 200", httpPath, code, body, err)
	}
	if err := waitDone(t, served); err != nil {
		t.Errorf("serveHTTP returned %v after the drain, want nil", err)
	}
}

// With drain 0, the default, the first signal shuts down at once.
func TestDrainZeroStopsAtOnce(t *testing.T) {
	defer goleak.VerifyNone(t)
	_, signalled, served, _ := startHTTP(t, 0)
	start := time.Now()
	signalled()
	if err := waitDone(t, served); err != nil {
		t.Errorf("serveHTTP returned %v, want nil", err)
	}
	// Far inside shutdownGrace: with no connection open, only a drain wait takes time.
	if took := time.Since(start); took > time.Second {
		t.Errorf("shutdown took %v with drain 0, want no drain wait", took)
	}
}
