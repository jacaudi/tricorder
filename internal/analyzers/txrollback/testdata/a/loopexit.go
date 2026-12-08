package a

import (
	"database/sql"
	"log"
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

// A process exit on one path ends nothing: tx is never ended on the path
// that runs forever.
func ExitOrSpin(db *sql.DB, c bool) {
	tx, err := db.Begin() // want `^tx from Begin stays open on a path that never returns \(a for with no way out, or select \{\}\); commit or roll it back before that path loops or parks`
	if err != nil {
		return
	}
	if c {
		os.Exit(1)
	}
	for {
		_, _ = tx.Exec("x")
	}
}

// Every path after Begin ends the process: none holds tx for good.
func BeginThenExit(db *sql.DB) {
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	_, _ = tx.Exec("x")
	os.Exit(0)
}
