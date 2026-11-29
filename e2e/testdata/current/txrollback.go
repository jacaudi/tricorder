package fixture

import (
	"context"
	"database/sql"
)

// txrollbackRename returns on a failed Exec with tx still open; txrollback
// wants a deferred Rollback right after BeginTx.
func txrollbackRename(ctx context.Context, db *sql.DB, name string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET name = $1", name); err != nil {
		return err
	}
	return tx.Commit()
}
