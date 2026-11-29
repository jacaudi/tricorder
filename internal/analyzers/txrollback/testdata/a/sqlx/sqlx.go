// Package sqlx is shaped like github.com/jmoiron/sqlx: Tx embeds *sql.Tx.
package sqlx

import (
	"context"
	"database/sql"
)

type Tx struct{ *sql.Tx }

type DB struct{ *sql.DB }

func (db *DB) Beginx() (*Tx, error) { return nil, nil }

func (db *DB) BeginTxx(ctx context.Context, opts *sql.TxOptions) (*Tx, error) { return nil, nil }
