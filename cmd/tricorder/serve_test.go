package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/KimMachineGun/automemlimit/memlimit"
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
	defer func() {
		if err := cs.Close(); err != nil {
			t.Error(err)
		}
	}()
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
// before the EOF must still be answered. go-sdk v1.9.0 cancels such a call when it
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
		served <- serveStdio(t.Context(), func() {}, srv, strings.NewReader(initialize+"\n"), &out)
	}()
	if err := waitDone(t, served); err != nil {
		t.Fatalf("serveStdio returned %v, want nil", err)
	}
	if got := out.String(); !strings.Contains(got, `"id":1,"result"`) || !strings.Contains(got, `"serverInfo"`) {
		t.Errorf("stdout = %q, want the initialize result for id 1", got)
	}
}

// #73: a call the client cancels must not hold its EOF. From protocol 2026-07-28
// the SDK writes no reply to a cancelled call (go-sdk #1267); before it, it still
// answers one, unless the EOF comes first. Either way serveStdio returns far inside
// shutdownGrace.
func TestStdioCancelledCallDoesNotHoldEOF(t *testing.T) {
	tests := []struct {
		name, setup, call string
		dropped           bool
	}{
		{"2026-07-28", "", `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28","io.modelcontextprotocol/clientCapabilities":{}}}}`, true},
		{"2025-06-18", initialize + "\n", `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer goleak.VerifyNone(t)
			started := make(chan struct{})
			srv := mcp.NewServer(&mcp.Implementation{Name: "cancel", Version: "v0"}, nil)
			srv.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
				return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
					if method == "tools/list" {
						close(started)
						<-ctx.Done()
					}
					return next(ctx, method, req)
				}
			})
			inR, inW := io.Pipe()
			var out bytes.Buffer
			served := make(chan error, 1)
			go func() { served <- serveStdio(t.Context(), func() {}, srv, inR, &out) }()
			if _, err := io.WriteString(inW, tt.setup+tt.call+"\n"); err != nil {
				t.Fatal(err)
			}
			select {
			case <-started:
			case <-time.After(waitFor):
				t.Fatal("the call never reached the handler")
			}
			// Sent once the handler runs, so the session's protocol version is set when the SDK reads it.
			if _, err := io.WriteString(inW, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":2}}`+"\n"); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			if err := inW.Close(); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-served:
				if err != nil {
					t.Errorf("serveStdio returned %v, want nil", err)
				}
			case <-time.After(shutdownGrace + waitFor):
				t.Fatal("serveStdio did not return")
			}
			took := time.Since(start)
			t.Logf("serveStdio returned %v after the EOF", took)
			if took > 2*time.Second {
				t.Errorf("serveStdio returned %v after the EOF, want far inside shutdownGrace (%v)", took, shutdownGrace)
			}
			if tt.dropped && strings.Contains(out.String(), `"id":2`) {
				t.Errorf("stdout = %q, want no reply to the cancelled call", out.String())
			}
		})
	}
}

// stuckServer answers no call: each runs hold, which ignores cancellation.
func stuckServer(hold func()) *mcp.Server {
	srv := mcp.NewServer(&mcp.Implementation{Name: "stuck", Version: "v0"}, nil)
	srv.AddReceivingMiddleware(func(mcp.MethodHandler) mcp.MethodHandler {
		return func(context.Context, string, mcp.Request) (mcp.Result, error) {
			hold()
			return nil, errors.New("released")
		}
	})
	return srv
}

