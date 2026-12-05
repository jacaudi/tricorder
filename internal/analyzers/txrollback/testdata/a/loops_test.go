package a

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
)

// require.NoError returns when err is nil, so the last one does not end
// the iteration's tx: it is open at the end of the block.
func TestNoErrorLastInLoop(t *testing.T) {
	var db *sql.DB
	for range 3 {
		tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block; move the transaction into a function`
		require.NoError(t, err)
		defer tx.Rollback() //nolint:errcheck // x
		_, err = tx.Exec("x")
		require.NoError(t, err)
	}
}

func TestFatalLastInLoop(t *testing.T) {
	var db *sql.DB
	for range 3 {
		tx, err := db.Begin()
		require.NoError(t, err)
		defer tx.Rollback() //nolint:errcheck // x
		_, _ = tx.Exec("x")
		t.Fatal("done")
	}
}

// A stopping assertion runs Goexit, so the deferred Rollback runs; when it
// holds, the iteration goes on to the Commit.
func TestNoErrorMidThenCommit(t *testing.T) {
	var db *sql.DB
	for range 3 {
		tx, err := db.Begin()
		require.NoError(t, err)
		defer tx.Rollback() //nolint:errcheck // x
		_, err = tx.Exec("x")
		require.NoError(t, err)
		require.NoError(t, tx.Commit())
	}
}

func TestAssertionsEqualMidThenCommit(t *testing.T) {
	var db *sql.DB
	r := require.New(t)
	for i := range 3 {
		tx, err := db.Begin()
		require.NoError(t, err)
		defer tx.Rollback() //nolint:errcheck // x
		r.Equal(1, i)
		_ = tx.Commit()
	}
}
