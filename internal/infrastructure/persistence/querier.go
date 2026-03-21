package persistence

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier is satisfied by both *pgxpool.Pool and pgx.Tx.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// ChooseQuerier returns the active tx from ctx, or the pool for auto-commit.
func ChooseQuerier(ctx context.Context, pool *pgxpool.Pool) Querier {
	if tx := GetPgxTx(ctx); tx != nil {
		return tx
	}
	return pool
}