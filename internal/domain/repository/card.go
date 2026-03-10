package repository

import (
	"context"

	card "github.com/victorotene80/core_banking/internal/domain/aggregates"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type CardRepository interface {
	GetByID(ctx context.Context, id string) (*card.Card, error)
	GetByMaskedPAN(ctx context.Context, pan vo.MaskedPAN) (*card.Card, error)
	Save(ctx context.Context, c *card.Card) error
	FindActiveByWalletID(ctx context.Context, walletID string) ([]*card.Card, error)
}
