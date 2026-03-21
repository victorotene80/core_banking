package repository

import (
	"context"

	"github.com/victorotene80/core_banking/internal/domain/aggregates"
	payment "github.com/victorotene80/core_banking/internal/domain/aggregates"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type PaymentRepository interface {
	GetByID(ctx context.Context, id string) (*payment.Payment, error)
	GetByPaymentRef(ctx context.Context, ref vo.PaymentRef) (*payment.Payment, error)
	Save(ctx context.Context, p *payment.Payment) error
	FindPendingByWalletID(ctx context.Context, walletID string, limit int) ([]*payment.Payment, error)
	ExistsByExternalRef(ctx context.Context, externalRef string) (bool, error)
	GetByProviderRef(ctx context.Context, providerRef string) (*payment.Payment, error)
	GetByExternalRef(ctx context.Context, externalRef string) (*aggregates.Payment, error)
}
