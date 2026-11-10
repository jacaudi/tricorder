package main

import (
	"bytes"
	"context"
	"log/slog"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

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
	go func() { served <- serveHTTP(ctx, stop, srv, addr, slog.New(slog.DiscardHandler)) }()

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
// Warn event; one on loopback, the default, is not.
func TestServeHTTPWarnsOnANonLoopbackListener(t *testing.T) {
	_, port, err := net.SplitHostPort(freeAddr(t))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		host     string
		wantWarn bool
	}{
		{"loopback", "127.0.0.1", false},
		{"every-interface", "0.0.0.0", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			addr := net.JoinHostPort(tt.host, port)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			served := make(chan error, 1)
			go func() {
				served <- serveHTTP(ctx, cancel, mcp.NewServer(&mcp.Implementation{Name: "warn", Version: "v0"}, nil), addr, slog.New(slog.NewJSONHandler(&buf, nil)))
			}()
			dialLocal := net.JoinHostPort("127.0.0.1", port)
			for deadline := time.Now().Add(waitFor); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
				if c, err := (&net.Dialer{Timeout: time.Second}).DialContext(t.Context(), "tcp", dialLocal); err == nil {
					_ = c.Close()
					break
				}
			}
			cancel()
			if err := waitDone(t, served); err != nil {
				t.Fatalf("serveHTTP: %v", err)
			}
			hasWarn := strings.Contains(buf.String(), `"level":"WARN"`)
			if hasWarn != tt.wantWarn {
				t.Errorf("log = %q, want a Warn record: %t", buf.String(), tt.wantWarn)
			}
			if tt.wantWarn && !strings.Contains(buf.String(), "no authentication") {
				t.Errorf("log = %q, want the Warn to say the listener has no authentication", buf.String())
			}
		})
	}
}
