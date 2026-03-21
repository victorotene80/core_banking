package repository

import (
	"context"

	"github.com/victorotene80/core_banking/internal/domain/entities"
)

type InternationalTransferRepository interface {
	Save(ctx context.Context, t *entities.InternationalTransfer) error
	GetByPaymentID(ctx context.Context, paymentID string) (*entities.InternationalTransfer, error)
	FindUnlinkedByCorridorID(ctx context.Context, corridorID string) ([]*entities.InternationalTransfer, error)
	Update(ctx context.Context, t *entities.InternationalTransfer) error
}
