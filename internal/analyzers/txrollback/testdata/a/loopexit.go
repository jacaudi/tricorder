package a

import (
	"database/sql"
	"os"
)

// A process exit runs no deferred call, and no iteration runs after it.

func ExitLastInLoop(db *sql.DB, n int) {
	for range n {
		tx, err := db.Begin()
		if err != nil {
			return
		}
		defer tx.Rollback() //nolint:errcheck // x
		_, _ = tx.Exec("x")
		os.Exit(1)
	}
}
