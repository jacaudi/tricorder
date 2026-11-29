package a

import "context"

// A function the package only ever starts with go is told where its error
// goes: errgroup (go-standards §13), whose Wait blocks (amends D181).

func runPruner(ctx context.Context, s *store) { // want `^runPruner takes a context and calls s\.Save, which can fail, but returns no error; return the error and start runPruner with Go on a zero-value errgroup\.Group, whose Wait blocks until it returns, then returns its error \(Google style: returning errors; go-standards §13\)$`
	_ = s.Save(ctx)
}

func (s *store) watch(ctx context.Context) { // want `^watch reads ctx\.Err\(\) but returns no error, so the caller can't tell a cancelled run from a finished one; return the error and start watch with Go on a zero-value errgroup\.Group, whose Wait blocks until it returns, then returns its error \(Google style: returning errors; go-standards §13\)$`
	if ctx.Err() != nil {
		return
	}
}

func serve(ctx context.Context, s *store) {
	go runPruner(ctx, s)
	go s.watch(ctx)
}

// A function also called, or referenced only from a test file, gets the
// plain message: a caller may wait for it.

func retryLoop(ctx context.Context, s *store) { // want `^retryLoop takes a context and calls s\.Save, which can fail, but returns no error; return the error \(Google style: returning errors\)$`
	_ = s.Save(ctx)
}

func serveOnce(ctx context.Context, s *store) {
	go retryLoop(ctx, s)
	retryLoop(ctx, s)
}

func testStarted(ctx context.Context, s *store) { // want `^testStarted takes a context and calls s\.Save, which can fail, but returns no error; return the error \(Google style: returning errors\)$`
	_ = s.Save(ctx)
}
