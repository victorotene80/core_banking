package repository

import (
	"context"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type FeeRuleRepository interface {
	// GetActiveForEntryKind returns the active fee rule for a given entry kind
	// and currency (e.g. "transfer" + "NGN" → NIP_FEE).
	// Returns nil, nil if no active rule exists (meaning no fee is charged).
	GetActiveForEntryKind(
		ctx context.Context,
		entryKind string,
		currency vo.CurrencyCode,
	) (*entities.FeeRule, error)

	// GetByCode loads a specific fee rule by its unique code.
	GetByCode(ctx context.Context, code string) (*entities.FeeRule, error)
}