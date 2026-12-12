package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jacaudi/tricorder/docs/standards/snippets/health"
)

// doc:begin

// Set at build time with -ldflags -X (§9.2).
var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting", "version", version, "commit", commit, "date", date)
	// Pass the real TracerProvider.Shutdown / MeterProvider.Shutdown here;
	// a no-op keeps this example free of OpenTelemetry dependencies.
	shutdown := func(context.Context) error { return nil }
	// Pass the Prometheus exporter's handler here (§14.2); NotFoundHandler keeps
	// this example free of OpenTelemetry dependencies.
	metrics := http.NotFoundHandler()
	// drainDelay must cover the time load balancers take to stop routing here once /readyz fails.
	const drainDelay = 5 * time.Second
	if err := run(context.Background(), logger, drainDelay, metrics, shutdown); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run serves the application on :8080, and /healthz, /readyz and /metrics on
// the admin listener, :9090 (§14.2), until SIGINT or SIGTERM, then reports not
// ready, waits drainDelay and drains in-flight requests.
func run(ctx context.Context, logger *slog.Logger, drainDelay time.Duration, metrics http.Handler, shutdown func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			if _, err := w.Write([]byte("done")); err != nil {
				logger.WarnContext(r.Context(), "write response", "error", err)
			}
		case <-r.Context().Done():
		}
	})

	var checker health.Checker // §13.2; Starting until Set
	admin := http.NewServeMux()
	admin.HandleFunc("GET /healthz", checker.LivenessHandler)
	admin.HandleFunc("GET /readyz", checker.ReadinessHandler)
	admin.Handle("GET /metrics", metrics)

	srv := newServer(":8080", mux)
	adminSrv := newServer(":9090", admin)

	// Bind both ports before serving: /readyz may report Ready only while the
	// main listener accepts connections.
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", srv.Addr, err)
	}
	adminLn, err := lc.Listen(ctx, "tcp", adminSrv.Addr)
	if err != nil {
		return errors.Join(fmt.Errorf("listen on %s: %w", adminSrv.Addr, err), ln.Close())
	}

	errCh := make(chan error, 2)
	serve := func(s *http.Server, l net.Listener, errs chan<- error) {
		logger.InfoContext(ctx, "server starting", "addr", l.Addr().String())
		if err := s.Serve(l); !errors.Is(err, http.ErrServerClosed) { //nolint:forbidigo // TLS terminates at the ingress; the shutdown sequence is transport-agnostic
			errs <- err
		}
	}
	go serve(adminSrv, adminLn, errCh)
	go serve(srv, ln, errCh)
	checker.Set(health.Ready) // ln is bound, and the kernel queues connections until Serve accepts them

	select {
	case err := <-errCh:
		return errors.Join(fmt.Errorf("serve: %w", err), srv.Close(), adminSrv.Close())
	case <-ctx.Done():
		logger.InfoContext(ctx, "shutdown signal received")
	}
	stop() // restore default signal handling: a second SIGINT/SIGTERM kills a stuck drain

	checker.Set(health.Draining) // step 1: /readyz reports 503
	time.Sleep(drainDelay)       // step 2: keep serving while load balancers deregister

	// ctx is already cancelled here. WithoutCancel keeps its values but not its
	// cancellation, so the drain gets its full grace period.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return errors.Join(fmt.Errorf("shutdown server: %w", err), adminSrv.Close())
	}
	// Step 5: cancel background workers here and wait for them; this example has none.
	if err := shutdown(shutdownCtx); err != nil {
		return errors.Join(fmt.Errorf("flush telemetry: %w", err), adminSrv.Close())
	}
	// The admin listener stops last, so probes and scrapes see the whole drain.
	if err := adminSrv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown admin server: %w", err)
	}
	logger.InfoContext(shutdownCtx, "server stopped gracefully")
	return nil
}

// newServer returns a server for addr with all four timeouts set (srvtimeout).
func newServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
}

// doc:end
