package repository

import (
	"context"

	provider "github.com/victorotene80/core_banking/internal/domain/aggregates"
	"github.com/victorotene80/core_banking/internal/domain/entities"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type ProviderRepository interface {
	GetByID(ctx context.Context, id string) (*provider.Provider, error)
	GetActiveByCode(ctx context.Context, code string) (*provider.Provider, error)
	Save(ctx context.Context, p *provider.Provider) error
	FindWebhookByEventID(ctx context.Context, eventID string) (bool, error) // idempotency check
	GetSettlementAccountByCurrency(
		ctx context.Context,
		providerID string,
		currency vo.CurrencyCode,
	) (*entities.SettlementAccount, error)
	WebhookExistsByEventID(ctx context.Context, providerID, eventID string) (bool, error)
	SaveWebhook(ctx context.Context, w *entities.ProviderWebhook) error
	SaveSettlementAccount(ctx context.Context, sa *entities.SettlementAccount) error
}
