package db

import (
	"context"
	"database/sql"
)

type txKey struct{}

type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type innerTxKey struct{}

type DB struct {
	handle *sql.DB
}

func (q *DB) getQuerier(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok && tx != nil {
		return tx
	}

	return q.handle
}

func withTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

// TODO: handle different isolation levels.
func (q *DB) Begin(ctx context.Context) (context.Context, error) {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok && tx != nil {
		return context.WithValue(ctx, innerTxKey{}, struct{}{}), nil
	}

	tx, err := q.handle.Begin()
	if err != nil {
		return ctx, err
	}

	return withTx(ctx, tx), nil
}

func (q *DB) Commit(ctx context.Context) (context.Context, error) {
	if val := ctx.Value(innerTxKey{}); val != nil {
		return ctx, nil
	}

	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	if !ok || tx == nil {
		return ctx, nil
	}

	if err := tx.Commit(); err != nil {
		return ctx, err
	}

	return context.WithValue(ctx, txKey{}, nil), nil
}

func (q *DB) Rollback(ctx context.Context) error {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	if !ok || tx == nil {
		return nil
	}

	return tx.Rollback()
}

func (q *DB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return q.getQuerier(ctx).QueryRowContext(ctx, query, args...)
}

func (q *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return q.getQuerier(ctx).QueryContext(ctx, query, args...)
}

func (q *DB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return q.getQuerier(ctx).ExecContext(ctx, query, args...)
}
