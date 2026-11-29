// Package bun is shaped like github.com/uptrace/bun: Tx is a struct with
// value-receiver Commit and Rollback.
package bun

import (
	"context"
	"database/sql"
)

type Tx struct{}

func (Tx) Commit() error   { return nil }
func (Tx) Rollback() error { return nil }

func (Tx) Exec(query string) error { return nil }

type DB struct{}

func (db *DB) BeginTx(ctx context.Context, opts *sql.TxOptions) (Tx, error) { return Tx{}, nil }
