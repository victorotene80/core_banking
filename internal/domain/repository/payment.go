package repository

import (
	"context"

	payment "github.com/victorotene80/core_banking/internal/domain/aggregates"
	vo "github.com/victorotene80/core_banking/internal/domain/valueobjects"
)

type PaymentRepository interface {
	GetByID(ctx context.Context, id string) (*payment.Payment, error)
	GetByPaymentRef(ctx context.Context, ref vo.PaymentRef) (*payment.Payment, error)
	Save(ctx context.Context, p *payment.Payment) error
	FindPendingByWalletID(ctx context.Context, walletID string, limit int) ([]*payment.Payment, error)
}
