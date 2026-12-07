package a

import "database/sql"

// Issue #85: shapes judged on the go/cfg control-flow graph, with the
// verdicts its comment of 2026-12-05 owes.

func retryable(error) bool { return false }

// A labeled Begin is checked: a goto back to its label runs Begin again
// while tx is open.

func LabeledBeginGoto(db *sql.DB, c bool) error {
again:
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 21; move the transaction into a function`
	if err != nil {
		return err
	}
	if c {
		c = false
		goto again
	}
	return tx.Commit()
}

func LabeledBeginDefer(db *sql.DB, c bool) error {
	if c {
		goto begin
	}
begin:
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // a no-op once Commit has run
	return tx.Commit()
}

func RetryBeginOnlyOpen(db *sql.DB) {
again:
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block; defer a Rollback right after Begin`
	if err != nil {
		_ = tx.Rollback()
		goto again
	}
}

func T01assignLabeled(db *sql.DB, c bool) error {
	var tx *sql.Tx
	var err error
again:
	tx, err = db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 58; move the transaction into a function`
	if err != nil {
		return err
	}
	if c {
		c = false
		goto again
	}
	return tx.Commit()
}

func T02doubleLabel(db *sql.DB, c, d bool) error {
a:
b:
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 72; move the transaction into a function`
	if err != nil {
		return err
	}
	if c {
		c = false
		goto a
	}
	if d {
		d = false
		goto b
	}
	return tx.Commit()
}

func T03varLabeled(db *sql.DB, c bool) error {
again:
	var tx, err = db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 89; move the transaction into a function`
	if err != nil {
		return err
	}
	if c {
		c = false
		goto again
	}
	return tx.Commit()
}

func T04labeledNoDefer(db *sql.DB, c bool) error {
	if c {
		goto begin
	}
begin:
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 104; defer a Rollback right after Begin`
	if err != nil {
		return err
	}
	if _, err := tx.Exec("x"); err != nil {
		return err
	}
	return tx.Commit()
}

func T11labeledDiscard(db *sql.DB, c bool) error {
	if c {
		goto begin
	}
begin:
	_, err := db.Begin() // want `^the transaction from Begin is discarded`
	return err
}

// A deferred Rollback in a goto loop runs only at function return: the next
// Begin replaces tx while the defer still waits.

func GotoLoopDefer(db *sql.DB, c bool) error {
again:
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 130; move the transaction into a function`
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // x
	if c {
		c = false
		goto again
	}
	return tx.Commit()
}

func GotoLoopDeferEarlierLabel(db *sql.DB, n int) error {
again:
	n--
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 144; move the transaction into a function`
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // x
	if n > 0 {
		goto again
	}
	return tx.Commit()
}