// #60: once the first signal arrives with a call stuck in its handler, serveStdio
// must call stop at once, as serveHTTP does, so a second signal ends the process.
func TestStdioStopsSignalHandlingOnFirstSignal(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	inR, inW := io.Pipe() // never written: the session's input stays open after the call
	t.Cleanup(func() {
		if err := inW.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx, signalled := context.WithCancel(t.Context())
	defer signalled()
	stopped := make(chan struct{})
	served := make(chan error, 1)
	go func() {
		srv := stuckServer(func() { close(started); <-release })
		served <- serveStdio(ctx, sync.OnceFunc(func() { close(stopped) }), srv, io.MultiReader(strings.NewReader(initialize+"\n"), inR), io.Discard)
	}()
	select {
	case <-started:
	case <-time.After(waitFor):
		t.Fatal("the call never reached the handler")
	}

	signalled()
	select {
	case <-stopped:
	case <-time.After(waitFor):
		t.Error("serveStdio did not call stop after the first signal")
	}
	close(release)
	if err := waitDone(t, served); err != nil {
		t.Errorf("serveStdio returned %v, want nil", err)
	}
}

const stuckChildEnv = "TRICORDER_TEST_STUCK_STDIO_CHILD"

// #60 with real signals: a child process serves stdio as run wires it, with one
// call stuck in a handler that ignores cancellation. The first SIGTERM starts the
// shutdown, which cannot finish; a later SIGTERM must kill the child at once, well
// inside shutdownGrace. A SIGTERM that lands before serveStdio calls stop is
// swallowed by design (NotifyContext's channel), and nothing outside the child
// shows when stop has run, so the parent repeats SIGTERM until the child exits.
// SIGTERM, not SIGINT: Go keeps a SIGINT ignored at exec (a shell's & without job
// control), so after stop SIGINT would be ignored again; SIGTERM always gets Go's handler.
func TestStdioSecondSignalEndsAStuckShutdown(t *testing.T) {
	if os.Getenv(stuckChildEnv) != "" {
		// run's two lines, mirrored: run builds the real server, which cannot be made to hang.
		ctx, stop := signal.NotifyContext(t.Context(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		srv := stuckServer(func() { fmt.Fprintln(os.Stderr, "in flight"); select {} })
		if err := serveStdio(ctx, stop, srv, os.Stdin, os.Stdout); err != nil {
			t.Error(err)
		}
		return
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows cannot send SIGTERM to a process, and its wait status never reports a signal")
	}
	// -test.timeout ends a child whose parent was killed before its cleanup ran.
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestStdioSecondSignalEndsAStuckShutdown$", "-test.timeout=30s")
	cmd.Env = append(os.Environ(), stuckChildEnv+"=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	// Wait before the stderr reads end is wrong per os/exec, but harmless here: "in flight" comes before any signal, and nothing after the exit is read.
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() {
		if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Error(err)
		}
		<-exited //nolint:errcheck // only waits for the reap; the exit was judged in the test body
	})
	inFlight := make(chan struct{})
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			if sc.Text() == "in flight" {
				close(inFlight)
			}
		}
	}()
	if _, err := io.WriteString(stdin, initialize+"\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-inFlight:
	case <-time.After(waitFor):
		t.Fatal("the call never reached the handler")
	}

	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for start := time.Now(); time.Since(start) < 3*time.Second; {
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Error(err)
		}
		select {
		case <-exited: //nolint:errcheck // the exit is judged from cmd.ProcessState below
			if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); !ok || !ws.Signaled() || ws.Signal() != syscall.SIGTERM {
				t.Errorf("child exited with %v, want killed by SIGTERM", cmd.ProcessState)
			}
			exited <- nil // for the cleanup
			return
		case <-tick.C:
		}
	}
	t.Error("the child still runs 3s after the first SIGTERM: a later signal must end a stuck shutdown at once")
}

// A call never answered holds the client's EOF for exactly shutdownGrace, on the
// bubble's fake clock.
func TestStdioDrainGivesUpAfterGrace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newTestDrain(t, drainPing+"\n", shutdownGrace)
		start := time.Now()
		if _, err := io.ReadAll(d); err != nil {
			t.Fatalf("read: %v", err)
		}
		if took := time.Since(start); took != shutdownGrace {
			t.Errorf("EOF after %v, want it held for exactly %v", took, shutdownGrace)
		}
	})
}

func newTestDrain(t *testing.T, input string, grace time.Duration) *stdioDrain {
	t.Helper()
	return &stdioDrain{in: strings.NewReader(input), out: io.Discard, grace: grace, done: t.Context().Done(), pending: make(map[jsonrpc.ID]int), cancelled: make(map[jsonrpc.ID]bool)}
}

