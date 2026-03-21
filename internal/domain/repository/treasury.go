package repository

import (
	"context"

	"github.com/victorotene80/core_banking/internal/domain/entities"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type TreasuryCorridorRepository interface {
    GetByID(ctx context.Context, id string) (*entities.TreasuryCorridor, error)
    GetByIDForUpdate(ctx context.Context, id string) (*entities.TreasuryCorridor, error) // ← add
    GetActive(ctx context.Context, providerID string, source, dest vo.CurrencyCode) (*entities.TreasuryCorridor, error)
    FindThresholdBreached(ctx context.Context) ([]*entities.TreasuryCorridor, error)
    Save(ctx context.Context, c *entities.TreasuryCorridor) error
}