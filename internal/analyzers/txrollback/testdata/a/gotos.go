package a

import "database/sql"

// The goto skips the closure before Begin: on that path nothing rolls tx
// back, so it is open at the return errBad.
func GotoOverClosureBeforeBegin(db *sql.DB, c, bad bool) error {
	var tx *sql.Tx
	var err error
	if c {
		goto start
	}
	defer func() { _ = tx.Rollback() }()
start:
	bad = !bad
	tx, err = db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 21;`
	if err != nil {
		return err
	}
	if bad {
		return errBad
	}
	return tx.Commit()
}

func GotoOverClosureBeforeBeginInLoop(db *sql.DB, keys []string, bad bool) error {
	for _, k := range keys {
		var tx *sql.Tx
		var err error
		if k == "" {
			goto start
		}
		defer func() { _ = tx.Rollback() }()
	start:
		bad = !bad
		tx, err = db.Begin() // want `at the return on line 41; defer a Rollback right after Begin`
		if err != nil {
			return err
		}
		if bad {
			return errBad
		}
		return tx.Commit()
	}
	return nil
}

// The goto skips the closure and Begin, so no tx is open on that path; on
// the other the closure rolls tx back at every return, the one after the
// label included (issue #85).
func GotoOverClosureAndBegin(db *sql.DB, c, bad bool) error {
	var tx *sql.Tx
	var err error
	if c {
		goto after
	}
	defer func() { _ = tx.Rollback() }()
	tx, err = db.Begin()
	if err != nil {
		return err
	}
after:
	if bad {
		return errBad
	}
	return tx.Commit()
}

// The deferred Rollback covers every return; the continue follows a Rollback.
func GotoToLabelBeforeNonLeavingDefer(db *sql.DB, keys []string) error {
	for _, k := range keys {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if k == "x" {
			goto pre
		}
		_, _ = tx.Exec("a")
	pre:
		_, _ = tx.Exec("b")
		defer tx.Rollback() //nolint:errcheck // x
		if k == "" {
			_ = tx.Rollback()
			continue
		}
		if k == "y" {
			return nil
		}
		return tx.Commit()
	}
	return nil
}

// The goto skips the defer to a Commit; the continue follows a Rollback.
func GotoPastTheExit(db *sql.DB, keys []string, d bool) error {
	for _, k := range keys {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if k == "" {
			goto end
		}
		defer tx.Rollback() //nolint:errcheck // x
		if k == "a" {
			_ = tx.Rollback()
			continue
		}
		if d {
			return nil
		}
	end:
		return tx.Commit()
	}
	return nil
}

// A goto loop around Begin: the closure sees only the last tx.
func ClosureBeforeBeginGotoRetry(db *sql.DB, n int) (err error) {
	var tx *sql.Tx
	defer func() { _ = tx.Rollback() }()
retry:
	n--
	tx, err = db.Begin() // want `at the goto on line 130; move the transaction into a function`
	if err != nil {
		return err
	}
	if n > 0 {
		goto retry
	}
	return tx.Commit()
}

// A goto loop around the closure and Begin: the goto back leaves tx open.
func GotoLoopAroundClosureAndBegin(db *sql.DB, n int) (err error) {
	var tx *sql.Tx
retry:
	n--
	defer func() { _ = tx.Rollback() }()
	tx, err = db.Begin() // want `at the goto on line 146; move the transaction into a function`
	if err != nil {
		return err
	}
	if n > 0 {
		goto retry
	}
	return tx.Commit()
}

// Rollback and retry by goto: the closure before an = Begin covers returns.
func ClosureRetryByGoto(db *sql.DB, n int) error {
	var tx *sql.Tx
	var err error
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()
again:
	n--
	tx, err = db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec("x"); err != nil {
		if n > 0 {
			_ = tx.Rollback()
			goto again
		}
		return err
	}
	return tx.Commit()
}
