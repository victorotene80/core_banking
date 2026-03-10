package repository

import (
	"context"

	compliance "github.com/victorotene80/core_banking/internal/domain/aggregates"
)

type AMLCaseRepository interface {
	GetByID(ctx context.Context, id string) (*compliance.AMLCase, error)
	Save(ctx context.Context, a *compliance.AMLCase) error
	FindOpenByCustomerID(ctx context.Context, customerID string) ([]*compliance.AMLCase, error)
	FindPendingScreenings(ctx context.Context, limit int) ([]*compliance.AMLCase, error)
}
