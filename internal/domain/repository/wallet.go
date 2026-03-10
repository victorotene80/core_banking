package repository

import (
	"context"

	wallet "github.com/victorotene80/core_banking/internal/domain/aggregates"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type WalletRepository interface {
	GetByID(ctx context.Context, id string) (*wallet.Wallet, error)
	GetByWalletNumber(ctx context.Context, number vo.WalletNumber) (*wallet.Wallet, error)

	// Needed by transfer: load both wallets in one round-trip
	GetManyByID(ctx context.Context, ids []string) ([]*wallet.Wallet, error)

	// Optimistic locking — passes aggregate version to prevent lost updates
	Save(ctx context.Context, w *wallet.Wallet) error

	// Lightweight read for balance checks / reporting (no child collections)
	FindByCustomerID(ctx context.Context, customerID string) ([]*wallet.Wallet, error)
}
