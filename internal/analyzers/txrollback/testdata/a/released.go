package a

import (
	"context"
	"database/sql"

	"a/pgx"
	"a/sqlx"
)

func Deferred(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op once Commit has run
	if _, err := tx.ExecContext(ctx, "DELETE FROM t"); err != nil {
		return err
	}
	return tx.Commit()
}

func DeferredCtx(ctx context.Context, conn *pgx.Conn) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := tx.Exec(ctx, "DELETE FROM t"); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func DeferredClosure(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec("DELETE FROM t"); err != nil {
		return err
	}
	return tx.Commit()
}

func EveryPath(db *sql.DB, bad bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if bad {
		_ = tx.Rollback()
		return errBad
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func EveryBranch(db *sql.DB, ok bool) {
	tx, _ := db.Begin()
	if ok {
		_ = tx.Commit()
	} else {
		_ = tx.Rollback()
	}
}

func SelectEveryClause(db *sql.DB, done chan struct{}) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	select {
	case <-done:
		return tx.Rollback()
	default:
		return tx.Commit()
	}
}

// Ownership moves: the caller, the field's owner or the callee releases it.

func Returned(db *sql.DB) (*sql.Tx, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	return tx, nil
}

type store struct{ tx *sql.Tx }

func (s *store) Stored(db *sql.DB) {
	tx, _ := db.Begin()
	s.tx = tx
}

func finish(tx *sql.Tx) { _ = tx.Commit() }

func Passed(db *sql.DB) {
	tx, _ := db.Begin()
	finish(tx)
}

func ReleasedInClosure(db *sql.DB, retry func(func() error) error) error {
	tx, _ := db.Begin()
	return retry(func() error { return tx.Commit() })
}

// Never reported: the function manages the transaction.

func BeginFunc(ctx context.Context, conn *pgx.Conn) error {
	_ = pgx.BeginTxFunc(ctx, conn, struct{}{}, func(pgx.Tx) error { return nil })
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error { return tx.Exec(ctx, "DELETE FROM t") })
}

// Not a transaction: Begin's result has Commit but no Rollback.

type cursor struct{}

func (cursor) Commit() error { return nil }

func (cursor) Next() bool { return false }

type parser struct{}

func (parser) Begin() cursor { return cursor{} }

func NotATx(p parser) {
	c := p.Begin()
	c.Next()
}

func NestedCommit(db *sql.DB, ok bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if ok {
		if err := tx.Commit(); err != nil {
			return err
		}
		return nil
	}
	return tx.Rollback()
}

// Not a transaction either: Rollback but no Commit.

type undo struct{}

func (undo) Rollback() error { return nil }

func (undo) Next() bool { return false }

type journal struct{}

func (journal) Begin() undo { return undo{} }

func NoCommit(j journal) {
	u := j.Begin()
	u.Next()
}

// sqlx's Tx embeds *sql.Tx: tx.Tx.Commit ends tx.
func SqlxEmbedded(db *sqlx.DB) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Tx.Rollback() }()
	return tx.Tx.Commit()
}

// A method value hands tx on, as passing tx would.
func MethodValue(db *sql.DB, run func(func() error) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	return run(tx.Commit)
}

func YodaErrCheck(db *sql.DB) error {
	tx, err := db.Begin()
	if nil != err {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	return tx.Commit()
}

func commitAll(tx *sql.Tx) error { return tx.Commit() }

// An embedded field handed on hands tx on.
func SqlxHandOn(db *sqlx.DB) error {
	tx, err := db.Beginx()
	if err != nil {
		return err
	}
	return commitAll(tx.Tx)
}

// commit bf2c1f0: an assigned tx that a defer releases, and the assigned ones that are
// not checked: one assigned in a loop or a branch, a parameter, a named
// result, and one whose address is taken.

func AssignedDeferred(db *sql.DB) error {
	var tx *sql.Tx
	var err error
	tx, err = db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec("DELETE FROM t")
	return err
}

func AssignedInLoop(db *sql.DB) error {
	var tx *sql.Tx
	var err error
	for range 3 {
		tx, err = db.Begin()
		if err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	defer tx.Rollback()
	return nil
}

func AssignedInBranch(db *sql.DB, c bool) error {
	var tx *sql.Tx
	if c {
		var err error
		tx, err = db.Begin()
		if err != nil {
			return err
		}
	}
	return commitAll(tx)
}

func AssignedParam(db *sql.DB, tx *sql.Tx) {
	tx, _ = db.Begin()
	_, _ = tx.Exec("DELETE FROM t")
}

func AssignedResult(db *sql.DB) (tx *sql.Tx, err error) {
	tx, err = db.Begin()
	if err != nil {
		return
	}
	_, _ = tx.Exec("DELETE FROM t")
	return
}

func AssignedThroughPointer(db *sql.DB) error {
	var tx *sql.Tx
	p := &tx
	var err error
	tx, err = db.Begin()
	if err != nil {
		return err
	}
	return (*p).Commit()
}

func DeferBeforeAssignedBegin(db *sql.DB, bad bool) error {
	var tx *sql.Tx
	defer func() { _ = tx.Rollback() }()
	var err error
	tx, err = db.Begin()
	if err != nil {
		return err
	}
	if bad {
		return errBad
	}
	return tx.Commit()
}

func DeferBeforeAssignedBeginReturnNil(db *sql.DB, bad bool) error {
	var tx *sql.Tx
	defer func() { _ = tx.Rollback() }()
	var err error
	tx, err = db.Begin()
	if err != nil {
		return err
	}
	if bad {
		return errBad
	}
	_, _ = tx.Exec("x")
	return nil
}

// The closure before Begin rolls tx back at every return, the one after the
// goto included (issue #85).
func ClosureBeforeBeginLabeledReturn(db *sql.DB, bad bool) (err error) {
	var tx *sql.Tx
	defer func() { _ = tx.Rollback() }()
	tx, err = db.Begin()
	if err != nil {
		return err
	}
	if bad {
		goto done
	}
	_, _ = tx.Exec("x")
done:
	return nil
}

// A direct Rollback before an = Begin runs on a nil tx and panics there
// (database/sql's (*Tx).rollback reads tx.done on the nil receiver, sql.go
// lines 2331-2332; sqlx, bun and pgx wrap the same or are interfaces), so
// Begin is never reached: the check does not report it.
func DirectRollbackBeforeAssignedBegin(db *sql.DB, bad bool) error {
	var tx *sql.Tx
	var err error
	_ = tx.Rollback()
	tx, err = db.Begin()
	if err != nil {
		return err
	}
	if bad {
		return errBad
	}
	return tx.Commit()
}

// A path that parks forever holds tx open for good, also when the other
// path commits (issue #85).
func ParkInBranch(db *sql.DB, c bool) error {
	tx, err := db.Begin() // want `^tx from Begin stays open on a path that never returns \(a for with no way out, or select \{\}\); commit or roll it back before that path loops or parks`
	if err != nil {
		return err
	}
	if c {
		select {}
	}
	return tx.Commit()
}

func ServeUnlessDone(db *sql.DB, done bool) error {
	tx, err := db.Begin() // want `^tx from Begin stays open on a path that never returns \(a for with no way out, or select \{\}\); commit or roll it back before that path loops or parks`
	if err != nil {
		return err
	}
	if done {
		return tx.Commit()
	}
	for {
		_, _ = tx.Exec("x")
	}
}
