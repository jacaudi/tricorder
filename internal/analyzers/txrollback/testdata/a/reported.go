package a

import (
	"context"
	"database/sql"
	"errors"
	"runtime"

	"a/bun"
	"a/pgx"
	"a/sqlx"
)

var errBad = errors.New("bad")

func EarlyReturn(ctx context.Context, db *sql.DB, bad bool) error {
	tx, err := db.BeginTx(ctx, nil) // want `^tx from BeginTx is neither committed nor rolled back at the return on line 22; defer a Rollback right after BeginTx that handles its error: a binary logs it, a library joins it into a named err result, and where neither fits, defer tx\.Rollback\(\) //nolint:errcheck // a no-op once Commit has run \(go-standards §10\.4\)$`
	if err != nil {
		return err
	}
	if bad {
		return errBad
	}
	return tx.Commit()
}

func NoRelease(db *sql.DB) {
	tx, _ := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block; defer a Rollback right after Begin that handles its error: a binary logs it, a library joins it into a named err result, and where neither fits, defer tx\.Rollback\(\) //nolint:errcheck // a no-op once Commit has run \(go-standards §10\.4\)$`
	_, _ = tx.Exec("DELETE FROM t")
}

func Pgx(c context.Context, conn *pgx.Conn) error {
	tx, err := conn.Begin(c) // want `^tx from Begin is neither committed nor rolled back at the return on line 38; defer a Rollback right after Begin that handles its error: a binary logs it, a library joins it into a named err result, and where neither fits, defer tx\.Rollback\(c\) //nolint:errcheck // a no-op once Commit has run \(go-standards §10\.4\)$`
	if err != nil {
		return err
	}
	if err := tx.Exec(c, "DELETE FROM t"); err != nil {
		return err
	}
	return tx.Commit(c)
}

func Bun(ctx context.Context, db *bun.DB) {
	t, _ := db.BeginTx(ctx, nil) // want `^t from BeginTx is neither committed nor rolled back by the end of its block; defer a Rollback right after BeginTx that handles its error: a binary logs it, a library joins it into a named err result, and where neither fits, defer t\.Rollback\(\) //nolint:errcheck // a no-op once Commit has run \(go-standards §10\.4\)$`
	_ = t.Exec("DELETE FROM t")
}

func Sqlx(db *sqlx.DB, bad bool) error {
	tx, err := db.Beginx() // want `^tx from Beginx is neither committed nor rolled back at the panic on line 54;`
	if err != nil {
		return err
	}
	if bad {
		panic("bad")
	}
	return tx.Commit()
}

func SqlxTx(ctx context.Context, db *sqlx.DB) {
	tx, _ := db.BeginTxx(ctx, nil) // want `^tx from BeginTxx is neither committed nor rolled back by the end of its block;`
	_, _ = tx.Exec("DELETE FROM t")
}

func Goexit(db *sql.DB) {
	tx, _ := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the runtime\.Goexit on line 66;`
	runtime.Goexit()
	_ = tx.Commit()
}

func Select(db *sql.DB, done chan struct{}, rows chan int) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 77;`
	if err != nil {
		return err
	}
	select {
	case <-done:
		return nil
	case <-rows:
		return tx.Commit()
	}
}

func Loop(db *sql.DB, n int) {
	for range n {
		tx, _ := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block; move the transaction into a function that defers a Rollback that handles its error \(a defer in the loop would run only when the function returns\) \(go-standards §10\.4\)$`
		_, _ = tx.Exec("DELETE FROM t")
	}
}

func InnerBlock(db *sql.DB, ok bool) {
	if ok {
		tx, _ := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block;`
		_, _ = tx.Exec("DELETE FROM t")
	}
}

func DeferAfterExit(db *sql.DB, bad bool) error {
	tx, err := db.Begin() // want `at the return on line 103;`
	if err != nil {
		return err
	}
	if bad {
		return errBad
	}
	defer func() { _ = tx.Rollback() }()
	return tx.Commit()
}

func _() {
	var db *sql.DB
	tx, _ := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block;`
	_, _ = tx.Exec("x")
}

// Only err != nil right after Begin is skipped.
func NotNilCheck(db *sql.DB) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 119;`
	if err != errBad {
		return err
	}
	return tx.Commit()
}

func VarDecl(db *sql.DB) error {
	var tx, err = db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 130;`
	if err != nil {
		return err
	}
	_, _ = tx.Exec("DELETE FROM t")
	return errBad
}

func Discarded(db *sql.DB) error {
	_, err := db.Begin() // want `^the transaction from Begin is discarded, so nothing can commit or roll it back; keep it and defer a Rollback right after Begin that handles its error \(go-standards §10\.4\)$`
	return err
}

// A method called through an embedded field does not hand tx on.
func SqlxEmbeddedUse(db *sqlx.DB) error {
	tx, err := db.Beginx() // want `^tx from Beginx is neither committed nor rolled back at the return on line 145;`
	if err != nil {
		return err
	}
	if _, err := tx.Tx.Exec("DELETE FROM t"); err != nil {
		return err
	}
	return tx.Commit()
}

// commit bf2c1f0: a local declared without a value earlier in its list and assigned
// only by Begin, with = or a := that reuses it, is checked like one Begin
// declares.

func Assigned(db *sql.DB) error {
	var tx *sql.Tx
	var err error
	tx, err = db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 162;`
	if err != nil {
		return err
	}
	_, _ = tx.Exec("DELETE FROM t")
	return nil
}

func AssignedGrouped(db *sql.DB) {
	var (
		tx  *sql.Tx
		err error
	)
	tx, err = db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block;`
	_ = err
	_, _ = tx.Exec("DELETE FROM t")
}

func AssignedReused(db *sql.DB) {
	var tx *sql.Tx
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block;`
	_ = err
	_, _ = tx.Exec("DELETE FROM t")
}

func AssignedDiscarded(db *sql.DB) error {
	var err error
	_, err = db.Begin() // want `^the transaction from Begin is discarded`
	return err
}

// go tx.Commit() or go tx.Rollback() does not end tx: the call can run after
// the function returns, and so after its caller expects the work committed
// (commit bf2c1f0).
func CommitInGoroutine(db *sql.DB) {
	tx, _ := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block;`
	go tx.Commit()
}

func RollbackInGoroutine(db *sql.DB) error {
	tx, _ := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 199;`
	go tx.Rollback()
	return nil
}

// A direct defer evaluates its receiver at the defer statement (Go spec,
// "Defer statements"): tx is nil there, so it rolls back nothing.
func DirectDeferBeforeAssignedBegin(db *sql.DB, bad bool) error {
	var tx *sql.Tx
	defer tx.Rollback() //nolint:errcheck // x
	var err error
	tx, err = db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 213;`
	if err != nil {
		return err
	}
	if bad {
		return errBad
	}
	return tx.Commit()
}
