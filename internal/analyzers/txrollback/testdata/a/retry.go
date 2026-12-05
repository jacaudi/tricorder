package a

import (
	"context"
	"database/sql"
	"errors"
)

// Every path rolls back and retries, or returns with the deferred Rollback:
// the end of the body is not reachable.
func RetryRollbackContinue(ctx context.Context, db *sql.DB) error {
	for range 3 {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		_, err = tx.ExecContext(ctx, "x")
		if errors.Is(err, errBad) {
			_ = tx.Rollback()
			continue
		}
		return err
	}
	return errBad
}
