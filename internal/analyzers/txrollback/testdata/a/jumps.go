package a

import "database/sql"

// #36: a goto to a later label from which the tx is ended, a defer in a bare
// block, a labeled switch that ends it in every branch, and a goto back to a
// label after Begin end the tx like lockdefer's lock.

func GotoCommit(db *sql.DB, skip bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if skip {
		goto out
	}
	if _, err := tx.Exec("DELETE FROM t"); err != nil {
		_ = tx.Rollback()
		return err
	}
out:
	return tx.Commit()
}

func BareBlockDefer(db *sql.DB, empty bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	{
		defer tx.Rollback() //nolint:errcheck // a no-op once Commit has run
	}
	if empty {
		return nil
	}
	return tx.Commit()
}

func LabeledSwitch(db *sql.DB, mode int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
sw:
	switch mode {
	case 0:
		_ = tx.Rollback()
		break sw
	default:
		_ = tx.Commit()
	}
	return nil
}

func GotoLoop(db *sql.DB, n int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
again:
	n--
	if n > 0 {
		goto again
	}
	return tx.Commit()
}

// A goto past the commit, or a return before the bare block's defer, leaves
// the tx open.

func GotoPastCommit(db *sql.DB, skip bool) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 77;`
	if err != nil {
		return err
	}
	if skip {
		goto out
	}
	_ = tx.Commit()
out:
	return nil
}

func BareBlockDeferTooLate(db *sql.DB, empty bool) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 91;`
	if err != nil {
		return err
	}
	{
		if empty {
			return nil
		}
		defer tx.Rollback() //nolint:errcheck // a no-op once Commit has run
	}
	return tx.Commit()
}

// The goto jumps over the first Commit: tx is open at the return nil.
func GotoOverCommit(db *sql.DB, skip, d bool) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 105;`
	if err != nil {
		return err
	}
	if skip {
		goto out
	}
	return tx.Commit()
out:
	if d {
		return nil
	}
	return tx.Commit()
}

// The goto jumps over the defer: on that path nothing rolls back at return nil.
func GotoOverDefer(db *sql.DB, skip, d bool) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 122;`
	if err != nil {
		return err
	}
	if skip {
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

// No loop: the goto path rolls back first, the other path runs the nested
// defer. In a function with a goto a deferred end around the exit counts, as
// on main.
func RollbackThenGotoOverNestedDefer(db *sql.DB, c, skip bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if c {
		if skip {
			_ = tx.Rollback()
			goto out
		}
		defer tx.Rollback() //nolint:errcheck // x
	out:
		return nil
	}
	return tx.Commit()
}
