package a

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

func fetch(ctx context.Context, id string) error { return ctx.Err() }

type store struct{}

func (s *store) Save(ctx context.Context) error { return nil }

// Cancellation.

func Count(ctx context.Context, items []string) int { // want `^Count reads ctx\.Err\(\) but returns no error, so the caller can't tell a cancelled run from a finished one; return the error \(Google style: returning errors\)$`
	n := 0
	for range items {
		if ctx.Err() != nil {
			break
		}
		n++
	}
	return n
}

func cause(ctx context.Context) bool { // want `^cause reads ctx\.Err\(\) but returns no error`
	return context.Cause(ctx) == nil
}

// valueCtx embeds context.Context, so its Err is context.Context's.
type valueCtx interface {
	context.Context
	User() string
}

func embedded(ctx context.Context, v valueCtx) bool { // want `^embedded reads ctx\.Err\(\) but returns no error`
	return v.Err() == nil
}

// A struct that embeds context.Context promotes the same Err.
type reqCtx struct{ context.Context }

func structEmbedded(ctx context.Context, r reqCtx) bool { // want `^structEmbedded reads ctx\.Err\(\) but returns no error`
	return r.Err() == nil
}

// The cancellation message wins over an earlier failing call.
func both(ctx context.Context) { // want `^both reads ctx\.Err\(\) but returns no error`
	_ = fetch(ctx, "a")
	_ = ctx.Err()
}

// Swallows.

func Refresh(ctx context.Context) { // want `^Refresh takes a context and calls fetch, which can fail, but returns no error; return the error \(Google style: returning errors\)$`
	_ = fetch(ctx, "a")
}

// The error becomes a bool, as fleet-cli internal/bmc/client.go:246 does.
func Ping(ctx context.Context, c *http.Client) bool { // want `^Ping takes a context and calls http\.NewRequestWithContext, which can fail, but returns no error`
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://example.com", nil)
	if err != nil {
		return false
	}
	resp, err := c.Do(req)
	if err != nil {
		return false
	}
	return resp.Body.Close() == nil
}

func (s *store) Flush(ctx context.Context) { // want `^Flush takes a context and calls s\.Save, which can fail, but returns no error`
	if err := s.Save(ctx); err != nil {
		slog.ErrorContext(ctx, "flush", "err", err)
	}
}

func each(ctx context.Context, fn func(context.Context) error) { // want `^each takes a context and calls fn, which can fail, but returns no error`
	_ = fn(ctx)
}

// The first failing call is named.
func twice(ctx context.Context, s *store) { // want `^twice takes a context and calls s\.Save, which can fail, but returns no error`
	_ = s.Save(ctx)
	_ = fetch(ctx, "a")
}

// A callee too long to print is named by its method after an ellipsis; any
// other long callee prints as the ellipsis alone.
type recovery struct{}

func (recovery) DeleteUnusedByUser(ctx context.Context, id string) error { return nil }

type tenants struct{}

func (tenants) AccountRecoveryStore() recovery { return recovery{} }

type service struct{ tenants tenants }

func (s *service) applyChanged(ctx context.Context) { // want `^applyChanged takes a context and calls …\.DeleteUnusedByUser, which can fail, but returns no error`
	_ = s.tenants.AccountRecoveryStore().DeleteUnusedByUser(ctx, "id")
}

func longIndex(ctx context.Context, fns []func(context.Context) error, names []string) { // want `^longIndex takes a context and calls …, which can fail, but returns no error`
	_ = fns[len(names)+len(names)+len(names)+len(names)](ctx)
}

// A call started with go has nowhere to return its error (D181), so it is
// not reported; returning it would mean waiting for the goroutine.
func start(ctx context.Context, s *store) {
	go fetch(ctx, "a")
	go s.Save(ctx)
}

// A call in a go statement's arguments runs here, so it counts.
func startArg(ctx context.Context) { // want `^startArg takes a context and calls fetch, which can fail, but returns no error`
	go use(fetch(ctx, "a"))
}

func use(error) {}

// A deferred call's error is dropped too.
func deferred(ctx context.Context) { // want `^deferred takes a context and calls fetch, which can fail, but returns no error`
	defer fetch(ctx, "a")
}

// Not reported: an error result.

func Load(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return fetch(ctx, "a")
}

func named(ctx context.Context) (n int, err error) {
	return 0, fetch(ctx, "a")
}

// Not reported: no context parameter.

func background() {
	_ = fetch(context.Background(), "a")
}

// Not reported: the context used as a value bag.

type userKey struct{}

func UserFrom(ctx context.Context) string {
	s, _ := ctx.Value(userKey{}).(string)
	return s
}

// Not reported: the context passed to a logger.

func logStart(ctx context.Context, logger *slog.Logger) {
	logger.InfoContext(ctx, "start")
	logger.Log(ctx, slog.LevelWarn, "start")
}

// Not reported: Done alone, the worker shape golife asks for.

func worker(ctx context.Context, jobs <-chan int) {
	for {
		select {
		case <-ctx.Done():
			return
		case j := <-jobs:
			_ = j
		}
	}
}

// Not reported: ctx-taking calls that cannot fail, and an Err that is not
// context.Context's.

type job struct{}

func (job) Err() error { return nil }

func derive(ctx context.Context, j job) bool {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_ = ctx
	return j.Err() == nil
}

// pair returns an error, but not last.
func pair(ctx context.Context) (error, int) { return nil, 0 }

func notLast(ctx context.Context) int {
	_, n := pair(ctx)
	return n
}

// Not reported: a conversion to a function type is not a call.

type step func(context.Context) error

func fetchAll(ctx context.Context) error { return fetch(ctx, "all") }

func steps(ctx context.Context) []step {
	return []step{step(fetchAll)}
}

// Not reported: the failing call and the Err read are in a function literal.

func spawn(ctx context.Context) {
	go func() {
		_ = fetch(ctx, "a")
		_ = ctx.Err()
	}()
}
