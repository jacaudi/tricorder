// Up050 plants exits that skip pending defers (UP-50).
package main //tricorder:ignore cmdlayout // incidental, not UP-50 evidence

import (
	"context"
	"errors"
	"log"
	"os"
)

func main() { //nolint:tricorder // versionvars: incidental, not UP-50 evidence
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := run(ctx); err != nil {
		os.Exit(1) // UP-50: os.Exit skips the pending defer
	}
	mustRun(ctx)
}

func mustRun(ctx context.Context) { //nolint:tricorder // ctxerr: incidental, not UP-55 evidence
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if err := run(ctx); err != nil {
		log.Fatal(err) // UP-50: log.Fatal skips the pending defer
	}
}

func run(ctx context.Context) error {
	if ctx.Err() != nil {
		return errors.New("up050: cancelled")
	}
	return nil
}
