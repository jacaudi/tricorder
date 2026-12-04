package a

import "database/sql"

// A function with a goto is judged as on main: the closure before Begin
// does not count, so tx is open at the return errBad.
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
		tx, err = db.Begin() // want `at the return on line 41;`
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

// The goto skips the closure and Begin, so no tx is open on that path, but
// a function with a goto is judged as on main: the closure before Begin does
// not count (a false report; issue #85).
func GotoOverClosureAndBegin(db *sql.DB, c, bad bool) error {
	var tx *sql.Tx
	var err error
	if c {
		goto after
	}
	defer func() { _ = tx.Rollback() }()
	tx, err = db.Begin() // want `at the return on line 64;`
	if err != nil {
		return err
	}
after:
	if bad {
		return errBad
	}
	return tx.Commit()
}

// A function with a goto has no loop rule: the defer counts, as on main.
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

// A function with a goto has no loop rule: the defer counts, as on main.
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

// A goto loop around Begin: the closure does not count, as on main.
func ClosureBeforeBeginGotoRetry(db *sql.DB, n int) (err error) {
	var tx *sql.Tx
	defer func() { _ = tx.Rollback() }()
retry:
	n--
	tx, err = db.Begin() // want `at the goto on line 130;`
	if err != nil {
		return err
	}
	if n > 0 {
		goto retry
	}
	return tx.Commit()
}

// A goto loop around the closure and Begin: reported as on main.
func GotoLoopAroundClosureAndBegin(db *sql.DB, n int) (err error) {
	var tx *sql.Tx
retry:
	n--
	defer func() { _ = tx.Rollback() }()
	tx, err = db.Begin() // want `at the goto on line 146;`
	if err != nil {
		return err
	}
	if n > 0 {
		goto retry
	}
	return tx.Commit()
}

// Rollback and retry by goto with a closure before an = Begin: as on main.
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
	tx, err = db.Begin() // want `at the return on line 171;`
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
