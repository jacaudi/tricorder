package a

import (
	"context"
	"database/sql"

	"a/pgx"
)

// A defer in a loop runs at function return: it ends the iteration's
// transaction only where every path after it leaves every loop around Begin.

func T1(db *sql.DB, n int) error {
	for range n {
		tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block; move the transaction into a function that defers a Rollback that handles its error \(a defer in the loop would run only when the function returns\) \(go-standards §10\.4\)$`
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		if _, err := tx.Exec("x"); err != nil {
			return err
		}
	}
	return nil
}

func ContinueAfterDefer(db *sql.DB, keys []string) error {
	for _, k := range keys {
		tx, err := db.Begin() // want `at the continue on line 35;`
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		if k == "" {
			continue
		}
		return tx.Commit()
	}
	return nil
}

func ContinueInBranch(db *sql.DB, keys []string) error {
	for _, k := range keys {
		tx, err := db.Begin() // want `at the continue on line 50;`
		if err != nil {
			return err
		}
		if k == "" {
			defer tx.Rollback() //nolint:errcheck // x
			continue
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func DeferredClosureInLoop(db *sql.DB, n int) {
	for range n {
		tx, err := db.Begin() // want `by the end of its block; move the transaction into a function`
		if err != nil {
			return
		}
		defer func() { _ = tx.Rollback() }()
	}
}

func InnerBreakAfterDefer(db *sql.DB, m, n int) error {
	for range m {
		for range n {
			tx, err := db.Begin() // want `at the break on line 77;`
			if err != nil {
				return err
			}
			defer tx.Rollback() //nolint:errcheck // x
			break
		}
	}
	return nil
}

func PgxInLoop(ctx context.Context, c *pgx.Conn, n int) error {
	for range n {
		tx, err := c.Begin(ctx) // want `by the end of its block; move the transaction into a function`
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx) //nolint:errcheck // x
		_ = tx.Exec(ctx, "x")
	}
	return nil
}

func ReturnAfterDefer(db *sql.DB, n int) error {
	for range n {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		if _, err := tx.Exec("x"); err != nil {
			return err
		}
		return tx.Commit()
	}
	return nil
}

func BreakAfterDefer(db *sql.DB, n int) error {
	for range n {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		if _, err := tx.Exec("x"); err != nil {
			return err
		}
		break
	}
	return nil
}

func CommitInLoop(db *sql.DB, n int) error {
	for range n {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func EveryBranchReturnsAfterDefer(db *sql.DB, n int) error {
	for i := range n {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		if i > 0 {
			return tx.Commit()
		} else {
			return nil
		}
	}
	return nil
}

func DeferAndReturnInBranch(db *sql.DB, keys []string) error {
	for _, k := range keys {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if k == "" {
			defer tx.Rollback() //nolint:errcheck // x
			return nil
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// A goto back to the loop's label runs Begin again while only the deferred
// Rollback would end tx (issue #85).
func GotoRetry(db *sql.DB) error {
retry:
	for {
		tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 181; move the transaction into a function`
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		goto retry
	}
}

func GotoOverDeferInLoop(db *sql.DB, keys []string, d bool) error {
	for _, k := range keys {
		tx, err := db.Begin() // want `at the goto on line 192; defer a Rollback right after Begin`
		if err != nil {
			return err
		}
		if k == "" {
			goto out
		}
		defer tx.Rollback() //nolint:errcheck // x
		_, _ = tx.Exec("x")
	out:
		if d {
			return nil
		}
		return tx.Commit()
	}
	return nil
}

// A goto in a nested function literal belongs to the literal: the loop rule
// still applies to Begin's function.
func GotoInNestedLiteral(db *sql.DB, n int) error {
	skip := func() bool {
		goto done
	done:
		return true
	}
	for range n {
		tx, err := db.Begin() // want `by the end of its block; move the transaction into a function`
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		if skip() {
			_, _ = tx.Exec("x")
		}
	}
	return nil
}

// Begin is in a literal with no goto of its own; the goto is in the enclosing
// function, which cannot jump into the literal: the loop rule applies.
func GotoOutsideLiteralLoopInside(db *sql.DB, n int) error {
	run := func() error {
		for range n {
			tx, err := db.Begin() // want `by the end of its block; move the transaction into a function`
			if err != nil {
				return err
			}
			defer tx.Rollback() //nolint:errcheck // x
			if _, err := tx.Exec("x"); err != nil {
				return err
			}
		}
		return nil
	}
again:
	n--
	if n > 0 {
		goto again
	}
	return run()
}

// The literal around Begin has its own goto, after the loop: the end of the
// iteration still leaves tx open with only the deferred Rollback (issue #85).
func GotoInsideLiteralAroundBegin(db *sql.DB, n int) error {
	run := func() error {
		for range n {
			tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block; move the transaction into a function`
			if err != nil {
				return err
			}
			defer tx.Rollback() //nolint:errcheck // x
			if _, err := tx.Exec("x"); err != nil {
				return err
			}
		}
	again:
		n--
		if n > 0 {
			goto again
		}
		return nil
	}
	return run()
}
