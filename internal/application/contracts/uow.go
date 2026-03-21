package contracts

import (
	"context"
	"time"
)

type UnitOfWork interface {
	WithinTransaction(
		ctx context.Context,
		fn func(exec context.Context) error,
	) error

	WithTimeout(
		ctx context.Context,
		timeout time.Duration,
		fn func(context.Context) error,
	) error
}
