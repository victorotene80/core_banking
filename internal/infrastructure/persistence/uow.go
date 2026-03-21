// infrastructure/persistence/pgx_uow.go
package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const txTimeout = 5 * time.Second

type pgxTxKey struct{}

// PgxUnitOfWork replaces SqlUnitOfWork.
type PgxUnitOfWork struct{ pool *pgxpool.Pool }

func NewPgxUnitOfWork(pool *pgxpool.Pool) *PgxUnitOfWork {
	return &PgxUnitOfWork{pool: pool}
}

// WithinTransaction runs fn inside a READ COMMITTED transaction.
// SELECT FOR UPDATE inside fn acquires row-level locks — this is the
// primary concurrency fence now that trg_check_debit has been dropped.
func (u *PgxUnitOfWork) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	txCtx := context.WithValue(ctx, pgxTxKey{}, tx)

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()

	if err := fn(txCtx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("rollback failed: %v (original: %w)", rbErr, err)
		}
		return err
	}
	return tx.Commit(ctx)
}

func GetPgxTx(ctx context.Context) pgx.Tx {
	tx, _ := ctx.Value(pgxTxKey{}).(pgx.Tx)
	return tx
}

func (u *PgxUnitOfWork) WithTimeout(
	ctx context.Context,
	timeout time.Duration,
	fn func(context.Context) error,
) error {
	txCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return u.WithinTransaction(txCtx, fn)
}

