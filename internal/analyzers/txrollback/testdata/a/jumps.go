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