const (
	drainPing   = `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	drainAnswer = `{"jsonrpc":"2.0","id":1,"result":{}}`
	drainCancel = `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`
	drainBatch  = `[` + drainPing + `,{"jsonrpc":"2.0","method":"notifications/initialized"},{"jsonrpc":"2.0","id":2,"method":"ping"}]` + "\n"
)

// drainCases are the inputs the drain reads, the replies it then writes, and the
// calls left open and still marked cancelled, by raw id. They also seed
// FuzzStdioDrainNote.
var drainCases = []struct {
	name, read, written string
	want                map[any]int // open calls: id to count
	cancelled           []any       // ids still marked cancelled
}{
	{"answered", drainPing + "\n", drainAnswer + "\n", nil, nil},
	{"unanswered", drainPing + "\n", "", map[any]int{1.0: 1}, nil},
	{"string-id", `{"jsonrpc":"2.0","id":"a","method":"ping"}` + "\n", `{"jsonrpc":"2.0","id":"a","result":{}}` + "\n", nil, nil},
	// go-sdk v1.9.0 writes a batch's replies as one line once every call in it is
	// answered, a notification in it aside (#1277); batch-half-answered tests the counting only.
	{"batch", drainBatch, `[` + drainAnswer + `,{"jsonrpc":"2.0","id":2,"result":{}}]` + "\n", nil, nil},
	{"batch-half-answered", drainBatch, drainAnswer + "\n", map[any]int{2.0: 1}, nil},
	{"server-request-same-id", drainPing + "\n", `{"jsonrpc":"2.0","id":1,"method":"roots/list"}` + "\n", map[any]int{1.0: 1}, nil},
	{"client-response", drainAnswer + "\n", "", nil, nil},
	{"last-line-answered-first", drainPing, drainAnswer + "\n", nil, nil},
	{"object-id", `{"jsonrpc":"2.0","id":{},"method":"ping"}` + "\n", "", nil, nil},
	{"fractional-id", `{"jsonrpc":"2.0","id":1.5,"method":"ping"}` + "\n", drainAnswer + "\n", nil, nil},            // the SDK answers id 1
	{"id-key-case", `{"jsonrpc":"2.0","Id":1,"method":"ping"}` + "\n", "", nil, nil},                                // the SDK sees a notification
	{"empty-method", `{"jsonrpc":"2.0","id":1,"method":""}` + "\n", drainAnswer + "\n", nil, nil},                   // still a call to the SDK
	{"cancelled", drainPing + "\n" + drainCancel + "\n", "", nil, []any{1.0}},                                       // no reply from protocol 2026-07-28
	{"cancelled-then-answered", drainPing + "\n" + drainCancel + "\n", drainAnswer + "\n", nil, nil},                // a reply before 2026-07-28
	{"cancelled-id-reused", drainPing + "\n" + drainCancel + "\n" + drainPing + "\n", drainAnswer + "\n", nil, nil}, // no reply to the first from 2026-07-28
}

// The drain counts each call read until its response is written. It reads the
// input, writes written, then meets EOF, and checks which calls stay open.
func TestStdioDrainBalancesCalls(t *testing.T) {
	for _, tt := range drainCases {
		t.Run(tt.name, func(t *testing.T) {
			makeID := func(raw any) jsonrpc.ID {
				id, err := jsonrpc.MakeID(raw)
				if err != nil {
					t.Fatal(err)
				}
				return id
			}
			want := make(map[jsonrpc.ID]int)
			for raw, n := range tt.want {
				want[makeID(raw)] = n
			}
			wantCancelled := make(map[jsonrpc.ID]bool)
			for _, raw := range tt.cancelled {
				wantCancelled[makeID(raw)] = true
			}
			d := newTestDrain(t, tt.read, 0)
			if _, err := d.Read(make([]byte, 4096)); err != nil {
				t.Fatalf("read: %v", err)
			}
			if _, err := d.Write([]byte(tt.written)); err != nil {
				t.Fatalf("write: %v", err)
			}
			if _, err := d.Read(make([]byte, 4096)); !errors.Is(err, io.EOF) {
				t.Fatalf("read = %v, want EOF", err)
			}
			if !maps.Equal(d.pending, want) {
				t.Errorf("open calls = %v, want %v", d.pending, want)
			}
			if !maps.Equal(d.cancelled, wantCancelled) {
				t.Errorf("marked cancelled = %v, want %v", d.cancelled, wantCancelled)
			}
		})
	}
}

// FuzzStdioDrainNote feeds untrusted bytes through the drain in small reads, with
// a write of more untrusted bytes after the first: it must not panic, and its
// reads must end in EOF.
func FuzzStdioDrainNote(f *testing.F) {
	for _, tt := range drainCases {
		f.Add([]byte(tt.read), []byte(tt.written))
	}
	f.Fuzz(func(t *testing.T, read, written []byte) {
		d := newTestDrain(t, string(read), 0)
		buf := make([]byte, 7) // small, so lines span reads
		var err error
		for i := 0; err == nil; i++ {
			_, err = d.Read(buf)
			if i == 0 {
				if _, werr := d.Write(written); werr != nil {
					t.Fatalf("write: %v", werr)
				}
			}
		}
		if !errors.Is(err, io.EOF) {
			t.Fatalf("read = %v, want EOF", err)
		}
	})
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

// Over HTTP, a service in a container, GOMEMLIMIT is 90% of the cgroup's limit; over
// stdio, a client-started desktop process, it is unset (Go GC guide, "Suggested
// uses"). No cgroup means no limit, any other provider error stops the server, and
// GOMEMLIMIT in the environment wins: the runtime read it at startup, so the
// provider's 64Mi never applies. AUTOMEMLIMIT sets the ratio. Over HTTP the limit in
// effect is one Info record, no cgroup included; an error is only returned (run
// reports it), never logged too (go-standards §4.4). Not parallel: the limit and
// the env are global.
func TestSetMemLimit(t *testing.T) {
	boom := errors.New("boom")
	fails := func(err error) memlimit.Provider { return func() (uint64, error) { return 0, err } }
	tests := []struct {
		name         string
		http         bool
		gomemlimit   string
		automemlimit string // "" leaves it unset
		provider     memlimit.Provider
		wantLimit    int64
		wantErr      error
	}{
		{"http-64Mi", true, "", "", memlimit.Limit(64 << 20), 60397977, nil},
		{"stdio-64Mi", false, "", "", memlimit.Limit(64 << 20), math.MaxInt64, nil},
		{"http-cgroups-not-supported", true, "", "", fails(memlimit.ErrCgroupsNotSupported), math.MaxInt64, nil},
		{"http-no-cgroup", true, "", "", fails(memlimit.ErrNoCgroup), math.MaxInt64, nil},
		{"http-provider-error", true, "", "", fails(boom), math.MaxInt64, boom},
		{"http-GOMEMLIMIT-wins", true, "57MiB", "", memlimit.Limit(64 << 20), math.MaxInt64, nil},
		{"http-AUTOMEMLIMIT-ratio", true, "", "0.75", memlimit.Limit(64 << 20), 50331648, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GOMEMLIMIT", tt.gomemlimit)
			setAutoMemLimit(t, tt.automemlimit)
			debug.SetMemoryLimit(math.MaxInt64)
			t.Cleanup(func() { debug.SetMemoryLimit(math.MaxInt64) })
			var buf bytes.Buffer
			noTime := func(_ []string, a slog.Attr) slog.Attr {
				if a.Key == slog.TimeKey {
					return slog.Attr{}
				}
				return a
			}
			logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{ReplaceAttr: noTime}))
			if err := setMemLimit(tt.http, logger, tt.provider); !errors.Is(err, tt.wantErr) {
				t.Errorf("setMemLimit = %v, want %v", err, tt.wantErr)
			}
			if got := debug.SetMemoryLimit(-1); got != tt.wantLimit {
				t.Errorf("GOMEMLIMIT = %d, want %d", got, tt.wantLimit)
			}
			var wantLog string
			if tt.http && tt.wantErr == nil {
				wantLog = fmt.Sprintf(`{"level":"INFO","msg":"memory limit","gomemlimit":%d}`+"\n", tt.wantLimit)
			}
			if got := buf.String(); got != wantLog {
				t.Errorf("log = %q, want %q", got, wantLog)
			}
		})
	}
}

// setAutoMemLimit sets AUTOMEMLIMIT for t, or unsets it for "": memlimit cannot
// parse an empty ratio. t.Setenv restores the caller's value afterwards.
func setAutoMemLimit(t *testing.T, v string) {
	t.Helper()
	t.Setenv("AUTOMEMLIMIT", v)
	if v != "" {
		return
	}
	if err := os.Unsetenv("AUTOMEMLIMIT"); err != nil {
		t.Fatal(err)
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
			if err := c.Close(); err != nil {
				t.Error(err)
			}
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
	defer resp.Body.Close() //nolint:errcheck // read-only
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
