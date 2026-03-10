package repository

import (
	"context"

	provider "github.com/victorotene80/core_banking/internal/domain/aggregates"
)

type ProviderRepository interface {
	GetByID(ctx context.Context, id string) (*provider.Provider, error)
	GetActiveByCode(ctx context.Context, code string) (*provider.Provider, error)
	Save(ctx context.Context, p *provider.Provider) error
	FindWebhookByEventID(ctx context.Context, eventID string) (bool, error) // idempotency check
}