func GotoLoopInLit(db *sql.DB, c bool) error {
	return func() error {
	again:
		tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 159; move the transaction into a function`
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		if c {
			c = false
			goto again
		}
		return tx.Commit()
	}()
}

func T07coveredReturnThenGoto(db *sql.DB, c, d bool) error {
again:
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 177; move the transaction into a function`
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // x
	if c {
		return nil
	}
	if d {
		d = false
		goto again
	}
	return tx.Commit()
}

func T15gotoAroundFor(db *sql.DB, n int) error {
again:
	n--
	for {
		tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the break on line 191; move the transaction into a function`
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		break
	}
	if n > 0 {
		goto again
	}
	return nil
}

func T31listEndsBeforeGoto(db *sql.DB, n int) {
again:
	n--
	{
		tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back by the end of its block; move the transaction into a function`
		if err != nil {
			return
		}
		defer tx.Rollback() //nolint:errcheck // x
		_, _ = tx.Exec("x")
	}
	if n > 0 {
		goto again
	}
}

func T32gotoOverDeferInLoop(db *sql.DB, c, d bool) error {
again:
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 222; move the transaction into a function`
	if err != nil {
		return err
	}
	if c {
		goto skip
	}
	defer tx.Rollback() //nolint:errcheck // x
skip:
	if d {
		d = false
		goto again
	}
	return tx.Commit()
}

// Silent twins: the deferred Rollback runs before any next Begin.

func DeferForwardGoto(db *sql.DB, skip bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // x
	if skip {
		goto out
	}
	if _, err := tx.Exec("DELETE FROM t"); err != nil {
		return err
	}
out:
	return tx.Commit()
}

func GotoLoopAfterDefer(db *sql.DB, n int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // x
again:
	n--
	if n > 0 {
		goto again
	}
	return tx.Commit()
}

func RetryBeginThenDefer(db *sql.DB, n int) {
again:
	n--
	tx, err := db.Begin()
	if err != nil {
		if n > 0 {
			goto again
		}
		return
	}
	defer tx.Rollback() //nolint:errcheck // x
	_, _ = tx.Exec("x")
}

func LabeledForRestart(db *sql.DB, c, d bool, n int) error {
again:
	for i := 0; i < n; i++ {
		if c {
			tx, err := db.Begin()
			if err != nil {
				return err
			}
			defer tx.Rollback() //nolint:errcheck // x
			if _, err := tx.Exec("x"); err != nil {
				break
			}
			return tx.Commit()
		}
		if d {
			d = false
			goto again
		}
	}
	return nil
}

func RetryDeferRollbackNil(db *sql.DB) error {
retry:
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // x
	if _, err := tx.Exec("x"); err != nil {
		if retryable(err) {
			_ = tx.Rollback()
			goto retry
		}
		return err
	}
	return nil
}

func RetryDeferRollbackVoid(db *sql.DB, n int) {
retry:
	n--
	tx, err := db.Begin()
	if err != nil {
		return
	}
	defer tx.Rollback() //nolint:errcheck // x
	if _, err := tx.Exec("x"); err != nil {
		if n > 0 {
			_ = tx.Rollback()
			goto retry
		}
	}
}

// A goto to a label in a later statement names the goto when tx is still
// open from the label on (T20, T22); one whose label is followed by the end
// is silent (T19).

func ExitInSuffix(db *sql.DB, skip, d bool) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 345;`
	if err != nil {
		return err
	}
	{
		if skip {
			goto out
		}
		return tx.Commit()
	out:
		if d {
			return nil
		}
	}
	return tx.Commit()
}

func ExitInSuffixNested(db *sql.DB, skip, d bool) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the goto on line 364;`
	if err != nil {
		return err
	}
	{
		{
			if skip {
				goto out
			}
		}
		return tx.Commit()
	out:
		if d {
			return nil
		}
	}
	return tx.Commit()
}

func MidLabelFwd(db *sql.DB, c bool, n int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	{
		{
			if c {
				goto out
			}
		}
		n++
	out:
		n--
	}
	return tx.Commit()
}

func TwoLevelsOut(db *sql.DB, c bool, n int) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	{
		{
			if c {
				goto out
			}
			n++
		out:
			n--
		}
	}
	return tx.Commit()
}

// The error check's else runs with tx open; a Commit in a case expression
// ends tx.

func ErrCheckElse(db *sql.DB, bad bool) error {
	tx, err := db.Begin() // want `^tx from Begin is neither committed nor rolled back at the return on line 421;`
	if err != nil {
		return err
	} else {
		if bad {
			return errBad
		}
	}
	return tx.Commit()
}

func CommitInCase(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	switch {
	case tx.Commit() != nil:
		return errBad
	}
	return nil
}

// Shapes the AST matching misjudged (issue #85): a deferred Rollback in
// every branch or in a bare block covers the return after it; a block after
// a covering defer may end in a switch; a closure before an = Begin covers
// the function's end; Begin's list ending in a bare block before a return
// leaves the loop.

func SwitchDeferEachThenReturn(db *sql.DB, keys []string) error {
	for _, k := range keys {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		switch k {
		case "a":
			defer tx.Rollback() //nolint:errcheck // x
		default:
			defer func() { _ = tx.Rollback() }()
		}
		return nil
	}
	return nil
}

func BareBlockDeferReturn(db *sql.DB, n int) error {
	for range n {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		{
			defer tx.Rollback() //nolint:errcheck // x
		}
		return nil
	}
	return nil
}

func RetryEndsInSwitch(db *sql.DB, n int) error {
	for range n {
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback() //nolint:errcheck // x
		_, err = tx.Exec("x")
		switch {
		case retryable(err):
			_ = tx.Rollback()
			continue
		case err != nil:
			return err
		default:
			return tx.Commit()
		}
	}
	return errBad
}

func ClosureBeforeBeginFallsOffEnd(db *sql.DB) {
	var tx *sql.Tx
	defer func() {
		if tx != nil {
			_ = tx.Rollback()
		}
	}()
	var err error
	tx, err = db.Begin()
	if err != nil {
		return
	}
	_, _ = tx.Exec("x")
}

func BeginInBareBlockThenReturn(db *sql.DB, n int) error {
	for range n {
		{
			tx, err := db.Begin()
			if err != nil {
				return err
			}
			defer tx.Rollback() //nolint:errcheck // x
			_, _ = tx.Exec("x")
		}
		return nil
	}
	return nil
}
