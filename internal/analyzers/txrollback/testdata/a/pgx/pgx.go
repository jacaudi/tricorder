// Package pgx is shaped like github.com/jackc/pgx/v5: Tx is an interface
// whose Commit and Rollback take a context.
package pgx

import "context"

type Tx interface {
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
	Exec(ctx context.Context, sql string) error
}

type Conn struct{}

func (c *Conn) Begin(ctx context.Context) (Tx, error) { return nil, nil }

func BeginFunc(ctx context.Context, c *Conn, fn func(Tx) error) error { return nil }

func BeginTxFunc(ctx context.Context, c *Conn, opts struct{}, fn func(Tx) error) error { return nil }
