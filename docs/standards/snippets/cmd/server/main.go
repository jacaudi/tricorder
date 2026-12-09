package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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
	// drainDelay must cover the time load balancers take to stop routing here once /readyz fails.
	const drainDelay = 5 * time.Second
	if err := run(context.Background(), logger, drainDelay, shutdown); err != nil {
		logger.Error("server stopped with error", "error", err)
		os.Exit(1)
	}
}

// run serves HTTP until SIGINT or SIGTERM, then reports not ready, waits
// drainDelay and drains in-flight requests.
func run(ctx context.Context, logger *slog.Logger, drainDelay time.Duration, shutdown func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var checker health.Checker // §13.2; Starting until Set
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", checker.LivenessHandler)
	mux.HandleFunc("GET /readyz", checker.ReadinessHandler)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
			if _, err := w.Write([]byte("done")); err != nil {
				logger.WarnContext(r.Context(), "write response", "error", err)
			}
		case <-r.Context().Done():
		}
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)
	checker.Set(health.Ready) // probes reach /readyz only through srv, so none sees Ready before it serves
	go func() {
		logger.InfoContext(ctx, "server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) { //nolint:forbidigo // TLS terminates at the ingress; the shutdown sequence is transport-agnostic
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("serve: %w", err)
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
		return fmt.Errorf("shutdown server: %w", err)
	}
	// Step 5: cancel background workers here and wait for them; this example has none.
	if err := shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("flush telemetry: %w", err)
	}
	logger.InfoContext(shutdownCtx, "server stopped gracefully")
	return nil
}

// doc:end
