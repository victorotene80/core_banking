package repository

import (
	"context"

	ledger "github.com/victorotene80/core_banking/internal/domain/aggregates"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type JournalRepository interface {
	GetByID(ctx context.Context, id string) (*ledger.Journal, error)
	GetByRef(ctx context.Context, ref vo.JournalRef) (*ledger.Journal, error)
	Save(ctx context.Context, j *ledger.Journal) error
	// GL queries used by reconciliation
	GetGLAccount(ctx context.Context, code vo.GLCode) (*ledger.GLAccountAggregate, error)
	SaveGLAccount(ctx context.Context, gl *ledger.GLAccountAggregate) error
}
