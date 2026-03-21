package repository

import (
	"context"

	wallet "github.com/victorotene80/core_banking/internal/domain/aggregates"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type WalletRepository interface {
	GetByID(ctx context.Context, id string) (*wallet.Wallet, error)
	GetByWalletNumber(ctx context.Context, number vo.WalletNumber) (*wallet.Wallet, error)
	GetManyByID(ctx context.Context, ids []string) ([]*wallet.Wallet, error)
	Save(ctx context.Context, w *wallet.Wallet) error
	FindByCustomerID(ctx context.Context, customerID string) ([]*wallet.Wallet, error)
	GetByVirtualAccountRef(ctx context.Context, accountReference string) (*wallet.Wallet, error)
	GetByIDForUpdate(ctx context.Context, id string) (*wallet.Wallet, error)
	GetManyByIDForUpdate(ctx context.Context, ids []string) (map[string]*wallet.Wallet, error)
}
